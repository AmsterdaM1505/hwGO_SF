package scheduler

import (
	"context"
	"time"

	"bank-api/internal/service"
)

func StartScheduler(s *service.CreditService, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			s.ProcessOverduePayments(context.Background())
		}
	}()
}
