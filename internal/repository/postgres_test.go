package repository_test

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"gophermart/internal/model"
	"gophermart/internal/repository"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newMockRepo(t *testing.T) (*repository.PostgresRepository, sqlmock.Sqlmock, func()) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	sqlxDB := sqlx.NewDb(db, "sqlmock")
	repo := repository.NewPostgresRepository(sqlxDB)
	cleanup := func() { _ = db.Close() }
	return repo, mock, cleanup
}

func TestCreateUser(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	mock.ExpectQuery(`INSERT INTO users`).
		WithArgs("alice", "hash").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("550e8400-e29b-41d4-a716-446655440000"))

	id, err := repo.CreateUser("alice", "hash")
	require.NoError(t, err)
	assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", id)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUserByLoginNotFound(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	mock.ExpectQuery(`SELECT id, login, password, current_balance, total_withdrawn, created_at FROM users WHERE login`).
		WithArgs("x").
		WillReturnError(sql.ErrNoRows)

	_, err := repo.GetUserByLogin("x")
	assert.ErrorIs(t, err, repository.ErrNotFound)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetOrderByNumber(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	ts := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"id", "user_id", "order_number", "status", "accrual", "uploaded_at"}).
		AddRow("oid", "uid", "123", "NEW", nil, ts)

	mock.ExpectQuery(`SELECT id, user_id, order_number, status, accrual, uploaded_at FROM orders WHERE order_number`).
		WithArgs("123").
		WillReturnRows(rows)

	o, err := repo.GetOrderByNumber("123")
	require.NoError(t, err)
	assert.Equal(t, "123", o.OrderNumber)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestInsertOrder(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	mock.ExpectExec(`INSERT INTO orders`).
		WithArgs("uid", "12345678903", model.OrderStatusNew).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.InsertOrder("uid", "12345678903")
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestWithdrawInsufficient(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT current_balance FROM users WHERE id`).
		WithArgs("uid").
		WillReturnRows(sqlmock.NewRows([]string{"current_balance"}).AddRow(10.0))
	mock.ExpectRollback()

	err := repo.Withdraw("uid", "12345678903", 100)
	assert.ErrorIs(t, err, repository.ErrInsufficientFunds)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestWithdrawSuccess(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT current_balance FROM users WHERE id`).
		WithArgs("uid").
		WillReturnRows(sqlmock.NewRows([]string{"current_balance"}).AddRow(100.0))
	mock.ExpectExec(`UPDATE users SET current_balance`).
		WithArgs("uid", 50.0).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO withdrawals`).
		WithArgs("uid", "12345678903", 50.0).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err := repo.Withdraw("uid", "12345678903", 50)
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFinalizeProcessedOrder(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE orders SET status`).
		WithArgs("oid", model.OrderStatusProcessed, 25.5).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`UPDATE users SET current_balance`).
		WithArgs("uid", 25.5).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err := repo.FinalizeProcessedOrder("uid", "oid", 25.5)
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestIsUniqueViolation(t *testing.T) {
	assert.False(t, repository.IsUniqueViolation(errors.New("other")))
	pgErr := &pgconn.PgError{Code: pgerrcode.UniqueViolation}
	assert.True(t, repository.IsUniqueViolation(pgErr))
}

func TestListOrdersByUser(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	ts := time.Now()
	rows := sqlmock.NewRows([]string{"id", "user_id", "order_number", "status", "accrual", "uploaded_at"}).
		AddRow("o1", "u1", "1", "NEW", nil, ts)

	mock.ExpectQuery(`SELECT id, user_id, order_number, status, accrual, uploaded_at FROM orders WHERE user_id`).
		WithArgs("u1").
		WillReturnRows(rows)

	list, err := repo.ListOrdersByUser("u1")
	require.NoError(t, err)
	assert.Len(t, list, 1)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestListOrdersPendingAccrual(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	ts := time.Now()
	rows := sqlmock.NewRows([]string{"id", "user_id", "order_number", "status", "accrual", "uploaded_at"}).
		AddRow("o1", "u1", "1", model.OrderStatusNew, nil, ts)

	mock.ExpectQuery(`SELECT id, user_id, order_number, status, accrual, uploaded_at FROM orders`).
		WithArgs(model.OrderStatusNew, model.OrderStatusProcessing, 10).
		WillReturnRows(rows)

	list, err := repo.ListOrdersPendingAccrual(10)
	require.NoError(t, err)
	assert.Len(t, list, 1)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSetOrderStatus(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	mock.ExpectExec(`UPDATE orders SET status`).
		WithArgs("oid", model.OrderStatusProcessing, nil).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.SetOrderStatus("oid", model.OrderStatusProcessing, nil)
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFinalizeInvalidOrder(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	mock.ExpectExec(`UPDATE orders SET status`).
		WithArgs("oid", model.OrderStatusInvalid).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.FinalizeInvalidOrder("oid")
	require.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestListWithdrawalsByUser(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	ts := time.Now()
	rows := sqlmock.NewRows([]string{"id", "user_id", "order_number", "sum", "processed_at"}).
		AddRow("w1", "u1", "1", 10.0, ts)

	mock.ExpectQuery(`SELECT id, user_id, order_number, sum, processed_at FROM withdrawals WHERE user_id`).
		WithArgs("u1").
		WillReturnRows(rows)

	list, err := repo.ListWithdrawalsByUser("u1")
	require.NoError(t, err)
	assert.Len(t, list, 1)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUserByID(t *testing.T) {
	repo, mock, cleanup := newMockRepo(t)
	defer cleanup()

	ts := time.Now()
	rows := sqlmock.NewRows([]string{"id", "login", "password", "current_balance", "total_withdrawn", "created_at"}).
		AddRow("u1", "a", "h", 1.0, 2.0, ts)

	mock.ExpectQuery(`SELECT id, login, password, current_balance, total_withdrawn, created_at FROM users WHERE id`).
		WithArgs("u1").
		WillReturnRows(rows)

	u, err := repo.GetUserByID("u1")
	require.NoError(t, err)
	assert.Equal(t, "a", u.Login)
	assert.NoError(t, mock.ExpectationsWereMet())
}
