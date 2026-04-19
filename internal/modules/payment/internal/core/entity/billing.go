package entity

import (
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/shopspring/decimal"
)

// Billing represents a payment billing for an order
type Billing struct {
	ID         string
	CreatedAt  time.Time
	OrderID    string
	Amount     decimal.Decimal
	PaidAmount decimal.Decimal
	Status     BillingStatus
}

// NewBilling creates a new billing for an order
// Validates: orderID not empty, amount > 0
// Sets default: Status = BillingStatusUnpaid, PaidAmount = 0
// Generates: ID (ULID), CreatedAt (time.Now())
func NewBilling(orderID string, amount decimal.Decimal) (*Billing, error) {
	// Validate inputs
	if orderID == "" {
		return nil, ErrInvalidOrderID
	}

	if amount.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidAmount
	}

	// Generate new ULID
	id := ulid.Make().String()

	return &Billing{
		ID:         id,
		CreatedAt:  time.Now(),
		OrderID:    orderID,
		Amount:     amount,
		PaidAmount: decimal.Zero,
		Status:     BillingStatusUnpaid,
	}, nil
}
 
// AddPayment adds a payment to the billing
// Updates PaidAmount and recalculates Status
// Returns error if payment amount is invalid or exceeds remaining balance
func (b *Billing) AddPayment(amount decimal.Decimal) error {
	// Validate payment amount
	if amount.LessThanOrEqual(decimal.Zero) {
		return ErrNegativePayment
	}

	// Check if payment exceeds remaining balance
	remaining := b.GetRemainingAmount()
	if amount.GreaterThan(remaining) {
		return ErrPaymentExceeds
	}

	// Add payment
	b.PaidAmount = b.PaidAmount.Add(amount)

	// Update status based on new paid amount
	b.updateStatus()

	return nil
}

// IsFullyPaid returns true if the billing has been fully paid
func (b *Billing) IsFullyPaid() bool {
	return b.PaidAmount.GreaterThanOrEqual(b.Amount)
}

// GetRemainingAmount returns the amount still to be paid
func (b *Billing) GetRemainingAmount() decimal.Decimal {
	if b.PaidAmount.GreaterThanOrEqual(b.Amount) {
		return decimal.Zero
	}
	return b.Amount.Sub(b.PaidAmount)
}

// GetStatus returns the current billing status
func (b *Billing) GetStatus() BillingStatus {
	return b.Status
}

// updateStatus updates the billing status based on paid amount
// This is a private method called internally
func (b *Billing) updateStatus() {
	if b.PaidAmount.GreaterThanOrEqual(b.Amount) {
		b.Status = BillingStatusPaid
	} else if b.PaidAmount.GreaterThan(decimal.Zero) {
		b.Status = BillingStatusPartiallyPaid
	} else {
		b.Status = BillingStatusUnpaid
	}
}

// MarkAsPaid manually marks the billing as fully paid
// Used for administrative purposes or external payment systems
func (b *Billing) MarkAsPaid() {
	b.PaidAmount = b.Amount
	b.Status = BillingStatusPaid
}

// GetPaymentPercentage returns the percentage of the billing that has been paid
func (b *Billing) GetPaymentPercentage() decimal.Decimal {
	if b.Amount.IsZero() {
		return decimal.Zero
	}
	return b.PaidAmount.Div(b.Amount).Mul(decimal.NewFromInt(100))
}
