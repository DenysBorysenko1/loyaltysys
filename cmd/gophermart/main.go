package main

import (
	"context"
	"database/sql"
	"errors"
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
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	config.Load()
	if err := logger.Initialize(config.Cfg.LogLevel); err != nil {
		panic(err)
	}

	sqlxDB, err := openPostgres()
	if err != nil {
		logger.Log.Fatal("database", zap.Error(err))
	}
	defer sqlxDB.Close()

	postgresRepository := repository.NewPostgresRepository(sqlxDB)

	authService := service.NewAuthService(postgresRepository)
	loyaltyService := service.NewLoyaltyService(postgresRepository)

	accrualClient := accrual.NewClient(config.Cfg.AccrualSystemAddress)
	worker := accrual.NewWorker(postgresRepository, accrualClient)

	ctx, cancel := context.WithCancel(context.Background())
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

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	cancel()
	_ = server.Shutdown(shutdownCtx)
}

func openPostgres() (*sqlx.DB, error) {
	if config.Cfg.DatabaseURI == "" {
		return nil, errors.New("DATABASE_URI is required")
	}

	db, err := sql.Open("pgx", config.Cfg.DatabaseURI)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}

	if err := dbpkg.RunMigrations(db); err != nil {
		_ = db.Close()
		return nil, err
	}

	return sqlx.NewDb(db, "pgx"), nil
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
