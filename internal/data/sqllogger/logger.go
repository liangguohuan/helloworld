package sqllogger

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// Writer implements io.Writer for SQL query logging to daily files with OpenTelemetry tracing
type Writer struct {
	logDir string
	tracer trace.Tracer
}

// NewWriter creates a new SQL log writer with tracing support
func NewWriter(logDir string) *Writer {
	return &Writer{
		logDir: logDir,
		tracer: otel.Tracer("helloworld-sql"), // Use distinct service name for SQL tracing
	}
}

// Write implements io.Writer interface with tracing
func (w *Writer) Write(p []byte) (n int, err error) {
	// Create a root context for tracing
	ctx := context.Background()

	// Start a new span for SQL logging
	ctx, span := w.tracer.Start(ctx, "sql.log",
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			attribute.String("component", "sql-logger"),
			attribute.String("db.system", "postgres"),
		),
	)
	defer span.End()

	// Create log directory if it doesn't exist
	if err := os.MkdirAll(w.logDir, 0755); err != nil {
		log.Printf("Failed to create log directory: %v", err)
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to create log directory")
		return 0, err
	}

	// Generate log file name based on current date
	now := time.Now()
	logFile := filepath.Join(w.logDir, fmt.Sprintf("sql-%s.log", now.Format("2006-01-02")))

	// Add log file attribute to span
	span.SetAttributes(attribute.String("log.file", logFile))

	// Open log file in append mode
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Failed to open log file: %v", err)
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to open log file")
		return 0, err
	}
	defer f.Close()

	// Add timestamp prefix
	timestamp := now.Format("2006-01-02 15:04:05.000")
	logEntry := fmt.Sprintf("[%s] %s", timestamp, string(p))

	// Extract SQL statement info for tracing (first 3000 chars)
	sqlPreview := string(p)
	if len(sqlPreview) > 3000 {
		sqlPreview = sqlPreview[:3000] + "..."
	}
	span.SetAttributes(
		attribute.String("sql.preview", sqlPreview),
		attribute.Int("sql.length", len(p)),
	)

	// Write to file
	n, err = f.WriteString(logEntry)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to write log entry")
		return n, err
	}

	span.SetAttributes(attribute.Int("bytes.written", n))
	span.SetStatus(codes.Ok, "sql log written successfully")

	return n, nil
}

// WriteWithContext writes SQL log with an existing context for trace propagation
func (w *Writer) WriteWithContext(ctx context.Context, p []byte) (n int, err error) {
	// Start a new span using the provided context
	ctx, span := w.tracer.Start(ctx, "sql.log",
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			attribute.String("component", "sql-logger"),
			attribute.String("db.system", "postgres"),
		),
	)
	defer span.End()

	// Create log directory if it doesn't exist
	if err := os.MkdirAll(w.logDir, 0755); err != nil {
		log.Printf("Failed to create log directory: %v", err)
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to create log directory")
		return 0, err
	}

	// Generate log file name based on current date
	now := time.Now()
	logFile := filepath.Join(w.logDir, fmt.Sprintf("sql-%s.log", now.Format("2006-01-02")))

	// Add log file attribute to span
	span.SetAttributes(attribute.String("log.file", logFile))

	// Open log file in append mode
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Failed to open log file: %v", err)
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to open log file")
		return 0, err
	}
	defer f.Close()

	// Add timestamp prefix
	timestamp := now.Format("2006-01-02 15:04:05.000")
	logEntry := fmt.Sprintf("[%s] %s", timestamp, string(p))

	// Extract SQL statement info for tracing (first 200 chars)
	sqlPreview := string(p)
	if len(sqlPreview) > 200 {
		sqlPreview = sqlPreview[:200] + "..."
	}
	span.SetAttributes(
		attribute.String("sql.preview", sqlPreview),
		attribute.Int("sql.length", len(p)),
	)

	// Write to file
	n, err = f.WriteString(logEntry)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to write log entry")
		return n, err
	}

	span.SetAttributes(attribute.Int("bytes.written", n))
	span.SetStatus(codes.Ok, "sql log written successfully")

	return n, nil
}
