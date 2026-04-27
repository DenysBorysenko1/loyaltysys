package repository

import (
	"database/sql"
	"errors"

	"gophermart/internal/model"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
)

type PostgresRepository struct {
	db *sqlx.DB
}

func NewPostgresRepository(db *sqlx.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) CreateUser(login, passwordHash string) (string, error) {
	var id string
	err := r.db.QueryRow(
		`INSERT INTO users (login, password) VALUES ($1, $2) RETURNING id`,
		login, passwordHash,
	).Scan(&id)
	return id, err
}

func (r *PostgresRepository) GetUserByLogin(login string) (model.User, error) {
	var u model.User
	err := r.db.Get(&u, `SELECT id, login, password, current_balance, total_withdrawn, created_at FROM users WHERE login = $1`, login)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, ErrNotFound
		}
		return model.User{}, err
	}
	return u, nil
}

func (r *PostgresRepository) GetUserByID(id string) (model.User, error) {
	var u model.User
	err := r.db.Get(&u, `SELECT id, login, password, current_balance, total_withdrawn, created_at FROM users WHERE id = $1`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, ErrNotFound
		}
		return model.User{}, err
	}
	return u, nil
}

func (r *PostgresRepository) GetOrderByNumber(number string) (model.Order, error) {
	var o model.Order
	err := r.db.Get(&o, `SELECT id, user_id, order_number, status, accrual, uploaded_at FROM orders WHERE order_number = $1`, number)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Order{}, ErrNotFound
		}
		return model.Order{}, err
	}
	return o, nil
}

func (r *PostgresRepository) InsertOrder(userID, orderNumber string) error {
	_, err := r.db.Exec(
		`INSERT INTO orders (user_id, order_number, status) VALUES ($1, $2, $3)`,
		userID, orderNumber, model.OrderStatusNew,
	)
	return err
}

func (r *PostgresRepository) ListOrdersByUser(userID string) ([]model.Order, error) {
	var orders []model.Order
	err := r.db.Select(&orders,
		`SELECT id, user_id, order_number, status, accrual, uploaded_at FROM orders WHERE user_id = $1 ORDER BY uploaded_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *PostgresRepository) ListOrdersPendingAccrual(limit int) ([]model.Order, error) {
	var orders []model.Order
	err := r.db.Select(&orders,
		`SELECT id, user_id, order_number, status, accrual, uploaded_at FROM orders
		 WHERE status IN ($1, $2) ORDER BY uploaded_at ASC LIMIT $3`,
		model.OrderStatusNew, model.OrderStatusProcessing, limit,
	)
	if err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *PostgresRepository) SetOrderStatus(orderID, status string, accrual *float64) error {
	_, err := r.db.Exec(`UPDATE orders SET status = $2, accrual = $3 WHERE id = $1`, orderID, status, accrual)
	return err
}

func (r *PostgresRepository) FinalizeProcessedOrder(userID, orderID string, accrual float64) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.Exec(`UPDATE orders SET status = $2, accrual = $3 WHERE id = $1`, orderID, model.OrderStatusProcessed, accrual)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`UPDATE users SET current_balance = current_balance + $2 WHERE id = $1`, userID, accrual)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PostgresRepository) FinalizeInvalidOrder(orderID string) error {
	_, err := r.db.Exec(`UPDATE orders SET status = $2, accrual = NULL WHERE id = $1`, orderID, model.OrderStatusInvalid)
	return err
}

func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation
}

func (r *PostgresRepository) Withdraw(userID, orderNumber string, sum float64) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var balance float64
	err = tx.Get(&balance, `SELECT current_balance FROM users WHERE id = $1 FOR UPDATE`, userID)
	if err != nil {
		return err
	}
	if balance < sum {
		return ErrInsufficientFunds
	}

	_, err = tx.Exec(`UPDATE users SET current_balance = current_balance - $2, total_withdrawn = total_withdrawn + $2 WHERE id = $1`, userID, sum)
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		`INSERT INTO withdrawals (user_id, order_number, sum) VALUES ($1, $2, $3)`,
		userID, orderNumber, sum,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PostgresRepository) ListWithdrawalsByUser(userID string) ([]model.Withdrawal, error) {
	var rows []model.Withdrawal
	err := r.db.Select(&rows,
		`SELECT id, user_id, order_number, sum, processed_at FROM withdrawals WHERE user_id = $1 ORDER BY processed_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	return rows, nil
}
