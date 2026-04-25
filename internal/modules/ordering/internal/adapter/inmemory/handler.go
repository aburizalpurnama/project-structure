package inmemory

import (
	"context"
	"encoding/json"
	"log"

	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/core/port"
)

// ============================================================================
// DRIVEN ADAPTER — InMemory Event Handler
// ============================================================================
// handler is the event-driven driven adapter (secondary adapter) that consumes
// messages from the in-memory event bus. It implements the message handler
// contract expected by the event bus infrastructure.
//
// In hexagonal architecture terms, this adapter sits on the "driven side":
// it is CALLED BY the infrastructure (event bus) and in turn calls the
// service port to execute business logic.
// ============================================================================

// handler processes incoming events from the in-memory event bus.
type handler struct {
	svc port.Service
}

// NewHandler creates a new in-memory event handler with the injected service.
func NewHandler(svc port.Service) *handler {
	return &handler{
		svc: svc,
	}
}

// HandlePaymentCompleted processes the "payment.completed" event.
// When a payment is successfully completed by the Payment module,
// this handler updates the order status accordingly.
func (h *handler) HandlePaymentCompleted(ctx context.Context, id string, rawPayload []byte) error {
	// Parse the event payload
	var payload struct {
		OrderID string `json:"order_id"`
		Amount  string `json:"amount"`
	}

	if err := json.Unmarshal(rawPayload, &payload); err != nil {
		log.Printf("[Ordering InMemory] Failed to unmarshal payment.completed payload from event %s: %v", id, err)
		// Unrecoverable error — return nil to Ack and discard the message
		return nil
	}

	if payload.OrderID == "" {
		log.Printf("[Ordering InMemory] payment.completed event %s has empty order_id, skipping", id)
		return nil
	}

	// TODO: Parse amount and call the appropriate service method
	// For now, we log the event as received.
	// In a full implementation, this would trigger order status transition
	// or initiate the next step in the order workflow (e.g., shipping).
	log.Printf("[Ordering InMemory] Received payment.completed event %s for order %s", id, payload.OrderID)

	return nil
}

// HandleOrderCreated processes the "order.created" event published by this
// module itself via the outbox pattern. This can be used for internal
// workflows or to trigger cross-module side effects.
func (h *handler) HandleOrderCreated(ctx context.Context, id string, rawPayload []byte) error {
	var payload struct {
		OrderID string `json:"order_id"`
	}

	if err := json.Unmarshal(rawPayload, &payload); err != nil {
		log.Printf("[Ordering InMemory] Failed to unmarshal order.created payload from event %s: %v", id, err)
		return nil
	}

	log.Printf("[Ordering InMemory] Order created event %s received for order %s", id, payload.OrderID)

	return nil
}
