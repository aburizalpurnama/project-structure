package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// OrderItem adalah Child Entity dari Order yang siklus hidupnya bergantung pada Order
type OrderItem struct {
	Id        string
	CreatedAt time.Time
	OrderID   string // Foreign key ke Order
	ProductID string
	Quantity  int
	Price     decimal.Decimal
}

// Tidak ada constructor untuk OrderItem karena biasanya dibuat melalui method di Order (Aggregate Root)

// --- Methods untuk OrderItem ---

func (od *OrderItem) ChangeQuantity(newQty int) {
	od.Quantity = newQty
}
