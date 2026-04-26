# AGENTS.md

This file provides guidance to agents when working with code in this repository.

## Ask Mode Documentation Rules

- **Public API contracts**: Defined in [`contract.go`](internal/modules/catalog/contract.go) files within each module's root. The HTTP handler implements this interface via duck typing — see [`catalog.CatalogAPI`](internal/modules/catalog/contract.go:11).
- **Module wiring**: Module initialization happens in [`InitModule()`](internal/modules/catalog/module.go:15) functions. The server assembles all modules in [`server.go:78`](internal/server/server.go:78).
- **Database schemas**: Each module has its own PostgreSQL schema (`catalog`, `ordering`, `payment`) with separate migration tracking tables. Migration SQL files are under `internal/modules/*/internal/adapter/postgres/migrations/`.
- **Event topics**: Cross-module events use topic strings like `"order.created"` and `"payment.completed"`. Subscribers are registered in [`subscribers.go`](internal/modules/catalog/internal/adapter/inmemory/subscribers.go:10) files.
- **Payment module is scaffold-only**: The [`payment/`](internal/modules/payment/) module has entity definitions and migrations but all adapter/service files are empty stubs. It's commented out in [`server.go:89`](internal/server/server.go:89).
- **No external documentation exists**: Refer to code comments, contract files, and migration SQL for API specifications.
- **Migration commands**: Require `MIGRATION_DIR` set to the specific module's migration directory.
