package handler_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	appctx "gophermart/internal/context"
	"gophermart/internal/handler"
	"gophermart/internal/service"
	"gophermart/internal/service/mocks"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestWithdraw(t *testing.T) {
	tests := []struct {
		name   string
		fn     func(userID, order string, sum float64) error
		body   string
		want   int
		userID bool
	}{
		{
			name: "success",
			fn: func(userID, order string, sum float64) error {
				return nil
			},
			body:   `{"order":"2377225624","sum":751}`,
			want:   http.StatusOK,
			userID: true,
		},
		{
			name: "402",
			fn: func(userID, order string, sum float64) error {
				return service.ErrInsufficientFunds
			},
			body:   `{"order":"2377225624","sum":751}`,
			want:   http.StatusPaymentRequired,
			userID: true,
		},
		{
			name: "422 luhn",
			fn: func(userID, order string, sum float64) error {
				return service.ErrInvalidLuhn
			},
			body:   `{"order":"1","sum":1}`,
			want:   http.StatusUnprocessableEntity,
			userID: true,
		},
		{
			name:   "no user",
			body:   `{"order":"2377225624","sum":1}`,
			want:   http.StatusUnauthorized,
			userID: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mocks.MockLoyaltyService{WithdrawFunc: tt.fn}
			req := httptest.NewRequest(http.MethodPost, "/withdraw", strings.NewReader(tt.body))
			if tt.userID {
				req = req.WithContext(appctx.WithUserID(req.Context(), "u1"))
			}
			w := httptest.NewRecorder()
			handler.Withdraw(svc, zap.NewNop())(w, req)

			res := w.Result()
			defer res.Body.Close()
			_, _ = io.ReadAll(res.Body)
			assert.Equal(t, tt.want, res.StatusCode)
		})
	}
}
