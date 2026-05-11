package models

import "errors"

type Card struct {
	ID              int    `json:"id"`
	UserID          int    `json:"user_id"`
	EncryptedNumber []byte `json:"-"` // не отдаём клиенту
	EncryptedExpiry []byte `json:"-"`
	CVVHash         string `json:"-"`
	HMAC            string `json:"-"`
	// поля для ответа владельцу (расшифрованные)
	Number string `json:"number,omitempty"`
	Expiry string `json:"expiry,omitempty"`
	CVV    string `json:"cvv,omitempty"`
}

func (c *Card) Validate() error {
	if c.UserID <= 0 {
		return errors.New("invalid user_id")
	}
	if len(c.EncryptedNumber) == 0 {
		return errors.New("card number required")
	}
	return nil
}
