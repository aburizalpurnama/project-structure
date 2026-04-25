package catalog

import (
	"context"
	"database/sql"

	"github.com/aburizalpurnama/project-structure/internal/infrastructure/eventbus"
	"github.com/aburizalpurnama/project-structure/internal/modules/catalog/internal/adapter/http"
	"github.com/aburizalpurnama/project-structure/internal/modules/catalog/internal/adapter/inmemory"
	"github.com/aburizalpurnama/project-structure/internal/modules/catalog/internal/adapter/postgres"
	"github.com/aburizalpurnama/project-structure/internal/modules/catalog/internal/core/service"
	"github.com/go-chi/chi/v5"
)

func InitModule(ctx context.Context, db *sql.DB, mux *chi.Mux, eventBus *eventbus.InMemory) CatalogAPI {
	txManager := postgres.NewTxManager(db)
	repo := postgres.NewRepository(db)
	svc := service.New(txManager, repo)

	httpHandler := http.NewHandler(svc)
	http.RegisterRoutes(mux, httpHandler)

	eventHandler := inmemory.NewHandler(svc)
	inmemory.RegisterSubscribers(ctx, eventBus, eventHandler)

	return httpHandler
}
