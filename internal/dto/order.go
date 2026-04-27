package dto

import "time"

type OrderResponse struct {
	Number     string   `json:"number"`
	Status     string   `json:"status"`
	Accrual    *float64 `json:"accrual,omitempty"`
	UploadedAt string   `json:"uploaded_at"`
}

func OrderFromUploadedAt(number, status string, accrual *float64, uploadedAt time.Time) OrderResponse {
	return OrderResponse{
		Number:     number,
		Status:     status,
		Accrual:    accrual,
		UploadedAt: uploadedAt.Format(time.RFC3339),
	}
}
