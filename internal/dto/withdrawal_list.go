package dto

import "time"

type WithdrawalResponse struct {
	Order       string  `json:"order"`
	Sum         float64 `json:"sum"`
	ProcessedAt string  `json:"processed_at"`
}

func WithdrawalFromTime(order string, sum float64, processedAt time.Time) WithdrawalResponse {
	return WithdrawalResponse{
		Order:       order,
		Sum:         sum,
		ProcessedAt: processedAt.Format(time.RFC3339),
	}
}
