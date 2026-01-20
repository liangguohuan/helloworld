package sqllogger

import (
	"context"
	"database/sql/driver"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// Driver implements dialect.Driver for SQL query logging with OpenTelemetry tracing
type Driver struct {
	dialect.Driver // underlying driver
	logDir         string
	tracer         trace.Tracer
}

// NewDriver creates a new SQL log driver
func NewDriver(d dialect.Driver, logDir string) *Driver {
	return &Driver{
		Driver: d,
		logDir: logDir,
		tracer: otel.Tracer("helloworld-sql"),
	}
}

// Exec executes a query that doesn't return rows
func (d *Driver) Exec(ctx context.Context, query string, args, v any) error {
	return d.logQuery(ctx, query, args, func(ctx context.Context, query string, args, v any) error {
		return d.Driver.Exec(ctx, query, args, v)
	}, v)
}

// Query executes a query that returns rows
func (d *Driver) Query(ctx context.Context, query string, args, v any) error {
	return d.logQuery(ctx, query, args, func(ctx context.Context, query string, args, v any) error {
		return d.Driver.Query(ctx, query, args, v)
	}, v)
}

// Tx starts and returns a new transaction
func (d *Driver) Tx(ctx context.Context) (dialect.Tx, error) {
	tx, err := d.Driver.Tx(ctx)
	if err != nil {
		return nil, err
	}
	return &Tx{
		Tx:     tx,
		logDir: d.logDir,
		tracer: d.tracer,
	}, nil
}

// BeginTx starts a transaction with options
func (d *Driver) BeginTx(ctx context.Context, opts *sql.TxOptions) (dialect.Tx, error) {
	// check if underlying driver supports BeginTx
	type beginner interface {
		BeginTx(context.Context, *sql.TxOptions) (dialect.Tx, error)
	}
	if b, ok := d.Driver.(beginner); ok {
		tx, err := b.BeginTx(ctx, opts)
		if err != nil {
			return nil, err
		}
		return &Tx{
			Tx:     tx,
			logDir: d.logDir,
			tracer: d.tracer,
		}, nil
	}
	return d.Tx(ctx)
}

type Tx struct {
	dialect.Tx
	logDir string
	tracer trace.Tracer
}

func (t *Tx) Exec(ctx context.Context, query string, args, v any) error {
	return logQuery(ctx, t.tracer, t.logDir, query, args, func(ctx context.Context, query string, args, v any) error {
		return t.Tx.Exec(ctx, query, args, v)
	}, v)
}

func (t *Tx) Query(ctx context.Context, query string, args, v any) error {
	return logQuery(ctx, t.tracer, t.logDir, query, args, func(ctx context.Context, query string, args, v any) error {
		return t.Tx.Query(ctx, query, args, v)
	}, v)
}

func (t *Tx) Commit() error {
	return t.Tx.Commit()
}

func (t *Tx) Rollback() error {
	return t.Tx.Rollback()
}

// logQuery handles the logging and tracing logic
func (d *Driver) logQuery(ctx context.Context, query string, args any, op func(context.Context, string, any, any) error, v any) error {
	return logQuery(ctx, d.tracer, d.logDir, query, args, op, v)
}

func logQuery(ctx context.Context, tracer trace.Tracer, logDir, query string, args any, op func(context.Context, string, any, any) error, v any) error {
	ctx, span := tracer.Start(ctx, "sql.query",
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			attribute.String("component", "sql-logger"),
			attribute.String("db.system", "postgres"),
		),
	)
	defer span.End()

	// Execute operation
	start := time.Now()
	err := op(ctx, query, args, v)
	duration := time.Since(start)

	// Prepare log entry
	var argsSlice []any
	if args != nil {
		if s, ok := args.([]any); ok {
			argsSlice = s
		}
	}

	interpolated := interpolateQuery(query, argsSlice)

	// Create log directory if not exists
	if mkErr := os.MkdirAll(logDir, 0755); mkErr != nil {
		log.Printf("Failed to create log directory: %v", mkErr)
	} else {
		logFile := filepath.Join(logDir, fmt.Sprintf("sql-%s.log", start.Format("2006-01-02")))
		f, openErr := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if openErr != nil {
			log.Printf("Failed to open log file: %v", openErr)
		} else {
			defer f.Close()
			timestamp := start.Format("2006-01-02 15:04:05.000")
			logEntry := fmt.Sprintf("[%s] duration=%v\nQUERY: %s\n", timestamp, duration, interpolated)
			f.WriteString(logEntry)
		}
	}

	span.SetAttributes(
		attribute.String("db.statement", interpolated),
		attribute.String("sql.duration", duration.String()),
	)

	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	} else {
		span.SetStatus(codes.Ok, "success")
	}

	return err
}

// interpolateQuery replaces placeholders with actual arguments
func interpolateQuery(query string, args []any) string {
	if len(args) == 0 {
		return query
	}

	interpolated := query
	for i, arg := range args {
		placeholder := fmt.Sprintf("$%d", i+1)

		var val string
		switch v := arg.(type) {
		case nil:
			val = "NULL"
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
			val = fmt.Sprintf("%d", v)
		case float32, float64:
			val = fmt.Sprintf("%f", v)
		case bool:
			val = fmt.Sprintf("%t", v)
		case []byte:
			val = fmt.Sprintf("'%s'", string(v)) // simplified
		case string:
			val = strings.ReplaceAll(v, "'", "''")
			val = fmt.Sprintf("'%s'", val)
		case time.Time:
			val = fmt.Sprintf("'%s'", v.Format(time.RFC3339))
		case driver.Valuer:
			if value, err := v.Value(); err == nil && value != nil {
				val = fmt.Sprintf("'%v'", value)
			} else {
				val = "NULL"
			}
		default:
			val = fmt.Sprintf("'%v'", v)
		}

		interpolated = strings.ReplaceAll(interpolated, placeholder, val)
	}
	return interpolated
}
