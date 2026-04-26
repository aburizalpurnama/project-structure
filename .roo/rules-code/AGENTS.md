# AGENTS.md

This file provides guidance to agents when working with code in this repository.

## Code-Specific Rules

- **Transaction propagation**: Always use `getDB(ctx)` from repository files instead of direct `r.db` access — the context may contain an active `*sql.Tx` injected by [`TxManager`](internal/modules/catalog/internal/adapter/postgres/tx_manager.go:23).
- **Error aliasing**: Import errors from module root (e.g., [`ordering/errors.go`](internal/modules/ordering/errors.go:8)), not internal packages. Module root aliases internal entity errors: `var ErrX = entity.ErrX`.
- **Monetary values**: Use [`shopspring/decimal`](https://github.com/shopspring/decimal) for all money-related fields; never `float64`.
- **ID generation**: Use [`oklog/ulid/v2`](https://github.com/oklog/ulid) for all entity IDs — sortable unique identifiers.
- **DBTX abstraction**: Repositories must use [`DBTX`](internal/modules/catalog/internal/adapter/postgres/dbtx.go:10) interface for database operations, which unifies `*sql.DB` and `*sql.Tx`.
- **Validator per handler**: Each HTTP handler creates its own `validator.New()` instance; do not share globally.
- **Config masking**: Fields tagged `mask:"true"` in [`config.go`](internal/config/config.go:27) are redacted via `fmt.Stringer` using reflection — never log config directly.
- **Event idempotency**: Always check [`CheckIfEventAlreadyProcessed`](internal/modules/catalog/internal/adapter/postgres/repository.go:165) before processing an event, and insert the processed event in the same transaction.
- **Unrecoverable events**: If JSON unmarshal fails in an event handler, return `nil` (Ack) — retrying would produce the same error.
