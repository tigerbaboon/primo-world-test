package adapter

import (
	"context"
	"database/sql"
	"fmt"
)

type txKey struct{}

type SqlTransactionManager struct {
	db *sql.DB
}

func NewSqlTransactionManager(db *sql.DB) *SqlTransactionManager {
	return &SqlTransactionManager{db: db}
}

func (m *SqlTransactionManager) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	ctxWithTx := context.WithValue(ctx, txKey{}, tx)

	err = fn(ctxWithTx)
	if err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("tx err: %v, rb err: %v", err, rbErr)
		}
		return err
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit err: %v", err)
	}

	return nil
}

func ExtractTx(ctx context.Context) *sql.Tx {
	if tx, ok := ctx.Value(txKey{}).(*sql.Tx); ok {
		return tx
	}
	return nil
}
