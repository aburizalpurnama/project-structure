package ordering

import (
	"context"
	"database/sql"
	"time"

	"github.com/aburizalpurnama/project-structure/internal/infrastructure/eventbus"
	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/adapter/http"
	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/adapter/postgres"
	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/core/port"
	"github.com/aburizalpurnama/project-structure/internal/modules/ordering/internal/core/service"
	"github.com/go-chi/chi/v5"
)

// InitModule dipanggil oleh server.go
// Ia menerima dependensi global (DB) dan router, lalu merakit dirinya sendiri di dalam
func InitModule(ctx context.Context, db *sql.DB, mux *chi.Mux, publisher port.EventPublisher, outbox *eventbus.Outbox) API {
	// Setup Adapter
	txManager := postgres.NewTxManager(db)
	repo := postgres.NewRepository(db)

	// Setup Core/Service
	svc := service.New(txManager, repo)

	// Setup HTTP Handler
	httpHandler := http.NewHandler(svc)
	http.RegisterRoutes(mux, httpHandler)

	outbox.RunRelay(ctx, "order.outbox_events", 50, 2*time.Second)

	// Return Public Contract (agar bisa dipakai modul lain jika perlu)
	return svc
}
