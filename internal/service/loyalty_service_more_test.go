package service_test

import (
	"errors"
	"testing"

	"gophermart/internal/model"
	"gophermart/internal/repository"
	"gophermart/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeLoyaltyRepo struct {
	getOrder func(string) (model.Order, error)
	insert   func(string, string) error
	list     func(string) ([]model.Order, error)
	user     func(string) (model.User, error)
	withdraw func(string, string, float64) error
	wlist    func(string) ([]model.Withdrawal, error)
}

func (f *fakeLoyaltyRepo) GetOrderByNumber(number string) (model.Order, error) {
	if f.getOrder != nil {
		return f.getOrder(number)
	}
	return model.Order{}, repository.ErrNotFound
}

func (f *fakeLoyaltyRepo) InsertOrder(userID, orderNumber string) error {
	if f.insert != nil {
		return f.insert(userID, orderNumber)
	}
	return nil
}

func (f *fakeLoyaltyRepo) ListOrdersByUser(userID string) ([]model.Order, error) {
	if f.list != nil {
		return f.list(userID)
	}
	return nil, nil
}

func (f *fakeLoyaltyRepo) GetUserByID(id string) (model.User, error) {
	if f.user != nil {
		return f.user(id)
	}
	return model.User{}, repository.ErrNotFound
}

func (f *fakeLoyaltyRepo) Withdraw(userID, orderNumber string, sum float64) error {
	if f.withdraw != nil {
		return f.withdraw(userID, orderNumber, sum)
	}
	return nil
}

func (f *fakeLoyaltyRepo) ListWithdrawalsByUser(userID string) ([]model.Withdrawal, error) {
	if f.wlist != nil {
		return f.wlist(userID)
	}
	return nil, nil
}

func TestUploadOrderAccepted(t *testing.T) {
	repo := &fakeLoyaltyRepo{
		getOrder: func(s string) (model.Order, error) {
			return model.Order{}, repository.ErrNotFound
		},
		insert: func(userID, orderNumber string) error {
			assert.Equal(t, "u1", userID)
			assert.Equal(t, "12345678903", orderNumber)
			return nil
		},
	}
	svc := service.NewLoyaltyService(repo)
	res, err := svc.UploadOrder("u1", "12345678903")
	require.NoError(t, err)
	assert.Equal(t, service.UploadAccepted, res)
}

func TestUploadOrderSameUser(t *testing.T) {
	repo := &fakeLoyaltyRepo{
		getOrder: func(s string) (model.Order, error) {
			return model.Order{UserID: "u1", OrderNumber: "12345678903"}, nil
		},
	}
	svc := service.NewLoyaltyService(repo)
	res, err := svc.UploadOrder("u1", "12345678903")
	require.NoError(t, err)
	assert.Equal(t, service.UploadAlreadySameUser, res)
}

func TestUploadOrderConflict(t *testing.T) {
	repo := &fakeLoyaltyRepo{
		getOrder: func(s string) (model.Order, error) {
			return model.Order{UserID: "other", OrderNumber: "12345678903"}, nil
		},
	}
	svc := service.NewLoyaltyService(repo)
	res, err := svc.UploadOrder("u1", "12345678903")
	require.NoError(t, err)
	assert.Equal(t, service.UploadOrderConflict, res)
}

func TestUploadOrderDBError(t *testing.T) {
	repo := &fakeLoyaltyRepo{
		getOrder: func(s string) (model.Order, error) {
			return model.Order{}, errors.New("db down")
		},
	}
	svc := service.NewLoyaltyService(repo)
	_, err := svc.UploadOrder("u1", "12345678903")
	assert.Error(t, err)
}

func TestWithdrawBadSum(t *testing.T) {
	svc := service.NewLoyaltyService(&fakeLoyaltyRepo{})
	err := svc.Withdraw("u1", "12345678903", 0)
	assert.ErrorIs(t, err, service.ErrBadWithdraw)
}
