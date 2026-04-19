package catalog

import "errors"

// ============================================================================
// DOMAIN ERRORS
// ============================================================================

var (
	ErrInsufficientPayment = errors.New("jumlah pembayaran kurang dari total tagihan")
	ErrItemNotFound        = errors.New("item tidak ditemukan dalam pesanan")
)
