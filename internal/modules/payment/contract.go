package payment

import (
	"context"
	"time"
)

type API interface {
	DeductBalance(ctx context.Context, req DeductBalanceRequest) (*TransactionResponse, error)
	GetPaymentStatus(ctx context.Context, orderID string) (*PaymentStatusResponse, error)
}

type DeductBalanceRequest struct {
	IdempotencyKey string `json:"idempotency_key"`
	UserID         string `json:"user_id"`
	OrderID        string `json:"order_id"`
	Amount         string `json:"amount"`
}

type TransactionResponse struct {
	TransactionID string    `json:"transaction_id"`
	Status        string    `json:"status"`
	ProcessedAt   time.Time `json:"processed_at"`
}

type PaymentStatusResponse struct {
	OrderID    string `json:"order_id"`
	IsPaid     bool   `json:"is_paid"`
	AmountPaid string `json:"amount_paid"`
}
