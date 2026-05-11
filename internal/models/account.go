package models

import "errors"

type Account struct {
	ID        int     `json:"id"`
	UserID    int     `json:"user_id"`
	Balance   float64 `json:"balance"`
	CreatedAt string  `json:"created_at"`
}

func (a *Account) Validate() error {
	if a.UserID <= 0 {
		return errors.New("invalid user_id")
	}
	if a.Balance < 0 {
		return errors.New("balance cannot be negative")
	}
	return nil
}
