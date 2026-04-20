package accrual

import (
	"context"
	"net/http"
	"strings"
	"time"

	"gophermart/internal/config"
	"gophermart/internal/logger"
	"gophermart/internal/model"
	"gophermart/internal/repository"

	"go.uber.org/zap"
)

const (
	accrualStatusRegistered = "REGISTERED"
	accrualStatusProcessing = "PROCESSING"
	accrualStatusInvalid    = "INVALID"
	accrualStatusProcessed  = "PROCESSED"
)

type Worker struct {
	repo   *repository.PostgresRepository
	client *Client
}

func NewWorker(repo *repository.PostgresRepository, client *Client) *Worker {
	return &Worker{repo: repo, client: client}
}

func (w *Worker) Run(ctx context.Context) {
	if w.client == nil || strings.TrimSpace(config.Cfg.AccrualSystemAddress) == "" {
		logger.Log.Warn("accrual worker disabled: empty AccrualSystemAddress")
		return
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.processBatch(ctx)
		}
	}
}

func (w *Worker) processBatch(ctx context.Context) {
	orders, err := w.repo.ListOrdersPendingAccrual(50)
	logger.Log.Info("Orders to process count: ", zap.Int("orders", len(orders)))

	if err != nil {
		logger.Log.Info("accrual worker: list orders", zap.Error(err))
		return
	}

	for _, ord := range orders {
		if ctx.Err() != nil {
			return
		}
		w.handleOrder(ctx, ord)
	}
}

func (w *Worker) handleOrder(ctx context.Context, ord model.Order) {
	res, err := w.client.GetOrder(ord.OrderNumber)
	if err != nil {
		logger.Log.Info("accrual worker: request failed", zap.String("order", ord.OrderNumber), zap.Error(err))
		return
	}

	for res.HTTPStatus == http.StatusTooManyRequests {
		wait := res.RetryAfter
		if wait <= 0 {
			wait = 60
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(wait) * time.Second):
		}
		res, err = w.client.GetOrder(ord.OrderNumber)
		if err != nil {
			logger.Log.Info("accrual worker: retry failed", zap.String("order", ord.OrderNumber), zap.Error(err))
			return
		}
	}

	switch res.HTTPStatus {
	case http.StatusNoContent:
		return
	case http.StatusOK:
		w.applyAccrualStatus(ord, res.Order)
	default:
		logger.Log.Info("accrual worker: unexpected status",
			zap.String("order", ord.OrderNumber), zap.Int("status", res.HTTPStatus))
	}
}

func (w *Worker) applyAccrualStatus(ord model.Order, body AccrualOrderResponse) {
	switch body.Status {
	case accrualStatusRegistered, accrualStatusProcessing:
		if ord.Status != model.OrderStatusProcessing {
			if err := w.repo.SetOrderStatus(ord.ID, model.OrderStatusProcessing, nil); err != nil {
				logger.Log.Info("accrual worker: update status", zap.Error(err))
			}
		}
	case accrualStatusInvalid:
		if err := w.repo.FinalizeInvalidOrder(ord.ID); err != nil {
			logger.Log.Info("accrual worker: finalize invalid", zap.Error(err))
		}
	case accrualStatusProcessed:
		var accrual float64
		if body.Accrual != nil {
			accrual = *body.Accrual
		}
		if err := w.repo.FinalizeProcessedOrder(ord.UserID, ord.ID, accrual); err != nil {
			logger.Log.Info("accrual worker: finalize processed", zap.Error(err))
		}
	default:
		logger.Log.Info("accrual worker: unknown status", zap.String("status", body.Status))
	}
}
