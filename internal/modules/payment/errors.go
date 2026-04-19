package payment

import "errors"

// ============================================================================
// DOMAIN ERRORS
// ============================================================================

var (
	ErrInvalidPaymentMethod = errors.New("metode pembayaran tidak valid")
	ErrPaymentFailed        = errors.New("pembayaran gagal diproses")
)
