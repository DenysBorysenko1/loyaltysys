package service

import (
	"errors"
	"strings"

	"gophermart/internal/luhn"
	"gophermart/internal/model"
	"gophermart/internal/repository"
)

var (
	ErrBadOrderFormat    = errors.New("bad order format")
	ErrInvalidLuhn       = errors.New("invalid luhn")
	ErrInsufficientFunds = repository.ErrInsufficientFunds
	ErrBadWithdraw       = errors.New("bad withdraw sum")
)

type LoyaltyService struct {
	repo LoyaltyRepository
}

func NewLoyaltyService(repo LoyaltyRepository) *LoyaltyService {
	return &LoyaltyService{repo: repo}
}

type UploadOrderResult int

const (
	UploadAccepted UploadOrderResult = iota
	UploadAlreadySameUser
	UploadOrderConflict
)

func (s *LoyaltyService) UploadOrder(userID, orderNumber string) (UploadOrderResult, error) {
	orderNumber = strings.TrimSpace(orderNumber)
	if orderNumber == "" {
		return 0, ErrBadOrderFormat
	}
	if !luhn.Valid(orderNumber) {
		return 0, ErrInvalidLuhn
	}

	existing, err := s.repo.GetOrderByNumber(orderNumber)
	if err == nil {
		if existing.UserID == userID {
			return UploadAlreadySameUser, nil
		}
		return UploadOrderConflict, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return 0, err
	}

	if err := s.repo.InsertOrder(userID, orderNumber); err != nil {
		return 0, err
	}

	return UploadAccepted, nil
}

func IsBadOrderFormat(err error) bool {
	return errors.Is(err, ErrBadOrderFormat)
}

func IsInvalidLuhn(err error) bool {
	return errors.Is(err, ErrInvalidLuhn)
}

func (s *LoyaltyService) ListOrders(userID string) ([]model.Order, error) {
	return s.repo.ListOrdersByUser(userID)
}

func (s *LoyaltyService) GetBalance(userID string) (current float64, withdrawn float64, err error) {
	u, err := s.repo.GetUserByID(userID)
	if err != nil {
		return 0, 0, err
	}
	return u.CurrentBalance, u.TotalWithdrawn, nil
}

func (s *LoyaltyService) Withdraw(userID, orderNumber string, sum float64) error {
	orderNumber = strings.TrimSpace(orderNumber)
	if orderNumber == "" || !luhn.Valid(orderNumber) {
		return ErrInvalidLuhn
	}
	if sum <= 0 {
		return ErrBadWithdraw
	}

	err := s.repo.Withdraw(userID, orderNumber, sum)
	if errors.Is(err, repository.ErrInsufficientFunds) {
		return ErrInsufficientFunds
	}
	return err
}

func IsBadWithdraw(err error) bool {
	return errors.Is(err, ErrBadWithdraw)
}

func (s *LoyaltyService) ListWithdrawals(userID string) ([]model.Withdrawal, error) {
	return s.repo.ListWithdrawalsByUser(userID)
}
