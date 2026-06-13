package service

import (
	"database/sql"
	"fmt"
	"go-bank/src/middleware"
	"go-bank/src/models"
	"go-bank/src/repository"

	"github.com/sirupsen/logrus"
)

type CreditService struct {
	db           *sql.DB
	creditRepo   *repository.CreditRepository
	accountRepo  *repository.AccountRepository
	scheduleRepo *repository.ScheduleRepository
}

func NewCreditService(db *sql.DB, creditRepo *repository.CreditRepository, accountRepo *repository.AccountRepository, scheduleRepo *repository.ScheduleRepository) *CreditService {
	return &CreditService{
		db:           db,
		creditRepo:   creditRepo,
		accountRepo:  accountRepo,
		scheduleRepo: scheduleRepo,
	}
}

func (s *CreditService) Create(userID int, accountID int, principal float64, months int) error {

	account, err := s.accountRepo.FindByID(accountID)
	if err != nil {
		return err
	}

	if account.UserID != userID {
		return ErrAccessDenied
	}

	// rate := 15.0 // позже заменим на ЦБ

	// получаем ставку от цб
	cbRate, err := middleware.GetCentralBankRate()
	if err != nil {
		return fmt.Errorf("получение ставки ЦБ: %w", err)
	}

	monthly := CalculateAnnuity(principal, cbRate, months)

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	credit := &models.Credit{
		UserID:         userID,
		AccountID:      accountID,
		Principal:      principal,
		AnnualRate:     cbRate,
		TermMonths:     months,
		MonthlyPayment: monthly,
		RemainingDebt:  principal,
	}

	err = s.creditRepo.Create(tx, credit)
	if err != nil {
		return err
	}

	err = s.scheduleRepo.CreateSchedule(tx, credit.ID, monthly, months)
	if err != nil {
		return err
	}

	err = s.accountRepo.TopUpTx(tx, accountID, principal)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (s *CreditService) GetSchedule(userID int, creditID int) ([]models.Payment, error) {

	credit, err := s.creditRepo.FindByID(creditID)
	if err != nil {
		return nil, err
	}

	if credit.UserID != userID {
		return nil, ErrAccessDenied
	}

	return s.scheduleRepo.FindByCreditID(creditID)
}

func (s *CreditService) ProcessDuePayments() {
	payments, err := s.scheduleRepo.FindDue()
	if err != nil {
		return
	}

	for _, p := range payments {

		credit, err := s.creditRepo.FindByID(p.CreditID)
		if err != nil {
			continue
		}

		account, err := s.accountRepo.FindByID(credit.AccountID)
		if err != nil {
			continue
		}

		if account.Balance >= p.Amount {

			err = s.accountRepo.Withdraw(account.AccountId, p.Amount)
			if err != nil {
				continue
			}

			err = s.scheduleRepo.MarkPaid(p.ID)
			if err != nil {
				logrus.WithError(err).Error("Failed to mark payment as paid")
				continue
			}

		} else {
			penalty := p.Amount * 0.10
			err = s.scheduleRepo.MarkOverdue(p.ID, penalty)
			if err != nil {
				logrus.WithError(err).Error("Failed to mark payment as overdue")
				continue
			}
		}
	}
}
