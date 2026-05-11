package repository

import (
	"bank-api/internal/models"
	"context"
)

type AccountRepo struct {
	db DBTX
}

func NewAccountRepo(db DBTX) *AccountRepo {
	return &AccountRepo{db: db}
}

func (r *AccountRepo) Create(ctx context.Context, a *models.Account) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO accounts (user_id, balance) VALUES ($1, $2) RETURNING id`,
		a.UserID, a.Balance,
	).Scan(&id)
	return id, err
}

func (r *AccountRepo) GetByID(ctx context.Context, id int) (*models.Account, error) {
	a := &models.Account{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, balance, created_at FROM accounts WHERE id = $1`, id,
	).Scan(&a.ID, &a.UserID, &a.Balance, &a.CreatedAt)
	return a, err
}

func (r *AccountRepo) ListByUser(ctx context.Context, userID int) ([]models.Account, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, balance, created_at FROM accounts WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var accounts []models.Account
	for rows.Next() {
		var a models.Account
		if err := rows.Scan(&a.ID, &a.UserID, &a.Balance, &a.CreatedAt); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, nil
}

func (r *AccountRepo) UpdateBalance(ctx context.Context, id int, delta float64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE accounts SET balance = balance + $1 WHERE id = $2`, delta, id)
	return err
}
