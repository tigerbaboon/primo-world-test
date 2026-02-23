package repositories

import (
	"context"
	"database/sql"

	"github.com/go-sql-driver/mysql"
	"github.com/tigerbaboon/primo-world-test/internal/adapter"
)

var mysqlErr *mysql.MySQLError

type DBTx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func getDB(ctx context.Context, defaultDB *sql.DB) DBTx {
	tx := adapter.ExtractTx(ctx)
	if tx != nil {
		return tx
	}
	return defaultDB
}
