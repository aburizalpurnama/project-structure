package ordering

import (
	"context"
	"database/sql"
	"time"

	"github.com/aburizalpurnama/project-structure/internal/infrastructure/eventbus"
	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/adapter/http"
	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/adapter/inmemory"
	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/adapter/postgres"
	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/core/service"
	"github.com/go-chi/chi/v5"
)

// InitModule is called by server.go to wire up the Ordering module.
// It receives global dependencies (DB, router, event bus, outbox) and
// assembles all internal layers:
//
//	Infrastructure → Adapter (Postgres) → Core/Service → Adapter (HTTP, InMemory)
func InitModule(ctx context.Context, db *sql.DB, mux *chi.Mux, eventBus *eventbus.InMemory, outbox *eventbus.Outbox) API {
	// =========================================================================
	// LAYER 1: Driven Adapters (Secondary Ports)
	// =========================================================================
	txManager := postgres.NewTxManager(db)
	repo := postgres.NewRepository(db)

	// =========================================================================
	// LAYER 2: Core / Application Service
	// =========================================================================
	svc := service.New(txManager, repo)

	// =========================================================================
	// LAYER 3: Driving Adapters (Primary Ports)
	// =========================================================================

	// HTTP adapter — handles incoming HTTP requests (REST API)
	httpHandler := http.NewHandler(svc)
	http.RegisterRoutes(mux, httpHandler)

	// InMemory event adapter — handles incoming events from other modules
	eventHandler := inmemory.NewHandler(svc)
	inmemory.RegisterSubscribers(ctx, eventBus, eventHandler)
	
	// =========================================================================
	// INFRASTRUCTURE: Outbox Relay
	// =========================================================================
	// Periodically polls the outbox table and publishes pending events
	// to the in-memory event bus.
	outbox.RunRelay(ctx, "ordering.outbox_events", 50, 2*time.Second)

	// =========================================================================
	// Return the public API (implemented by the HTTP handler)
	// =========================================================================
	return httpHandler
}
