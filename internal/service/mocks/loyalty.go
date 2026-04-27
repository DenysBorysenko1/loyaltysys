package mocks

import (
	"gophermart/internal/model"
	"gophermart/internal/service"
)

type MockLoyaltyService struct {
	UploadOrderFunc     func(userID, orderNumber string) (service.UploadOrderResult, error)
	ListOrdersFunc      func(userID string) ([]model.Order, error)
	GetBalanceFunc      func(userID string) (float64, float64, error)
	WithdrawFunc        func(userID, orderNumber string, sum float64) error
	ListWithdrawalsFunc func(userID string) ([]model.Withdrawal, error)
}

func (m *MockLoyaltyService) UploadOrder(userID, orderNumber string) (service.UploadOrderResult, error) {
	if m.UploadOrderFunc != nil {
		return m.UploadOrderFunc(userID, orderNumber)
	}
	return service.UploadAccepted, nil
}

func (m *MockLoyaltyService) ListOrders(userID string) ([]model.Order, error) {
	if m.ListOrdersFunc != nil {
		return m.ListOrdersFunc(userID)
	}
	return nil, nil
}

func (m *MockLoyaltyService) GetBalance(userID string) (float64, float64, error) {
	if m.GetBalanceFunc != nil {
		return m.GetBalanceFunc(userID)
	}
	return 0, 0, nil
}

func (m *MockLoyaltyService) Withdraw(userID, orderNumber string, sum float64) error {
	if m.WithdrawFunc != nil {
		return m.WithdrawFunc(userID, orderNumber, sum)
	}
	return nil
}

func (m *MockLoyaltyService) ListWithdrawals(userID string) ([]model.Withdrawal, error) {
	if m.ListWithdrawalsFunc != nil {
		return m.ListWithdrawalsFunc(userID)
	}
	return nil, nil
}
