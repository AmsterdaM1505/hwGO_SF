package service

import (
	"bank-api/internal/models"
	"bank-api/internal/repository"
	"context"
	"math"
	"time"

	"github.com/sirupsen/logrus"
)

type CreditService struct {
	creditRepo          *repository.CreditRepo
	accountRepo         *repository.AccountRepo
	paymentScheduleRepo *repository.PaymentScheduleRepo
	transactionRepo     *repository.TransactionRepo
	txManager           *TransactionManager
	userRepo            *repository.UserRepo
	smtpCfg             SMTPConfig
	logger              *logrus.Logger
}

func NewCreditService(cr *repository.CreditRepo, ar *repository.AccountRepo, psr *repository.PaymentScheduleRepo, tr *repository.TransactionRepo, tm *TransactionManager, userRepo *repository.UserRepo, smtpCfg SMTPConfig, logger *logrus.Logger) *CreditService {
	return &CreditService{
		creditRepo:          cr,
		accountRepo:         ar,
		paymentScheduleRepo: psr,
		transactionRepo:     tr,
		txManager:           tm,
		userRepo:            userRepo,
		smtpCfg:             smtpCfg,
		logger:              logger,
	}
}

func calculateAnnuity(principal float64, annualRate float64, months int) float64 {
	monthlyRate := annualRate / 12.0 / 100.0
	pow := math.Pow(1+monthlyRate, float64(months))
	return principal * (monthlyRate * pow) / (pow - 1)
}

func (s *CreditService) CreateCredit(ctx context.Context, userID, accountID int, amount float64, annualRate float64, termMonths int) (*models.Credit, error) {
	monthly := calculateAnnuity(amount, annualRate, termMonths)
	credit := &models.Credit{
		UserID:         userID,
		AccountID:      accountID,
		Amount:         amount,
		InterestRate:   annualRate,
		TermMonths:     termMonths,
		MonthlyPayment: math.Round(monthly*100) / 100,
		StartDate:      time.Now(),
		Status:         "active",
	}
	tx, err := s.txManager.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	txCreditRepo := repository.NewCreditRepo(tx.Tx)
	txPSRepo := repository.NewPaymentScheduleRepo(tx.Tx)

	id, err := txCreditRepo.Create(ctx, credit)
	if err != nil {
		return nil, err
	}
	credit.ID = id

	for i := 0; i < termMonths; i++ {
		due := time.Now().AddDate(0, i+1, 0)
		ps := &models.PaymentSchedule{
			CreditID: credit.ID,
			DueDate:  due,
			Amount:   credit.MonthlyPayment,
			Paid:     false,
			Penalty:  0,
		}
		if _, err := txPSRepo.Create(ctx, ps); err != nil {
			return nil, err
		}
	}
	return credit, tx.Commit()
}

func (s *CreditService) GetCredit(ctx context.Context, creditID int) (*models.Credit, error) {
	return s.creditRepo.GetByID(ctx, creditID)
}

func (s *CreditService) IsAccountOwner(ctx context.Context, accountID, userID int) (bool, error) {
	acc, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return false, err
	}
	return acc.UserID == userID, nil
}

func (s *CreditService) GetSchedule(ctx context.Context, creditID int) ([]models.PaymentSchedule, error) {
	return s.paymentScheduleRepo.ListByCredit(ctx, creditID)
}

func (s *CreditService) ProcessOverduePayments(ctx context.Context) {
	credits, err := s.creditRepo.ListActive(ctx)
	if err != nil {
		s.logger.Error("failed to list active credits: ", err)
		return
	}
	for _, credit := range credits {
		schedule, err := s.paymentScheduleRepo.ListByCredit(ctx, credit.ID)
		if err != nil {
			continue
		}
		for _, ps := range schedule {
			if !ps.Paid && time.Now().After(ps.DueDate) {
				penalty := math.Round(ps.Amount*0.1*100) / 100
				acc, err := s.accountRepo.GetByID(ctx, credit.AccountID)
				if err != nil {
					continue
				}
				total := ps.Amount + penalty
				if acc.Balance >= total {
					tx, err := s.txManager.Begin(ctx)
					if err != nil {
						continue
					}
					txAccRepo := repository.NewAccountRepo(tx.Tx)
					txPSRepo := repository.NewPaymentScheduleRepo(tx.Tx)
					txTxRepo := repository.NewTransactionRepo(tx.Tx)
					if err := txAccRepo.UpdateBalance(ctx, credit.AccountID, -total); err != nil {
						tx.Rollback()
						continue
					}
					if err := txPSRepo.MarkPaid(ctx, ps.ID); err != nil {
						tx.Rollback()
						continue
					}
					desc := "credit payment + penalty"
					t := &models.Transaction{
						FromAccountID: &credit.AccountID,
						Amount:        total,
						Type:          "credit_payment",
						Description:   desc,
					}
					if _, err := txTxRepo.Create(ctx, t); err != nil {
						tx.Rollback()
						continue
					}
					if err := tx.Commit(); err != nil {
						s.logger.Errorf("commit failed for credit %d: %v", credit.ID, err)
						continue
					}
					s.logger.Infof("processed overdue payment for credit %d, amount %.2f", credit.ID, total)
					if user, uerr := s.userRepo.GetByID(ctx, credit.UserID); uerr == nil {
						if emailErr := SendPaymentEmail(s.smtpCfg, user.Email, total); emailErr != nil {
							s.logger.Warnf("failed to send payment email for credit %d: %v", credit.ID, emailErr)
						}
					}
				} else {
					ps.Penalty += penalty
					if err := s.paymentScheduleRepo.UpdatePenalty(ctx, ps.ID, ps.Penalty); err != nil {
						s.logger.Errorf("failed to update penalty for schedule %d: %v", ps.ID, err)
					}
				}
			}
		}
	}
}
