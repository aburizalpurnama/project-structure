package inmemory

import (
	"context"

	"github.com/aburizalpurnama/project-structure/internal/infrastructure/eventbus"
)

// RegisterSubscribers registers all event handlers for the Ordering module
// onto the in-memory event bus.
//
// Topics consumed by the Ordering module:
//   - "payment.completed" — emitted by the Payment module when a payment succeeds
//   - "order.created"     — emitted by this module itself via the outbox pattern
func RegisterSubscribers(ctx context.Context, eventBus *eventbus.InMemory, h *handler) {
	eventBus.Subscribe(ctx, "payment.completed", h.HandlePaymentCompleted)
	eventBus.Subscribe(ctx, "order.created", h.HandleOrderCreated)
}
