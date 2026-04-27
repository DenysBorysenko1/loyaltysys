package handler

import (
	"encoding/json"
	"net/http"

	appctx "gophermart/internal/context"
	"gophermart/internal/dto"
	"gophermart/internal/service"

	"go.uber.org/zap"
)

func Withdrawals(svc service.LoyaltyServiceInterface, log *zap.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := appctx.UserID(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		rows, err := svc.ListWithdrawals(userID)
		if err != nil {
			log.Info("list withdrawals", zap.Error(err))
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		if len(rows) == 0 {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		out := make([]dto.WithdrawalResponse, 0, len(rows))
		for _, wrow := range rows {
			out = append(out, dto.WithdrawalFromTime(wrow.OrderNumber, wrow.Sum, wrow.ProcessedAt))
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(out); err != nil {
			log.Info("encode withdrawals", zap.Error(err))
		}
	}
}
