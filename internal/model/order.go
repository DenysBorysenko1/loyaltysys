package model

import "time"

const (
	OrderStatusNew        = "NEW"
	OrderStatusProcessing = "PROCESSING"
	OrderStatusInvalid    = "INVALID"
	OrderStatusProcessed  = "PROCESSED"
)

type Order struct {
	ID          string    `db:"id"`
	UserID      string    `db:"user_id"`
	OrderNumber string    `db:"order_number"`
	Status      string    `db:"status"`
	Accrual     *float64  `db:"accrual"`
	UploadedAt  time.Time `db:"uploaded_at"`
}
