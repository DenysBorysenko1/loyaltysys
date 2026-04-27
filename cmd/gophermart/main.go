package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gophermart/internal/accrual"
	"gophermart/internal/config"
	dbpkg "gophermart/internal/db"
	"gophermart/internal/handler"
	"gophermart/internal/logger"
	"gophermart/internal/middleware"
	"gophermart/internal/repository"
	"gophermart/internal/service"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

func main() {
	config.Load()
	if err := logger.Initialize(config.Cfg.LogLevel); err != nil {
		log.Fatal(err)
	}

	sqlxDB, err := dbpkg.OpenPostgres(config.Cfg.DatabaseURI)
	if err != nil {
		logger.Log.Fatal("database", zap.Error(err))
	}
	defer sqlxDB.Close()

	postgresRepository := repository.NewPostgresRepository(sqlxDB)

	authService := service.NewAuthService(postgresRepository)
	loyaltyService := service.NewLoyaltyService(postgresRepository)

	accrualClient := accrual.NewClient(config.Cfg.AccrualSystemAddress)
	worker := accrual.NewWorker(postgresRepository, accrualClient)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go worker.Run(ctx)

	router := newRouter(authService, loyaltyService)

	logger.Log.Info("Starting server", zap.String("address", config.Cfg.RunAddress))

	server := &http.Server{
		Addr:    config.Cfg.RunAddress,
		Handler: router,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("listen", zap.Error(err))
		}
	}()

	<-ctx.Done()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	cancel()
	_ = server.Shutdown(shutdownCtx)
}

func newRouter(auth service.AuthServiceInterface, loyalty service.LoyaltyServiceInterface) chi.Router {
	r := chi.NewRouter()

	r.Use(logger.WithLogging)
	r.Use(middleware.WithCompress)

	r.Post("/api/user/register", handler.Register(auth, logger.Log))
	r.Post("/api/user/login", handler.Login(auth, logger.Log))

	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(logger.Log))

		r.Post("/api/user/orders", handler.UploadOrder(loyalty, logger.Log))
		r.Get("/api/user/orders", handler.ListOrders(loyalty, logger.Log))

		r.Get("/api/user/balance", handler.Balance(loyalty, logger.Log))
		r.Post("/api/user/balance/withdraw", handler.Withdraw(loyalty, logger.Log))

		r.Get("/api/user/withdrawals", handler.Withdrawals(loyalty, logger.Log))
	})

	return r
}
