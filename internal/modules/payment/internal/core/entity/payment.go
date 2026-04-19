package entity

import "errors"

// ============================================================================
// SENTINEL ERRORS
// ============================================================================

var (
	// ErrInvalidAmount indicates the amount is invalid (zero or negative)
	ErrInvalidAmount = errors.New("amount must be greater than zero")

	// ErrInvalidOrderID indicates the order ID is empty
	ErrInvalidOrderID = errors.New("order ID cannot be empty")

	// ErrInvalidBillingID indicates the billing ID is empty
	ErrInvalidBillingID = errors.New("billing ID cannot be empty")

	// ErrPaymentExceeds indicates the payment amount exceeds remaining balance
	ErrPaymentExceeds = errors.New("payment amount exceeds remaining balance")

	// ErrNegativePayment indicates the payment amount is negative
	ErrNegativePayment = errors.New("payment amount cannot be negative")

	// ErrBillingNotFound indicates the billing was not found
	ErrBillingNotFound = errors.New("billing not found")

	// ErrInvalidBillingStatus indicates the billing status is invalid
	ErrInvalidBillingStatus = errors.New("invalid billing status")
)
