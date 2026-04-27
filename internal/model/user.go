package model

import "time"

type User struct {
	ID             string    `db:"id"`
	Login          string    `db:"login"`
	Password       string    `db:"password"`
	CurrentBalance float64   `db:"current_balance"`
	TotalWithdrawn float64   `db:"total_withdrawn"`
	CreatedAt      time.Time `db:"created_at"`
}
