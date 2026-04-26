# AGENTS.md

This file provides guidance to agents when working with code in this repository.

## Debugging Rules

- **Migration commands require `MIGRATION_DIR`**: Set to the specific module's migration directory (e.g., `internal/modules/catalog/internal/adapter/postgres/migrations`) when using `make migration-create`.
- **Migrator uses `goose.SetBaseFS(nil)`**: The migrator calls [`goose.SetBaseFS(nil)`](cmd/migrator/main.go:59) before each module to switch the embedded FS — if migrations fail, check that the correct module's `MigrationsFS` is set before calling `goose.SetBaseFS(module.FS)`.
- **Unrecoverable events are Acked**: If JSON unmarshal fails in an event handler, return `nil` (Ack) — retrying would produce the same error. See [`inmemory/handler.go:47`](internal/modules/catalog/internal/adapter/inmemory/handler.go:47).
- **Idempotency check**: Check [`processed_events`](internal/modules/ordering/internal/adapter/postgres/migrations/20260316012645_init.sql:36) table in each module's schema before processing events. The check and insert must happen in the same transaction.
- **Outbox relay debugging**: Configured in [`ordering/module.go:50`](internal/modules/ordering/module.go:50) with `batchSize=50, interval=2s`. If events aren't being published, check the outbox table for pending rows and verify the relay goroutine is running.
- **Payment module is not wired**: The [`payment`](internal/modules/payment/) module is scaffold-only — its adapter files are empty stubs and it's commented out in [`server.go:89`](internal/server/server.go:89). Don't expect payment endpoints to work.
- **No tests exist yet**: `make test` will find zero test files across the entire project.
