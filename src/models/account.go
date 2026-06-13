package models

type Account struct {
	AccountId int     `json:"account_id"`
	UserID    int     `json:"user_id"`
	Balance   float64 `json:"balance"`
	Currency  string  `json:"currency"`
}
