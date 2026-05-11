package repository

import (
	"bank-api/internal/models"
	"context"
)

type CardRepo struct {
	db DBTX
}

func NewCardRepo(db DBTX) *CardRepo {
	return &CardRepo{db: db}
}

func (r *CardRepo) Create(ctx context.Context, c *models.Card) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO cards (user_id, encrypted_number, encrypted_expiry, cvv_hash, hmac) 
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		c.UserID, c.EncryptedNumber, c.EncryptedExpiry, c.CVVHash, c.HMAC,
	).Scan(&id)
	return id, err
}

func (r *CardRepo) ListByUser(ctx context.Context, userID int) ([]models.Card, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, user_id, encrypted_number, encrypted_expiry, cvv_hash, hmac FROM cards WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cards []models.Card
	for rows.Next() {
		var c models.Card
		if err := rows.Scan(&c.ID, &c.UserID, &c.EncryptedNumber, &c.EncryptedExpiry, &c.CVVHash, &c.HMAC); err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, nil
}
