# 🚀 Enterprise Go: Modular Monolith with Hexagonal Architecture & DDD

A production-ready, highly scalable E-Commerce application built in Golang. This project demonstrates how to build a **Modular Monolith** that is strictly isolated at the compiler level, combining **Domain-Driven Design (DDD)**, **Hexagonal Architecture (Ports and Adapters)**, and **Event-Driven Patterns**.

It is designed to be the perfect middle-ground: giving you the operational simplicity of a Monolith, with the strict boundaries and future-proof scalability of Microservices.

## 🌟 Key Architectural Features

- **Strict Modular Boundaries (The Double Internal Trick):** Utilizes Go's `internal/` directory feature recursively to strictly forbid cross-module imports. Modules can only communicate via explicit Public Contracts or Asynchronous Events.
- **Hexagonal Architecture:** Business logic (Domain/Core) is completely decoupled from infrastructure (HTTP routers, databases).
- **Database-per-Module Isolation:** Each module owns its schema (e.g., `ordering`, `payment`, `catalog`). No cross-schema `JOIN`s or Foreign Keys are allowed.
- **Transactional Outbox Pattern:** Solves the dual-write problem by atomically saving domain entities and publishing events within the same PostgreSQL transaction.
- **Idempotency Guarantee:** Prevents duplicate event processing (e.g., double-charging a wallet) using Unique Constraint tracking tables.
- **Graceful Shutdown:** Zero-downtime deployment ready for Kubernetes/Docker environments.
- **Fail-Fast Configuration:** Strictly typed and validated environment variables with secret masking to prevent credential leaks in logs.

## 🛠️ Tech Stack

- **Language:** Go 1.22+
- **Router:** `go-chi/chi` (Standard `net/http` compatible)
- **Database:** PostgreSQL (via `jackc/pgx` driver)
- **Migrations:** `pressly/goose`
- **Config Management:** `caarlos0/env` & `joho/godotenv`

## 📂 Project Structure

```
├── cmd/
│   ├── api/main.go                 # API Entrypoint & Graceful Shutdown
│   └── migrator/main.go            # Isolated DB Migration Tool
├── internal/
│   ├── config/                     # Environment loading & masking
│   ├── server/                     # Dependency Injection & Global Middleware
│   ├── shared/                     # Shared abstractions (EventBus interface, generic Outbox)
│   └── modules/                    # 📦 BOUNDED CONTEXTS
│       ├── order/                  # 🟢 PUBLIC API (Visible to other modules)
│       │   ├── contract.go         # Interfaces and DTOs
│       │   ├── errors.go           # Global Sentinel Errors
│       │   ├── module.go           # Module Initializer (Builder)
│       │   └── internal/           # 🔴 PRIVATE API (Compiler-enforced shield)
|       |   
│       │       ├── domain/         # Core: Entities, Aggregates, Rules
│       │       ├── port/           # Core: Driven/Driving Interfaces
│       │       ├── service/        # Core: Application Use Cases
│       │       └── adapter/        # Infrastructure: HTTP handlers, Postgres repo
│       ├── payment/
│       └── catalog/
```

# 🧠 Module Communication Rules
To maintain the integrity of the Modular Monolith, the following rules are strictly enforced:

Synchronous (In-Process Call): When Module A needs data from Module B immediately (e.g., Order needs to validate Payment eligibility), it calls Module B's contract.go interface.

Asynchronous (Event-Driven): When a state changes and other modules need to react (e.g., Order Created -> Deduct Balance), Module A writes to its Outbox table. A background worker picks it up and publishes it to the In-Memory Event Bus. Module B listens and processes it idempotently.

No Shared Database Logic: Cross-module SQL JOINs are strictly prohibited. Soft-references (storing an ID as a string/UUID) are used instead of Foreign Keys across module boundaries.

# 🚀 Getting Started
1. Prerequisites

Go 1.22 or higher

PostgreSQL 13+ instance running

(Optional) Make installed

2. Configuration
Copy the sample environment file and adjust the database credentials:

Bash
cp .env.example .env
3. Database Migration
Migrations are isolated per module using schemas. Run the standalone migrator binary:

Bash
# Run all migrations up
go run cmd/migrator/main.go -cmd=up
4. Run the API Server
Bash
go run cmd/api/main.go
The server will start on port 3000 (or whatever is defined in your .env).

# 🛡️ Best Practices Implemented
No Global State: Configuration and DB connections are injected explicitly.

Fail-Fast Booting: If critical env vars (DB_PASSWORD) are missing, the app panics on startup, not during runtime.

Skinny Controllers: HTTP Handlers only parse requests and return responses. All logic lives in the service layer.

Pure Domain: Entities in internal/domain have no JSON tags or GORM/DB tags. They represent pure business rules.

# 🤝 Contributing
Contributions are welcome! Please ensure that you respect the architectural boundaries (Double Internal rule) when adding new features or modules.