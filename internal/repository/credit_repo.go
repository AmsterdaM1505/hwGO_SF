package repository

import (
	"bank-api/internal/models"
	"context"
)

type CreditRepo struct {
	db DBTX
}

func NewCreditRepo(db DBTX) *CreditRepo {
	return &CreditRepo{db: db}
}

func (r *CreditRepo) Create(ctx context.Context, c *models.Credit) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO credits (user_id, account_id, amount, interest_rate, term_months, monthly_payment, start_date, status)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		c.UserID, c.AccountID, c.Amount, c.InterestRate, c.TermMonths, c.MonthlyPayment, c.StartDate, c.Status,
	).Scan(&id)
	return id, err
}

func (r *CreditRepo) GetByID(ctx context.Context, id int) (*models.Credit, error) {
	c := &models.Credit{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, user_id, account_id, amount, interest_rate, term_months, monthly_payment, start_date, status FROM credits WHERE id = $1`, id,
	).Scan(&c.ID, &c.UserID, &c.AccountID, &c.Amount, &c.InterestRate, &c.TermMonths, &c.MonthlyPayment, &c.StartDate, &c.Status)
	return c, err
}

func (r *CreditRepo) ListActiveByUser(ctx context.Context, userID int) ([]models.Credit, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, account_id, amount, interest_rate, term_months, monthly_payment, start_date, status
		 FROM credits WHERE status = 'active' AND user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var credits []models.Credit
	for rows.Next() {
		var c models.Credit
		if err := rows.Scan(&c.ID, &c.UserID, &c.AccountID, &c.Amount, &c.InterestRate, &c.TermMonths, &c.MonthlyPayment, &c.StartDate, &c.Status); err != nil {
			return nil, err
		}
		credits = append(credits, c)
	}
	return credits, nil
}

func (r *CreditRepo) ListActive(ctx context.Context) ([]models.Credit, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, account_id, amount, interest_rate, term_months, monthly_payment, start_date, status
		 FROM credits WHERE status = 'active'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var credits []models.Credit
	for rows.Next() {
		var c models.Credit
		if err := rows.Scan(&c.ID, &c.UserID, &c.AccountID, &c.Amount, &c.InterestRate, &c.TermMonths, &c.MonthlyPayment, &c.StartDate, &c.Status); err != nil {
			return nil, err
		}
		credits = append(credits, c)
	}
	return credits, nil
}

func (r *CreditRepo) UpdateStatus(ctx context.Context, id int, status string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE credits SET status = $1 WHERE id = $2`, status, id)
	return err
}
