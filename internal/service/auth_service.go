package service

import (
	"bank-api/internal/models"
	"bank-api/internal/repository"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// RegistrationError несёт HTTP-код вместе с сообщением об ошибке регистрации.
type RegistrationError struct {
	msg  string
	code int
}

func (e *RegistrationError) Error() string  { return e.msg }
func (e *RegistrationError) StatusCode() int { return e.code }

func regErr(code int, msg string) error {
	return &RegistrationError{msg: msg, code: code}
}

type AuthService struct {
	userRepo  *repository.UserRepo
	jwtSecret []byte
	smtpCfg   SMTPConfig
}

func NewAuthService(userRepo *repository.UserRepo, jwtSecret string, smtpCfg SMTPConfig) *AuthService {
	return &AuthService{userRepo: userRepo, jwtSecret: []byte(jwtSecret), smtpCfg: smtpCfg}
}

func (s *AuthService) Register(ctx context.Context, username, email, password string) (*models.User, error) {
	u := &models.User{Username: username, Email: email}
	if err := u.Validate(); err != nil {
		return nil, regErr(http.StatusBadRequest, err.Error())
	}
	if len(password) < 6 {
		return nil, regErr(http.StatusBadRequest, "password must be at least 6 characters")
	}
	emailExists, err := s.userRepo.ExistsByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if emailExists {
		return nil, regErr(http.StatusConflict, "email already in use")
	}
	usernameExists, err := s.userRepo.ExistsByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if usernameExists {
		return nil, regErr(http.StatusConflict, "username already taken")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u.PasswordHash = string(hash)
	id, err := s.userRepo.Create(ctx, u)
	if err != nil {
		return nil, err
	}
	u.ID = id
	go func() {
		if err := SendWelcomeEmail(s.smtpCfg, email, username); err != nil {
			// уведомление не критично — регистрация уже прошла
			_ = err
		}
	}()
	return u, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return "", errors.New("invalid credentials")
	}
	token, err := s.generateJWT(user.ID)
	return token, err
}

func (s *AuthService) generateJWT(userID int) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   fmt.Sprintf("%d", userID),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}
