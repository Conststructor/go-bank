package service

import (
	"errors"

	"go-bank/src/models"
	"go-bank/src/repository"
	"go-bank/src/security"
)

type CardService struct {
	cardRepo    *repository.CardRepository
	accountRepo *repository.AccountRepository
}

func NewCardService(cardRepo *repository.CardRepository, accountRepo *repository.AccountRepository) *CardService {
	return &CardService{
		cardRepo:    cardRepo,
		accountRepo: accountRepo,
	}
}

func (s *CardService) Create(userID int, accountID int) (*models.Card, string, string, error) {

	account, err := s.accountRepo.FindByID(accountID)
	if err != nil {
		return nil, "", "", err
	}

	if account.UserID != userID {
		return nil, "", "", errors.New("access denied")
	}

	pan, err := security.GeneratePAN()
	if err != nil {
		return nil, "", "", err
	}
	panHMAC := security.ComputeHMAC(pan)

	expiry := security.GenerateExpiry()

	cvv, err := security.GenerateCVV()
	if err != nil {
		return nil, "", "", err
	}

	cvvHash, err := security.Hash(cvv)
	if err != nil {
		return nil, "", "", err
	}

	encPAN, err := security.Encrypt(pan)
	if err != nil {
		return nil, "", "", err
	}

	encExpiry, err := security.Encrypt(expiry)
	if err != nil {
		return nil, "", "", err
	}

	card := &models.Card{

		AccountId:  accountID,
		CardNumber: encPAN,
		Expire:     encExpiry,
		HMAC:       panHMAC,
		CVVHash:    cvvHash,
	}

	err = s.cardRepo.Create(card)
	if err != nil {
		return nil, "", "", err
	}

	return card, pan, cvv, nil
}

func (s *CardService) GetAll(userID int) ([]models.Card, error) {

	cards, err := s.cardRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	result := make([]models.Card, 0, len(cards))

	for _, card := range cards {

		pan, err := security.Decrypt(card.CardNumber)
		if err != nil {
			return nil, err
		}

		expiry, err := security.Decrypt(card.Expire)
		if err != nil {
			return nil, err
		}

		// проверка целостности
		if security.ComputeHMAC(pan) != card.HMAC {
			return nil, errors.New("card integrity violation")
		}

		result = append(
			result,
			models.Card{
				CradId:     card.CradId,
				AccountId:  card.AccountId,
				CardNumber: pan,
				Expire:     expiry,
			},
		)
	}

	return result, nil
}
