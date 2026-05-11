package models

import "time"

type Transaction struct {
	ID            int       `json:"id"`
	FromAccountID *int      `json:"from_account_id,omitempty"` // nil для пополнения
	ToAccountID   *int      `json:"to_account_id,omitempty"`   // nil для списания
	Amount        float64   `json:"amount"`
	Type          string    `json:"type"` // transfer, deposit, withdrawal, credit_payment, penalty
	Description   string    `json:"description"`
	CreatedAt     time.Time `json:"created_at"`
}
