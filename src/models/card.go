package models

type Card struct {
	CradId     int    `json:"card_id"`
	CardNumber string `json:"card_num"`
	CVVHash    string
	AccountId  int    `json:"account_id"`
	HMAC       string `json:"hmac"`
	Expire     string `json:"expyre"`
}
