package scheduler

import (
	"go-bank/src/service"
	"time"
)

func StartCreditScheduler(creditService *service.CreditService) {
	go func() {
		for {
			creditService.ProcessDuePayments()
			time.Sleep(12 * time.Hour)
		}
	}()
}
