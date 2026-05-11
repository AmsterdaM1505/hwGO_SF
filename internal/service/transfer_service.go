package service

import (
	"bank-api/internal/models"
	"bank-api/internal/repository"
	"context"
	"errors"
)

type TransferService struct {
	accountRepo     *repository.AccountRepo
	transactionRepo *repository.TransactionRepo
	txManager       *TransactionManager
}

func NewTransferService(accountRepo *repository.AccountRepo, transactionRepo *repository.TransactionRepo, txManager *TransactionManager) *TransferService {
	return &TransferService{accountRepo, transactionRepo, txManager}
}

func (s *TransferService) Transfer(ctx context.Context, fromAccountID, toAccountID int, amount float64, description string) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	if fromAccountID == toAccountID {
		return errors.New("cannot transfer to the same account")
	}

	fromAcc, err := s.accountRepo.GetByID(ctx, fromAccountID)
	if err != nil {
		return err
	}
	if fromAcc.Balance < amount {
		return errors.New("insufficient funds")
	}

	tx, err := s.txManager.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	txAccRepo := repository.NewAccountRepo(tx.Tx)
	txTxRepo := repository.NewTransactionRepo(tx.Tx)

	if err := txAccRepo.UpdateBalance(ctx, fromAccountID, -amount); err != nil {
		return err
	}
	if err := txAccRepo.UpdateBalance(ctx, toAccountID, amount); err != nil {
		return err
	}

	t := &models.Transaction{
		FromAccountID: &fromAccountID,
		ToAccountID:   &toAccountID,
		Amount:        amount,
		Type:          "transfer",
		Description:   description,
	}
	if _, err := txTxRepo.Create(ctx, t); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *TransferService) IsAccountOwner(ctx context.Context, accountID, userID int) (bool, error) {
	acc, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return false, err
	}
	return acc.UserID == userID, nil
}
