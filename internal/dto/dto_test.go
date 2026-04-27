package dto_test

import (
	"testing"
	"time"

	"gophermart/internal/dto"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithdrawalFromTime(t *testing.T) {
	ts := time.Date(2020, 12, 9, 16, 9, 57, 0, time.FixedZone("MSK", 3*3600))
	w := dto.WithdrawalFromTime("2377225624", 500, ts)
	assert.Equal(t, "2377225624", w.Order)
	assert.Equal(t, 500.0, w.Sum)
	assert.Contains(t, w.ProcessedAt, "2020-12-09")
}

func TestOrderFromUploadedAt(t *testing.T) {
	ts := time.Date(2020, 12, 10, 15, 15, 45, 0, time.FixedZone("MSK", 3*3600))
	acr := 500.0
	o := dto.OrderFromUploadedAt("9278923470", "PROCESSED", &acr, ts)
	assert.Equal(t, "9278923470", o.Number)
	assert.Equal(t, "PROCESSED", o.Status)
	require.NotNil(t, o.Accrual)
	assert.Equal(t, 500.0, *o.Accrual)
	assert.Contains(t, o.UploadedAt, "2020-12-10")
}
