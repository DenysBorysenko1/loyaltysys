package handler

import (
	"encoding/json"
	"net/http"

	appctx "gophermart/internal/context"
	"gophermart/internal/dto"
	"gophermart/internal/service"

	"go.uber.org/zap"
)

func Balance(svc service.LoyaltyServiceInterface, log *zap.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := appctx.UserID(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		current, withdrawn, err := svc.GetBalance(userID)
		if err != nil {
			log.Info("get balance", zap.Error(err))
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(dto.BalanceResponse{
			Current:   current,
			Withdrawn: withdrawn,
		}); err != nil {
			log.Info("encode balance", zap.Error(err))
		}
	}
}
