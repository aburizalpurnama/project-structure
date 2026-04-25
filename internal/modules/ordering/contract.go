package ordering

import (
	"context"

	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/core/entity"
	"github.com/shopspring/decimal"
)

// ============================================================================
// PUBLIC CONTRACT
// ============================================================================
// API is the public contract exposed by the Ordering module to other modules
// and to the server's dependency injection layer.
//
// This interface is implemented by the HTTP adapter (driving adapter) via
// duck typing — the adapter's method signatures match this interface without
// explicitly importing this package.
// ============================================================================

// API defines the public-facing operations of the Ordering module.
type API interface {
	CreateOrder(ctx context.Context) (*entity.Order, error)
	AddItem(ctx context.Context, orderID, productID string, qty int, price decimal.Decimal) error
	PayOrder(ctx context.Context, orderID string, amount decimal.Decimal) error
}
