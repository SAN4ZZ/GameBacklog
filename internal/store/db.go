package store

import (
	"context"
	"database/sql"
)

// Pool описывает операции с PostgreSQL, которые используют оба сервиса.
type Pool interface {
	Begin() (*sql.Tx, error)
	QueryRow(string, ...any) *sql.Row
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	Exec(string, ...any) (sql.Result, error)
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

var _ Pool = (*sql.DB)(nil)
