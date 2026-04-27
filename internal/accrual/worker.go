package accrual

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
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

	pauseUntilNano int64
}

func NewWorker(repo *repository.PostgresRepository, client *Client) *Worker {
	return &Worker{repo: repo, client: client}
}

const workerPoolSize = 5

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
	if err != nil {
		logger.Log.Info("accrual worker: list orders", zap.Error(err))
		return
	}
	logger.Log.Info("accrual worker: orders to process", zap.Int("orders", len(orders)))

	jobs := make(chan model.Order)
	var wg sync.WaitGroup

	for range workerPoolSize {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case ord, ok := <-jobs:
					if !ok {
						return
					}
					w.handleOrder(ctx, ord)
				}
			}
		}()
	}

	for _, ord := range orders {
		select {
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return
		case jobs <- ord:
		}
	}

	close(jobs)
	wg.Wait()
}

func (w *Worker) handleOrder(ctx context.Context, ord model.Order) {
	if !w.waitIfRateLimited(ctx) {
		return
	}

	res, err := w.client.GetOrder(ord.OrderNumber)
	if err != nil {
		var rateLimitErr *RateLimitError
		if errors.As(err, &rateLimitErr) {
			w.pauseWorkers(rateLimitErr.RetryAfter)
			return
		}
		logger.Log.Info("accrual worker: request failed", zap.String("order", ord.OrderNumber), zap.Error(err))
		return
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

func (w *Worker) pauseWorkers(seconds int) {
	if seconds <= 0 {
		seconds = 60
	}

	newDeadline := time.Now().Add(time.Duration(seconds) * time.Second).UnixNano()
	for {
		current := atomic.LoadInt64(&w.pauseUntilNano)
		if current >= newDeadline {
			return
		}
		if atomic.CompareAndSwapInt64(&w.pauseUntilNano, current, newDeadline) {
			logger.Log.Info("accrual worker: received rate limit, pausing workers", zap.Int("retry_after", seconds))
			return
		}
	}
}

func (w *Worker) waitIfRateLimited(ctx context.Context) bool {
	pauseUntil := atomic.LoadInt64(&w.pauseUntilNano)
	if pauseUntil == 0 {
		return true
	}

	waitDuration := time.Until(time.Unix(0, pauseUntil))
	if waitDuration <= 0 {
		atomic.CompareAndSwapInt64(&w.pauseUntilNano, pauseUntil, 0)
		return true
	}

	timer := time.NewTimer(waitDuration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		atomic.CompareAndSwapInt64(&w.pauseUntilNano, pauseUntil, 0)
		return true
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
