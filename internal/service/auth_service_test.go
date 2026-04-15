package service_test

import (
	"testing"
	"time"

	"gophermart/internal/config"
	"gophermart/internal/repository"
	"gophermart/internal/service"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestAuthServiceLoginSuccess(t *testing.T) {
	config.Load()
	config.Cfg.JWTSecret = "test-secret-for-auth"
	config.Cfg.JWTExpiration = 3600

	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	require.NoError(t, err)

	ts := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"id", "login", "password", "current_balance", "total_withdrawn", "created_at"}).
		AddRow("uid-1", "alice", string(hash), 0.0, 0.0, ts)

	mock.ExpectQuery(`SELECT id, login, password, current_balance, total_withdrawn, created_at FROM users WHERE login`).
		WithArgs("alice").
		WillReturnRows(rows)

	repo := repository.NewPostgresRepository(sqlx.NewDb(db, "sqlmock"))
	svc := service.NewAuthService(repo)

	token, err := svc.Login("alice", "secret")
	require.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAuthServiceRegisterDuplicate(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	pgErr := &pgconn.PgError{Code: pgerrcode.UniqueViolation}
	mock.ExpectQuery(`INSERT INTO users`).
		WithArgs("alice", sqlmock.AnyArg()).
		WillReturnError(pgErr)

	repo := repository.NewPostgresRepository(sqlx.NewDb(db, "sqlmock"))
	svc := service.NewAuthService(repo)

	_, err = svc.Register("alice", "password")
	assert.ErrorIs(t, err, service.ErrLoginTaken)
}
