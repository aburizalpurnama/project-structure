package entity

import (
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

// ============================================================================
// SENTINEL ERRORS
// ============================================================================

var (
	ErrInsufficientPayment = errors.New("jumlah pembayaran kurang dari total tagihan")
	ErrItemNotFound        = errors.New("item tidak ditemukan dalam pesanan")
)

// ============================================================================
// TYPES & STRUCTS
// ============================================================================

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusShipped   OrderStatus = "shipped"
	OrderStatusCompleted OrderStatus = "completed"
	OrderStatusCancelled OrderStatus = "cancelled"
)

// Order adalah Aggregate Root (entitas utama)
type Order struct {
	ID          string
	Items       []OrderItem // Order memiliki banyak items
	TotalAmount decimal.Decimal
	Status      OrderStatus
	CreatedAt   time.Time
}

// ============================================================================
// CONSTRUCTORS (Opsional tapi direkomendasikan untuk Aggregate Root)
// ============================================================================

func NewOrder() *Order {
	return &Order{
		Items:  make([]OrderItem, 0),
		Status: OrderStatusPending,
	}
}

func (o *Order) AddItem(productID string, qty int, price decimal.Decimal) {
	item := OrderItem{
		ProductID: productID,
		Quantity:  qty,
		Price:     price,
	}
	o.Items = append(o.Items, item)
	o.calculateTotal()
}

func (o *Order) Pay(amount decimal.Decimal) error {
	if amount.LessThan(o.TotalAmount) {
		return ErrInsufficientPayment
	}

	o.Status = OrderStatusPaid
	return nil
}

// calculateTotal adalah private method (internal behavior)
func (o *Order) calculateTotal() {
	var total decimal.Decimal
	for _, item := range o.Items {
		total = total.Add(decimal.NewFromInt(int64(item.Quantity)).Mul(item.Price))
	}

	o.TotalAmount = total
}
