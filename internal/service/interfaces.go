package service

import "gophermart/internal/model"

type AuthServiceInterface interface {
	Register(login, password string) (string, error)
	Login(login, password string) (string, error)
}

type LoyaltyServiceInterface interface {
	UploadOrder(userID, orderNumber string) (UploadOrderResult, error)
	ListOrders(userID string) ([]model.Order, error)
	GetBalance(userID string) (current float64, withdrawn float64, err error)
	Withdraw(userID, orderNumber string, sum float64) error
	ListWithdrawals(userID string) ([]model.Withdrawal, error)
}
