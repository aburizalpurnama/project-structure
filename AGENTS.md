# AGENTS.md

This file provides guidance to agents when working with code in this repository.

## Non-Obvious Architecture & Patterns

- **Transaction propagation via context**: [`TxManager`](internal/modules/catalog/internal/adapter/postgres/tx_manager.go:23) injects `*sql.Tx` into context via `context.WithValue(ctx, txKey, tx)`. Repositories extract it in [`getDB()`](internal/modules/catalog/internal/adapter/postgres/repository.go:33) — always use `getDB(ctx)` not `r.db` directly.
- **HTTP handler = public API**: The HTTP handler struct doubles as the module's public contract (e.g., [`catalog.CatalogAPI`](internal/modules/catalog/contract.go:11)). [`InitModule()`](internal/modules/catalog/module.go:15) returns the handler as the public API for cross-module calls.
- **Error aliasing**: Module-level errors in [`ordering/errors.go`](internal/modules/ordering/errors.go:8) alias internal entity errors: `var ErrX = entity.ErrX`. Always import from the module root, not internal.
- **Schema-per-module isolation**: Each module has its own PostgreSQL schema (`catalog`, `ordering`, `payment`) with separate migration tracking tables.
- **Soft references between modules**: Cross-module foreign keys are NOT enforced at DB level (e.g., `ordering.order_items.product_id` has no FK to `catalog.products`).
- **Idempotency via `processed_events`**: Each module has its own `processed_events` table. Always check before processing an event, and insert in the same transaction.
- **Unrecoverable events are Acked, not Nacked**: In event handlers, if JSON unmarshal fails, return `nil` (Ack) — retrying would produce the same error. See [`inmemory/handler.go:47`](internal/modules/catalog/internal/adapter/inmemory/handler.go:47).
- **Compile-time interface check**: Repositories use `var _ port.Repository = (*repository)(nil)` to verify interface compliance.

## Build & Test

```sh
make test          # runs `go list ./internal/... | xargs go test -v -cover`
make test-cover    # test with coverage + HTML report
make lint          # golangci-lint run
make run           # go run ./cmd/api/.
make migration-up  # go run ./cmd/migrator/. up
```

- **No tests exist yet** — `make test` will find zero test files.
- **Migration commands** require `MIGRATION_DIR` env var for `migration-create`.
- **Outbox relay** is configured per-module in [`ordering/module.go:50`](internal/modules/ordering/module.go:50) with `batchSize=50, interval=2s`.

## Code Style

- **DBTX abstraction**: [`DBTX`](internal/modules/catalog/internal/adapter/postgres/dbtx.go:10) unifies `*sql.DB` and `*sql.Tx` — repositories never use `*sql.DB` directly.
- **Config masking**: Fields tagged `mask:"true"` in [`config.go`](internal/config/config.go:27) are redacted via `fmt.Stringer` using reflection.
- **Migrations via `go:embed`**: Each module exposes `MigrationsFS embed.FS` and `MigrationsDir` constant. The migrator calls `goose.SetBaseFS(nil)` before each module to switch the embedded FS.
- **Decimal for money**: All monetary values use [`shopspring/decimal`](https://github.com/shopspring/decimal), never `float64`.
- **ULID for IDs**: All entity IDs use [`oklog/ulid/v2`](https://github.com/oklog/ulid) — sortable unique identifiers.
- **Validator per handler**: Each HTTP handler creates its own `validator.New()` instance — not shared globally.
