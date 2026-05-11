package service

import (
	"bank-api/internal/repository"
	"context"
	"time"
)

type AnalyticsService struct {
	transactionRepo     *repository.TransactionRepo
	accountRepo         *repository.AccountRepo
	creditRepo          *repository.CreditRepo
	paymentScheduleRepo *repository.PaymentScheduleRepo
}

func NewAnalyticsService(
	tr *repository.TransactionRepo,
	ar *repository.AccountRepo,
	cr *repository.CreditRepo,
	psr *repository.PaymentScheduleRepo,
) *AnalyticsService {
	return &AnalyticsService{tr, ar, cr, psr}
}

func (s *AnalyticsService) MonthlyStats(ctx context.Context, accountID int) (income, expense float64, err error) {
	transactions, err := s.transactionRepo.ListByAccount(ctx, accountID, 1000)
	if err != nil {
		return 0, 0, err
	}
	startOfMonth := time.Now().AddDate(0, 0, -30) // условно 30 дней
	for _, t := range transactions {
		if t.CreatedAt.After(startOfMonth) {
			if t.ToAccountID != nil && *t.ToAccountID == accountID {
				income += t.Amount
			} else if t.FromAccountID != nil && *t.FromAccountID == accountID {
				expense += t.Amount
			}
		}
	}
	return
}

func (s *AnalyticsService) CreditLoad(ctx context.Context, userID int) (float64, error) {
	credits, err := s.creditRepo.ListActiveByUser(ctx, userID)
	if err != nil {
		return 0, err
	}
	var total float64
	for _, c := range credits {
		total += c.MonthlyPayment
	}
	return total, nil
}

func (s *AnalyticsService) PredictBalance(ctx context.Context, accountID int, days int) (float64, error) {
	// простейший прогноз: текущий баланс - плановые платежи по кредитам в ближайшие N дней
	acc, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return 0, err
	}
	balance := acc.Balance
	// Учитываем предстоящие платежи по кредитам пользователя
	creditList, _ := s.creditRepo.ListActive(ctx)
	now := time.Now()
	future := now.AddDate(0, 0, days)
	for _, c := range creditList {
		if c.AccountID == accountID {
			schedule, _ := s.paymentScheduleRepo.ListByCredit(ctx, c.ID)
			for _, ps := range schedule {
				if !ps.Paid && ps.DueDate.After(now) && ps.DueDate.Before(future) {
					balance -= ps.Amount
				}
			}
		}
	}
	return balance, nil
}
