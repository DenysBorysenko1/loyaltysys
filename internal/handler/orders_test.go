package handler_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	appctx "gophermart/internal/context"
	"gophermart/internal/handler"
	"gophermart/internal/model"
	"gophermart/internal/service"
	"gophermart/internal/service/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestUploadOrder(t *testing.T) {
	const uid = "user-1"

	tests := []struct {
		name       string
		method     string
		body       string
		uploadFn   func(userID, order string) (service.UploadOrderResult, error)
		wantCode   int
		withUserID bool
	}{
		{
			name:   "accepted",
			method: http.MethodPost,
			body:   "12345678903",
			uploadFn: func(userID, order string) (service.UploadOrderResult, error) {
				return service.UploadAccepted, nil
			},
			wantCode:   http.StatusAccepted,
			withUserID: true,
		},
		{
			name:   "same user",
			method: http.MethodPost,
			body:   "12345678903",
			uploadFn: func(userID, order string) (service.UploadOrderResult, error) {
				return service.UploadAlreadySameUser, nil
			},
			wantCode:   http.StatusOK,
			withUserID: true,
		},
		{
			name:   "conflict",
			method: http.MethodPost,
			body:   "12345678903",
			uploadFn: func(userID, order string) (service.UploadOrderResult, error) {
				return service.UploadOrderConflict, nil
			},
			wantCode:   http.StatusConflict,
			withUserID: true,
		},
		{
			name:       "no body",
			method:     http.MethodPost,
			body:       "",
			wantCode:   http.StatusBadRequest,
			withUserID: true,
		},
		{
			name:   "no context user",
			method: http.MethodPost,
			body:   "12345678903",
			uploadFn: func(userID, order string) (service.UploadOrderResult, error) {
				return service.UploadAccepted, nil
			},
			wantCode:   http.StatusUnauthorized,
			withUserID: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mocks.MockLoyaltyService{UploadOrderFunc: tt.uploadFn}
			req := httptest.NewRequest(tt.method, "/api/user/orders", strings.NewReader(tt.body))
			if tt.withUserID {
				req = req.WithContext(appctx.WithUserID(req.Context(), uid))
			}
			w := httptest.NewRecorder()
			handler.UploadOrder(svc, zap.NewNop())(w, req)

			res := w.Result()
			defer res.Body.Close()
			_, _ = io.ReadAll(res.Body)
			assert.Equal(t, tt.wantCode, res.StatusCode)
		})
	}
}

func TestListOrdersEmpty(t *testing.T) {
	svc := &mocks.MockLoyaltyService{
		ListOrdersFunc: func(userID string) ([]model.Order, error) {
			return nil, nil
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/user/orders", nil)
	req = req.WithContext(appctx.WithUserID(req.Context(), "u1"))
	w := httptest.NewRecorder()
	handler.ListOrders(svc, zap.NewNop())(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestListOrdersJSON(t *testing.T) {
	ts := time.Date(2020, 12, 10, 15, 15, 45, 0, time.FixedZone("MSK", 3*3600))
	acr := 500.0
	svc := &mocks.MockLoyaltyService{
		ListOrdersFunc: func(userID string) ([]model.Order, error) {
			return []model.Order{
				{
					OrderNumber: "9278923470",
					Status:      model.OrderStatusProcessed,
					Accrual:     &acr,
					UploadedAt:  ts,
				},
			}, nil
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/api/user/orders", nil)
	req = req.WithContext(appctx.WithUserID(req.Context(), "u1"))
	w := httptest.NewRecorder()
	handler.ListOrders(svc, zap.NewNop())(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var out []map[string]any
	require.NoError(t, json.NewDecoder(w.Body).Decode(&out))
	require.Len(t, out, 1)
	assert.Equal(t, "9278923470", out[0]["number"])
	assert.Equal(t, "PROCESSED", out[0]["status"])
	assert.Equal(t, 500.0, out[0]["accrual"])
}
