package models

import (
	"errors"
	"strings"
)

type User struct {
	ID           int    `json:"id"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
}

func (u *User) Validate() error {
	if u.Username == "" || len(u.Username) < 3 {
		return errors.New("username too short")
	}
	if u.Email == "" || !strings.Contains(u.Email, "@") {
		return errors.New("invalid email")
	}
	return nil
}
