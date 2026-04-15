package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	appctx "gophermart/internal/context"
	"gophermart/internal/dto"
	"gophermart/internal/service"

	"go.uber.org/zap"
)

func Withdraw(svc service.LoyaltyServiceInterface, log *zap.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := appctx.UserID(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
		if err != nil {
			log.Info("read withdraw body", zap.Error(err))
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		var req dto.WithdrawRequest
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		err = svc.Withdraw(userID, req.Order, req.Sum)
		if err != nil {
			if errors.Is(err, service.ErrInsufficientFunds) {
				http.Error(w, "Payment Required", http.StatusPaymentRequired)
				return
			}
			if service.IsInvalidLuhn(err) {
				http.Error(w, "Unprocessable Entity", http.StatusUnprocessableEntity)
				return
			}
			if service.IsBadWithdraw(err) {
				http.Error(w, "Bad request", http.StatusBadRequest)
				return
			}
			log.Info("withdraw", zap.Error(err))
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}
