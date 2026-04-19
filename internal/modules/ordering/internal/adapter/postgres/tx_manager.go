package postgres

import (
	"context"
	"database/sql"
	"fmt"
)

type contextKey string

var txKey contextKey = "tx_key"

type txManager struct {
	db *sql.DB
}

func NewTxManager(db *sql.DB) *txManager {
	return &txManager{
		db: db,
	}
}

func (tm *txManager) RunInTransaction(ctx context.Context, fn func(ctxTx context.Context) error) error {
	tx, err := tm.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	if err := fn(context.WithValue(ctx, txKey, tx)); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("tx error: %v, rollback error: %w", err, rbErr)
		}

		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit tx: %w", err)
	}

	return nil
}
