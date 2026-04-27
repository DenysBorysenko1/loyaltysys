package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	appctx "gophermart/internal/context"
	"gophermart/internal/dto"
	"gophermart/internal/model"
	"gophermart/internal/service"

	"go.uber.org/zap"
)

func UploadOrder(svc service.LoyaltyServiceInterface, log *zap.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := appctx.UserID(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
		if err != nil {
			log.Info("read order body", zap.Error(err))
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		orderNumber := string(body)
		if orderNumber == "" {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		res, err := svc.UploadOrder(userID, orderNumber)
		if err != nil {
			if service.IsBadOrderFormat(err) {
				http.Error(w, "Bad request", http.StatusBadRequest)
				return
			}
			if service.IsInvalidLuhn(err) {
				http.Error(w, "Unprocessable Entity", http.StatusUnprocessableEntity)
				return
			}
			log.Info("upload order", zap.Error(err))
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		switch res {
		case service.UploadAccepted:
			w.WriteHeader(http.StatusAccepted)
		case service.UploadAlreadySameUser:
			w.WriteHeader(http.StatusOK)
		case service.UploadOrderConflict:
			http.Error(w, "Conflict", http.StatusConflict)
		}
	}
}

func ListOrders(svc service.LoyaltyServiceInterface, log *zap.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := appctx.UserID(r.Context())
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		orders, err := svc.ListOrders(userID)
		if err != nil {
			log.Info("list orders", zap.Error(err))
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		if len(orders) == 0 {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		out := make([]dto.OrderResponse, 0, len(orders))
		for _, o := range orders {
			out = append(out, mapOrder(o))
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(out); err != nil {
			log.Info("encode orders", zap.Error(err))
		}
	}
}

func mapOrder(o model.Order) dto.OrderResponse {
	resp := dto.OrderResponse{
		Number:     o.OrderNumber,
		Status:     o.Status,
		UploadedAt: o.UploadedAt.Format(time.RFC3339),
	}
	if o.Status == model.OrderStatusProcessed && o.Accrual != nil {
		resp.Accrual = o.Accrual
	}
	return resp
}
