package main

import (
	"bank-api/internal/config"
	"bank-api/internal/handler"
	"bank-api/internal/middleware"
	"bank-api/internal/repository"
	"bank-api/internal/scheduler"
	"bank-api/internal/service"
	"database/sql"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

func main() {
	cfg := config.Load()
	logger := logrus.New()
	level, _ := logrus.ParseLevel(cfg.LogLevel)
	logger.SetLevel(level)

	db, err := sql.Open("postgres", cfg.DBDSN)
	if err != nil {
		logger.Fatal("db open:", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		logger.Fatalf("db ping failed (DSN: %s): %v", cfg.DBDSN, err)
	}

	// Репозитории
	userRepo := repository.NewUserRepo(db)
	accountRepo := repository.NewAccountRepo(db)
	cardRepo := repository.NewCardRepo(db)
	transactionRepo := repository.NewTransactionRepo(db)
	creditRepo := repository.NewCreditRepo(db)
	paymentScheduleRepo := repository.NewPaymentScheduleRepo(db)

	// Менеджер транзакций
	txManager := service.NewTransactionManager(db)

	// Сервисы
	smtpCfg := service.SMTPConfig{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		User:     cfg.SMTPUser,
		Password: cfg.SMTPPass,
	}
	authService := service.NewAuthService(userRepo, cfg.JWTSecret, smtpCfg)
	accountService := service.NewAccountService(accountRepo, txManager)
	cardService := service.NewCardService(cardRepo, cfg.AESKey, cfg.HMACSecret, logger)
	transferService := service.NewTransferService(accountRepo, transactionRepo, txManager)
	creditService := service.NewCreditService(creditRepo, accountRepo, paymentScheduleRepo, transactionRepo, txManager, userRepo, smtpCfg, logger)
	analyticsService := service.NewAnalyticsService(transactionRepo, accountRepo, creditRepo, paymentScheduleRepo)

	// Обработчики
	authHandler := handler.NewAuthHandler(authService)
	accountHandler := handler.NewAccountHandler(accountService)
	cardHandler := handler.NewCardHandler(cardService)
	transferHandler := handler.NewTransferHandler(transferService)
	creditHandler := handler.NewCreditHandler(creditService)
	analyticsHandler := handler.NewAnalyticsHandler(analyticsService, accountService)
	cbrHandler := handler.NewCBRHandler()

	// Запуск шедулера
	scheduler.StartScheduler(creditService, 12*time.Hour)

	// Роутер
	r := mux.NewRouter()
	r.Use(middleware.LoggingMiddleware(logger))

	// Публичные
	r.HandleFunc("/register", authHandler.Register).Methods("POST")
	r.HandleFunc("/login", authHandler.Login).Methods("POST")
	r.HandleFunc("/cbr/rate", cbrHandler.GetRate).Methods("GET")

	// Защищённые
	protected := r.PathPrefix("/").Subrouter()
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))

	protected.HandleFunc("/accounts", accountHandler.Create).Methods("POST")
	protected.HandleFunc("/accounts", accountHandler.List).Methods("GET")
	protected.HandleFunc("/accounts/{accountId}/deposit", accountHandler.Deposit).Methods("POST")
	protected.HandleFunc("/cards", cardHandler.Issue).Methods("POST")
	protected.HandleFunc("/cards", cardHandler.List).Methods("GET")
	protected.HandleFunc("/transfer", transferHandler.Transfer).Methods("POST")
	protected.HandleFunc("/credits", creditHandler.Create).Methods("POST")
	protected.HandleFunc("/credits/{creditId}/schedule", creditHandler.Schedule).Methods("GET")
	protected.HandleFunc("/analytics/accounts/{accountId}/monthly", analyticsHandler.MonthlyStats).Methods("GET")
	protected.HandleFunc("/analytics/accounts/{accountId}/predict", analyticsHandler.PredictBalance).Methods("GET")
	protected.HandleFunc("/analytics/credit-load", analyticsHandler.CreditLoad).Methods("GET")

	addr := ":8080"
	logger.Infof("server started on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		logger.Fatal(err)
	}
}
