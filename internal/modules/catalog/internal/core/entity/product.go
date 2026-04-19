package entity

import (
	"errors"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/shopspring/decimal"
)

// Sentinel Errors
var (
	ErrInvalidQuantity   = errors.New("quantity must be greater than zero")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrEmptyProductName  = errors.New("product name cannot be empty")
	ErrInvalidPrice      = errors.New("product price must be greater than zero")
)

// ============================================================================
// TYPES & STRUCTS
// ============================================================================

// Product adalah Aggregate Root (entitas utama)
type Product struct {
	ID        string
	CreatedAt time.Time
	Name      string
	Price     decimal.Decimal
	Qty       int
}

// ============================================================================
// CONSTRUCTOR (FACTORY METHOD)
// ============================================================================

// NewProduct digunakan HANYA saat membuat produk BARU dari request User.
// Mengembalikan error jika parameter melanggar aturan bisnis (Invariant).
func NewProduct(name string, price decimal.Decimal, initialQty int) (*Product, error) {
	// 1. Validasi Invariant (Fail-Fast)
	if strings.TrimSpace(name) == "" {
		return nil, ErrEmptyProductName
	}
	if price.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidPrice
	}
	if initialQty < 0 { // Qty awal boleh 0, tapi tidak boleh minus
		return nil, ErrInvalidQuantity
	}

	// 2. Jika lolos semua aturan bisnis, barulah entitas dilahirkan.
	// Kita generate ID dan Waktu pembuatan di dalam Domain, karena itu bagian dari identitasnya.
	return &Product{
		ID:        ulid.Make().String(), // Generate ID baru
		CreatedAt: time.Now(),
		Name:      name,
		Price:     price,
		Qty:       initialQty,
	}, nil
}

func (p *Product) Restock(qty int) error {
	if qty <= 0 {
		return ErrInvalidQuantity
	}

	p.Qty += qty
	return nil
}

func (p *Product) Dispatch(qty int) error {
	if qty <= 0 {
		return ErrInvalidQuantity
	}

	if p.Qty < qty {
		return ErrInsufficientStock
	}

	p.Qty -= qty
	return nil
}
