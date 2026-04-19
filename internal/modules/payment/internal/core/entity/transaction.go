package entity

import (
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/shopspring/decimal"
)

// Transaction represents a payment transaction against a billing
type Transaction struct {
	ID        string
	CreatedAt time.Time
	BillingID string
	Amount    decimal.Decimal
}

// NewTransaction creates a new payment transaction
// Validates: billingID not empty, amount > 0
// Generates: ID (ULID), CreatedAt (time.Now())
func NewTransaction(billingID string, amount decimal.Decimal) (*Transaction, error) {
	// Validate inputs
	if billingID == "" {
		return nil, ErrInvalidBillingID
	}
	if amount.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidAmount
	}

	// Generate new ULID
	id := ulid.Make().String()

	return &Transaction{
		ID:        id,
		CreatedAt: time.Now(),
		BillingID: billingID,
		Amount:    amount,
	}, nil
}
