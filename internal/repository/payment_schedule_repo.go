package repository

import (
	"bank-api/internal/models"
	"context"
	"database/sql"
	"time"
)

type PaymentScheduleRepo struct {
	db DBTX
}

func NewPaymentScheduleRepo(db DBTX) *PaymentScheduleRepo {
	return &PaymentScheduleRepo{db: db}
}

func (r *PaymentScheduleRepo) Create(ctx context.Context, ps *models.PaymentSchedule) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO payment_schedules (credit_id, due_date, amount, paid, penalty) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		ps.CreditID, ps.DueDate, ps.Amount, ps.Paid, ps.Penalty,
	).Scan(&id)
	return id, err
}

func (r *PaymentScheduleRepo) ListByCredit(ctx context.Context, creditID int) ([]models.PaymentSchedule, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, credit_id, due_date, amount, paid, paid_date, penalty FROM payment_schedules WHERE credit_id = $1 ORDER BY due_date`, creditID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []models.PaymentSchedule
	for rows.Next() {
		var ps models.PaymentSchedule
		var paidDate sql.NullTime
		if err := rows.Scan(&ps.ID, &ps.CreditID, &ps.DueDate, &ps.Amount, &ps.Paid, &paidDate, &ps.Penalty); err != nil {
			return nil, err
		}
		if paidDate.Valid {
			ps.PaidDate = &paidDate.Time
		}
		items = append(items, ps)
	}
	return items, nil
}

func (r *PaymentScheduleRepo) MarkPaid(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE payment_schedules SET paid = true, paid_date = $1 WHERE id = $2`, time.Now(), id)
	return err
}

func (r *PaymentScheduleRepo) UpdatePenalty(ctx context.Context, id int, penalty float64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE payment_schedules SET penalty = $1 WHERE id = $2`, penalty, id)
	return err
}
