# AGENTS.md

This file provides guidance to agents when working with code in this repository.

## Architecture Rules

- **Transaction propagation via context**: [`TxManager`](internal/modules/catalog/internal/adapter/postgres/tx_manager.go:23) injects `*sql.Tx` into context. Repositories extract it in [`getDB()`](internal/modules/catalog/internal/adapter/postgres/repository.go:33) — always use `getDB(ctx)` not `r.db` directly.
- **HTTP handler = public API**: The HTTP handler struct doubles as the module's public contract (e.g., [`catalog.CatalogAPI`](internal/modules/catalog/contract.go:11)). [`InitModule()`](internal/modules/catalog/module.go:15) returns the handler as the public API for cross-module calls.
- **Schema-per-module isolation**: Each module has its own PostgreSQL schema (`catalog`, `ordering`, `payment`) with separate migration tracking tables.
- **Soft references between modules**: Cross-module foreign keys are NOT enforced at DB level (e.g., `ordering.order_items.product_id` has no FK to `catalog.products`).
- **Idempotency via `processed_events`**: Each module has its own `processed_events` table. Always check before processing an event, and insert in the same transaction.
- **Unrecoverable events are Acked, not Nacked**: In event handlers, if JSON unmarshal fails, return `nil` (Ack) — retrying would produce the same error. See [`inmemory/handler.go:47`](internal/modules/catalog/internal/adapter/inmemory/handler.go:47).
- **Migrations via `go:embed`**: Each module exposes `MigrationsFS embed.FS` and `MigrationsDir` constant. The migrator calls `goose.SetBaseFS(nil)` before each module to switch the embedded FS — see [`cmd/migrator/main.go:59`](cmd/migrator/main.go:59).
- **Outbox relay is per-module**: Configured in [`ordering/module.go:50`](internal/modules/ordering/module.go:50) with `batchSize=50, interval=2s`. The relay polls the module's outbox table and publishes to the in-memory event bus.
- **Payment module is scaffold-only**: [`payment/`](internal/modules/payment/) has entity definitions and migrations but all adapter/service files are empty stubs. Not wired in [`server.go`](internal/server/server.go:89).
