package inmemory

import (
	"context"

	"github.com/aburizalpurnama/project-structure/internal/infrastructure/eventbus"
)

func RegisterSubscribers(ctx context.Context, eventBus *eventbus.InMemory, handler *handler) {
	eventBus.Subscribe(ctx, "order.created", handler.HandleOrderCreated)
}
