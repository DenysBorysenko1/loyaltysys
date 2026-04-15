package accrual_test

import (
	"context"
	"testing"
	"time"

	"gophermart/internal/accrual"
	"gophermart/internal/config"
	"gophermart/internal/repository"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
)

func TestWorkerRunNoAccrualAddress(t *testing.T) {
	config.Load()
	config.Cfg.AccrualSystemAddress = ""

	db, _, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()
	repo := repository.NewPostgresRepository(sqlx.NewDb(db, "sqlmock"))
	w := accrual.NewWorker(repo, accrual.NewClient(""))

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		w.Run(ctx)
		close(done)
	}()
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not stop")
	}
}
