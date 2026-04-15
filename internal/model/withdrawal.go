package model

import "time"

type Withdrawal struct {
	ID          string    `db:"id"`
	UserID      string    `db:"user_id"`
	OrderNumber string    `db:"order_number"`
	Sum         float64   `db:"sum"`
	ProcessedAt time.Time `db:"processed_at"`
}
