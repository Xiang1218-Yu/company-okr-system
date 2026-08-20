package sqlite

import (
	"context"
	"database/sql"
)

// querier 是 *sql.DB 和 *sql.Tx 共同实现的接口，使 repo 可在事务内外复用。
type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}
