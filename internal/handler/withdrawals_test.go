package handler_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	appctx "gophermart/internal/context"
	"gophermart/internal/handler"
	"gophermart/internal/model"
	"gophermart/internal/service/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestWithdrawalsEmpty(t *testing.T) {
	svc := &mocks.MockLoyaltyService{
		ListWithdrawalsFunc: func(userID string) ([]model.Withdrawal, error) {
			return nil, nil
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/user/withdrawals", nil)
	req = req.WithContext(appctx.WithUserID(req.Context(), "u1"))
	w := httptest.NewRecorder()
	handler.Withdrawals(svc, zap.NewNop())(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestWithdrawalsJSON(t *testing.T) {
	ts := time.Date(2020, 12, 9, 16, 9, 57, 0, time.FixedZone("MSK", 3*3600))
	svc := &mocks.MockLoyaltyService{
		ListWithdrawalsFunc: func(userID string) ([]model.Withdrawal, error) {
			return []model.Withdrawal{
				{OrderNumber: "2377225624", Sum: 500, ProcessedAt: ts},
			}, nil
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/user/withdrawals", nil)
	req = req.WithContext(appctx.WithUserID(req.Context(), "u1"))
	w := httptest.NewRecorder()
	handler.Withdrawals(svc, zap.NewNop())(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var out []map[string]any
	require.NoError(t, json.NewDecoder(w.Body).Decode(&out))
	require.Len(t, out, 1)
	assert.Equal(t, "2377225624", out[0]["order"])
	assert.Equal(t, 500.0, out[0]["sum"])
}

func TestWithdrawalsUnauthorized(t *testing.T) {
	svc := &mocks.MockLoyaltyService{}
	req := httptest.NewRequest(http.MethodGet, "/api/user/withdrawals", nil)
	w := httptest.NewRecorder()
	handler.Withdrawals(svc, zap.NewNop())(w, req)

	res := w.Result()
	defer res.Body.Close()
	_, _ = io.ReadAll(res.Body)
	assert.Equal(t, http.StatusUnauthorized, res.StatusCode)
}
