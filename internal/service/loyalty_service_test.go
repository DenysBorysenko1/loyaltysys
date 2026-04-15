package service_test

import (
	"errors"
	"testing"

	"gophermart/internal/repository"
	"gophermart/internal/service"

	"github.com/stretchr/testify/assert"
)

func TestErrorHelpers(t *testing.T) {
	assert.True(t, service.IsBadOrderFormat(service.ErrBadOrderFormat))
	assert.False(t, service.IsBadOrderFormat(errors.New("other")))

	assert.True(t, service.IsInvalidLuhn(service.ErrInvalidLuhn))
	assert.False(t, service.IsInvalidLuhn(errors.New("other")))

	assert.True(t, service.IsBadWithdraw(service.ErrBadWithdraw))
	assert.False(t, service.IsBadWithdraw(errors.New("other")))

	assert.True(t, errors.Is(service.ErrInsufficientFunds, repository.ErrInsufficientFunds))
}
