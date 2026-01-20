package sqllogger

import (
	"context"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
)

type mockDriver struct {
	dialect.Driver
}

func (m *mockDriver) Exec(ctx context.Context, query string, args, v any) error {
	return nil
}

func (m *mockDriver) Query(ctx context.Context, query string, args, v any) error {
	return nil
}

func (m *mockDriver) Tx(ctx context.Context) (dialect.Tx, error) {
	return &mockTx{}, nil
}

func (m *mockDriver) BeginTx(ctx context.Context, opts *sql.TxOptions) (dialect.Tx, error) {
	return &mockTx{}, nil
}

type mockTx struct {
	dialect.Tx
}

func (m *mockTx) Commit() error   { return nil }
func (m *mockTx) Rollback() error { return nil }

func TestInterpolateQuery(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		args     []any
		expected string
	}{
		{
			name:     "Simple Int",
			query:    "SELECT * FROM t WHERE id=$1",
			args:     []any{123},
			expected: "SELECT * FROM t WHERE id=123",
		},
		{
			name:     "Simple String",
			query:    "SELECT * FROM t WHERE name=$1",
			args:     []any{"admin"},
			expected: "SELECT * FROM t WHERE name='admin'",
		},
		{
			name:     "String with quotes",
			query:    "SELECT * FROM t WHERE name=$1",
			args:     []any{"O'Reilly"},
			expected: "SELECT * FROM t WHERE name='O''Reilly'",
		},
		{
			name:     "Mixed Types",
			query:    "UPDATE t SET name=$1, active=$2, score=$3 WHERE id=$4",
			args:     []any{"bob", true, 99.5, 10},
			expected: "UPDATE t SET name='bob', active=true, score=99.500000 WHERE id=10",
		},
		{
			name:     "Nil Value",
			query:    "INSERT INTO t (val) VALUES ($1)",
			args:     []any{nil},
			expected: "INSERT INTO t (val) VALUES (NULL)",
		},
		{
			name:     "Time Value",
			query:    "SELECT * FROM t WHERE created_at > $1",
			args:     []any{time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)},
			expected: "SELECT * FROM t WHERE created_at > '2023-01-01T00:00:00Z'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := interpolateQuery(tt.query, tt.args)
			if got != tt.expected {
				t.Errorf("interpolateQuery() = %v, want %v", got, tt.expected)
			}
		})
	}
}
