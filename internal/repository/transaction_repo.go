package repository

import (
	"bank-api/internal/models"
	"context"
)

type TransactionRepo struct {
	db DBTX
}

func NewTransactionRepo(db DBTX) *TransactionRepo {
	return &TransactionRepo{db: db}
}

func (r *TransactionRepo) Create(ctx context.Context, t *models.Transaction) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO transactions (from_account_id, to_account_id, amount, type, description) 
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		t.FromAccountID, t.ToAccountID, t.Amount, t.Type, t.Description,
	).Scan(&id)
	return id, err
}

func (r *TransactionRepo) ListByAccount(ctx context.Context, accountID int, limit int) ([]models.Transaction, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, from_account_id, to_account_id, amount, type, description, created_at 
		 FROM transactions 
		 WHERE (from_account_id = $1 OR to_account_id = $1) 
		 ORDER BY created_at DESC LIMIT $2`, accountID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var transactions []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.ID, &t.FromAccountID, &t.ToAccountID, &t.Amount, &t.Type, &t.Description, &t.CreatedAt); err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}
	return transactions, nil
}
