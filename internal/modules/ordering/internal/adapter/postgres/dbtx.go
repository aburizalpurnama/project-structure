package postgres

import (
	"context"
	"database/sql"
)

// DBTX adalah abstraksi yang menyatukan *sql.DB dan *sql.Tx.
// Keduanya secara implisit memenuhi kontrak interface ini.
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}
