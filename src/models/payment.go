package models

import "time"

type Payment struct {
	ID       int        `json:"id"`
	CreditID int        `json:"credit_id"`
	DueDate  time.Time  `json:"due_date"`
	Amount   float64    `json:"amount"`
	Status   string     `json:"status"`
	Penalty  float64    `json:"penalty"`
	PaidAt   *time.Time `json:"paid_at,omitempty"`
}
