package repository_test

import (
	"testing"
	"time"

	"gophermart/internal/model"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
