package service

import "gophermart/internal/model"

type LoyaltyRepository interface {
	GetOrderByNumber(number string) (model.Order, error)
	InsertOrder(userID, orderNumber string) error
	ListOrdersByUser(userID string) ([]model.Order, error)
	GetUserByID(id string) (model.User, error)
	Withdraw(userID, orderNumber string, sum float64) error
	ListWithdrawalsByUser(userID string) ([]model.Withdrawal, error)
}
