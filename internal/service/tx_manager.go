package service

import (
	"context"
	"database/sql"
)

type TransactionManager struct {
	db *sql.DB
}

func NewTransactionManager(db *sql.DB) *TransactionManager {
	return &TransactionManager{db: db}
}

type Tx struct {
	*sql.Tx
}

func (tm *TransactionManager) Begin(ctx context.Context) (*Tx, error) {
	tx, err := tm.db.BeginTx(ctx, nil)
	return &Tx{tx}, err
}
