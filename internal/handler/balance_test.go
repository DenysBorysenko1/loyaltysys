package handler_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	appctx "gophermart/internal/context"
	"gophermart/internal/handler"
	"gophermart/internal/service/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestBalance(t *testing.T) {
	svc := &mocks.MockLoyaltyService{
		GetBalanceFunc: func(userID string) (float64, float64, error) {
			return 500.5, 42, nil
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/user/balance", nil)
	req = req.WithContext(appctx.WithUserID(req.Context(), "u1"))
	w := httptest.NewRecorder()
	handler.Balance(svc, zap.NewNop())(w, req)

	res := w.Result()
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Contains(t, string(body), `"current":500.5`)
	assert.Contains(t, string(body), `"withdrawn":42`)
}

func TestBalanceUnauthorized(t *testing.T) {
	svc := &mocks.MockLoyaltyService{}
	req := httptest.NewRequest(http.MethodGet, "/api/user/balance", nil)
	w := httptest.NewRecorder()
	handler.Balance(svc, zap.NewNop())(w, req)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}
