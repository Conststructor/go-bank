package handler

import (
	"encoding/json"
	"net/http"

	"go-bank/src/service"
)

type CardHandler struct {
	service *service.CardService
}

func NewCardHandler(s *service.CardService) *CardHandler {
	return &CardHandler{service: s}
}

func (h *CardHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().
		Value("user_id").(int)

	var req struct {
		AccountID int `json:"account_id"`
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "bad request", 400)
		return
	}

	card, pan, cvv, err := h.service.Create(userID, req.AccountID)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"card_id": card.CradId,
		"pan":     pan,
		"cvv":     cvv,
	})
}

func (h *CardHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().
		Value("user_id").(int)

	cards, err := h.service.GetAll(userID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(cards)
}
