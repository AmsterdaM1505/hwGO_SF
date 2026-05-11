package service

import (
	"bank-api/internal/models"
	"bank-api/internal/repository"
	"context"
	"errors"
)

type AccountService struct {
	accountRepo *repository.AccountRepo
	txManager   *TransactionManager // обёртка для транзакций
}

func NewAccountService(accountRepo *repository.AccountRepo, txManager *TransactionManager) *AccountService {
	return &AccountService{accountRepo: accountRepo, txManager: txManager}
}

func (s *AccountService) Create(ctx context.Context, userID int) (*models.Account, error) {
	a := &models.Account{UserID: userID, Balance: 0}
	id, err := s.accountRepo.Create(ctx, a)
	if err != nil {
		return nil, err
	}
	a.ID = id
	return a, nil
}

func (s *AccountService) GetByID(ctx context.Context, accountID int) (*models.Account, error) {
	return s.accountRepo.GetByID(ctx, accountID)
}

func (s *AccountService) ListByUser(ctx context.Context, userID int) ([]models.Account, error) {
	return s.accountRepo.ListByUser(ctx, userID)
}

func (s *AccountService) Deposit(ctx context.Context, accountID int, amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	return s.accountRepo.UpdateBalance(ctx, accountID, amount)
}

func (s *AccountService) Withdraw(ctx context.Context, accountID int, amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	acc, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return err
	}
	if acc.Balance < amount {
		return errors.New("insufficient funds")
	}
	return s.accountRepo.UpdateBalance(ctx, accountID, -amount)
}
