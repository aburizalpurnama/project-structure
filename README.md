# 🏗️ Modular Monolith — Project Structure

[![CI](https://github.com/aburizalpurnama/project-structure/actions/workflows/ci.yml/badge.svg)](https://github.com/aburizalpurnama/project-structure/actions/workflows/ci.yml)
[![CD](https://github.com/aburizalpurnama/project-structure/actions/workflows/cd.yml/badge.svg)](https://github.com/aburizalpurnama/project-structure/actions/workflows/cd.yml)
[![Go Version](https://img.shields.io/badge/Go-1.25-blue)](https://go.dev/dl/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

---

## 📋 Daftar Isi

- [Tentang Proyek](#tentang-proyek)
- [Arsitektur](#arsitektur)
  - [Modular Monolith](#modular-monolith)
  - [Hexagonal Architecture (Ports & Adapters)](#hexagonal-architecture-ports--adapters)
  - [Domain-Driven Design (DDD)](#domain-driven-design-ddd)
- [Struktur Direktori](#struktur-direktori)
- [Modul Bisnis](#modul-bisnis)
  - [Modul Catalog](#modul-catalog)
  - [Modul Ordering](#modul-ordering)
  - [Modul Payment](#modul-payment)
- [Event-Driven Architecture](#event-driven-architecture)
  - [In-Memory Event Bus](#in-memory-event-bus)
  - [Outbox Pattern](#outbox-pattern)
  - [Idempotency](#idempotency)
- [Teknologi & Library](#teknologi--library)
- [Persyaratan Sistem](#persyaratan-sistem)
- [Panduan Memulai](#panduan-memulai)
  - [1. Clone Repository](#1-clone-repository)
  - [2. Konfigurasi Environment](#2-konfigurasi-environment)
  - [3. Menjalankan dengan Docker Compose](#3-menjalankan-dengan-docker-compose)
  - [4. Menjalankan Secara Lokal](#4-menjalankan-secara-lokal)
  - [5. Menjalankan Migrasi Database](#5-menjalankan-migrasi-database)
- [API Reference](#api-reference)
  - [Catalog API](#catalog-api)
  - [Ordering API](#ordering-api)
- [Pengembangan](#pengembangan)
  - [Makefile Commands](#makefile-commands)
  - [Testing](#testing)
  - [Linting](#linting)
  - [Hot Reload](#hot-reload)
- [CI/CD Pipeline](#cicd-pipeline)
  - [Continuous Integration (CI)](#continuous-integration-ci)
  - [Continuous Deployment (CD)](#continuous-deployment-cd)
  - [Security Scan](#security-scan)
- [Docker & Container](#docker--container)
  - [Multi-Stage Build](#multi-stage-build)
  - [Docker Compose Services](#docker-compose-services)
- [Graceful Shutdown](#graceful-shutdown)
- [Konfigurasi Aplikasi](#konfigurasi-aplikasi)
- [Panduan Kontribusi](#panduan-kontribusi)
- [Lisensi](#lisensi)

---

## Tentang Proyek

**Project Structure** adalah implementasi **Modular Monolith** dalam bahasa Go yang dirancang untuk membangun aplikasi e-commerce yang terstruktur, teruji, dan mudah dipelihara. Proyek ini menggabungkan kekuatan **Domain-Driven Design (DDD)**, **Hexagonal Architecture (Ports & Adapters)**, dan **Event-Driven Architecture** untuk menciptakan fondasi yang kokoh bagi aplikasi enterprise.

### Mengapa Modular Monolith?

| Pendekatan | Kelebihan | Kekurangan |
|-----------|-----------|------------|
| **Modular Monolith** | Deployment sederhana, transaksi ACID lintas modul, latency rendah, tidak ada kompleksitas jaringan | Skalabilitas terbatas pada modul tertentu |
| **Microservices** | Skalabilitas independen, isolasi kegagalan, teknologi heterogen | Kompleksitas tinggi, distributed transaction, network latency, operasional berat |

Modular Monolith memberikan **jalan tengah** yang ideal: struktur kode yang rapi seperti microservices, namun dengan kemudahan deployment seperti monolith tradisional. Ketika aplikasi tumbuh dan membutuhkan skalabilitas horizontal, modul-modul dapat dengan mudah dipisahkan menjadi microservices yang sesungguhnya.

---

## Arsitektur

### Modular Monolith

```
┌─────────────────────────────────────────────────────────────┐
│                    MODULAR MONOLITH                          │
│                                                              │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐                   │
│  │  Catalog  │  │ Ordering │  │ Payment  │    ... Modul      │
│  │  Module   │  │  Module  │  │  Module  │                   │
│  └─────┬─────┘  └─────┬─────┘  └─────┬─────┘                │
│        │              │              │                        │
│  ┌─────┴──────────────┴──────────────┴─────┐                 │
│  │           Shared Infrastructure           │                 │
│  │  (Database, Event Bus, HTTP Router, dll)  │                 │
│  └───────────────────────────────────────────┘                 │
└─────────────────────────────────────────────────────────────┘
```

Setiap modul adalah **unit bisnis yang mandiri** dengan:
- **Database schema sendiri** (PostgreSQL schema isolation)
- **Event stream sendiri** (topics pada event bus)
- **Public contract** (interface) yang diekspos ke modul lain
- **Internal implementation** yang terenkapsulasi sepenuhnya

### Hexagonal Architecture (Ports & Adapters)

Setiap modul mengikuti pola **Hexagonal Architecture** (juga dikenal sebagai **Ports & Adapters**) yang memisahkan logika bisnis inti dari infrastruktur eksternal.

```
                    ┌──────────────────┐
                    │   Driving Side   │
                    │  (Primary Side)  │
                    └────────┬─────────┘
                             │
                    HTTP Request / Event
                             │
               ┌─────────────┴─────────────┐
               │                           │
        ┌──────┴──────┐           ┌────────┴────────┐
        │   Driving   │           │    Core /       │
        │  Adapters   │ ────────▶ │  Domain Layer   │ ────────▶ │  Driven    │
        │  (Primary)  │           │  (Ports & Use   │           │  Adapters  │
        │             │ ◀──────── │    Cases)       │ ◀──────── │ (Secondary)│
        └─────────────┘           └─────────────────┘           └────────────┘
               │                           │
               │                           │
        ┌──────┴──────┐           ┌────────┴────────┐
        │  HTTP       │           │  PostgreSQL     │
        │  Handler    │           │  Repository     │
        │  Event Bus  │           │  Event Handler  │
        └─────────────┘           └─────────────────┘
```

**Lapisan Arsitektur:**

1. **Domain Layer** (`internal/core/entity/`) — Entitas bisnis, value objects, dan aturan bisnis murni tanpa ketergantungan eksternal.
2. **Application Layer** (`internal/core/service/`) — Use cases / application services yang mengoordinasikan domain objects.
3. **Port Layer** (`internal/core/port/`) — Interface (contracts) yang mendefinisikan bagaimana layer luar berkomunikasi dengan core.
4. **Adapter Layer** (`internal/adapter/`) — Implementasi konkret dari ports:
   - **Driving Adapters** (HTTP handlers, event subscribers) — menerima input dari luar
   - **Driven Adapters** (PostgreSQL repositories, event publishers) — berkomunikasi dengan infrastruktur

### Domain-Driven Design (DDD)

Proyek ini menerapkan taktik DDD berikut:

| Konsep DDD | Implementasi | Contoh |
|-----------|-------------|--------|
| **Aggregate Root** | Entitas utama yang memastikan konsistensi transaksional | [`Order`](internal/modules/ordering/internal/core/entity/order.go:34), [`Product`](internal/modules/catalog/internal/core/entity/product.go:25) |
| **Entity** | Objek dengan identitas unik | [`OrderItem`](internal/modules/ordering/internal/core/entity/order_item.go:10) |
| **Value Object** | Objek tanpa identitas, dibedakan oleh nilainya | [`decimal.Decimal`](https://github.com/shopspring/decimal) (harga) |
| **Domain Event** | Sesuatu yang terjadi di domain yang relevan bagi modul lain | `order.created`, `payment.completed` |
| **Repository** | Abstraksi penyimpanan aggregate | [`port.Repository`](internal/modules/ordering/internal/core/port/port.go:14) |
| **Factory Method** | Constructor yang memvalidasi invariant bisnis | [`NewOrder()`](internal/modules/ordering/internal/core/entity/order.go:46), [`NewProduct()`](internal/modules/catalog/internal/core/entity/product.go:39) |
| **Sentinel Error** | Error terdefinisi yang mewakili pelanggaran aturan bisnis | [`ErrInsufficientPayment`](internal/modules/ordering/internal/core/entity/order.go:15) |

---

## Struktur Direktori

```
.
├── cmd/                                    # Entry points aplikasi
│   ├── api/                                # HTTP API Server
│   │   └── main.go                         # Inisialisasi & graceful shutdown
│   └── migrator/                           # Database Migration Runner
│       └── main.go                         # Eksekusi migrasi via Goose
│
├── internal/                               # Kode internal (tidak untuk diimpor eksternal)
│   ├── config/                             # Konfigurasi aplikasi
│   │   └── config.go                       # Struct Config dengan env tags & masking
│   │
│   ├── infrastructure/                     # Infrastruktur bersama (shared kernel)
│   │   ├── eventbus/                       # Event Bus Infrastructure
│   │   │   ├── inmemory.go                 # In-memory pub/sub (Watermill GoChannel)
│   │   │   └── outbox.go                   # Outbox pattern relay
│   │   └── http/                           # HTTP Utilities
│   │       └── response.go                 # Standard API response envelope
│   │
│   ├── modules/                            # Modul-modul bisnis
│   │   ├── catalog/                        # 🏷️ Modul Catalog (Manajemen Produk)
│   │   │   ├── contract.go                 # Public API interface
│   │   │   ├── errors.go                   # Domain errors publik
│   │   │   ├── module.go                   # Dependency injection & wiring
│   │   │   └── internal/                   # Implementasi internal (terenkapsulasi)
│   │   │       ├── adapter/
│   │   │       │   ├── http/               # Driving Adapter: REST API
│   │   │       │   │   ├── handler.go      # HTTP handler methods
│   │   │       │   │   ├── routes.go       # Route registrations
│   │   │       │   │   └── types.go        # Request/Response DTOs
│   │   │       │   ├── inmemory/           # Driven Adapter: Event Subscribers
│   │   │       │   │   ├── handler.go      # Event handler implementations
│   │   │       │   │   └── subscribers.go  # Event topic registrations
│   │   │       │   └── postgres/           # Driven Adapter: Database
│   │   │       │       ├── dbtx.go         # DB/TX abstraction interface
│   │   │       │       ├── repository.go   # PostgreSQL repository implementation
│   │   │       │       ├── tx_manager.go   # Transaction manager
│   │   │       │       └── migrations/     # SQL migrations (Go 1.25 embed)
│   │   │       └── core/                   # Domain Core
│   │   │           ├── entity/             # Domain entities & business rules
│   │   │           │   └── product.go      # Product aggregate root
│   │   │           ├── port/               # Port interfaces (contracts)
│   │   │           │   └── port.go         # Service, Repository, TxManager interfaces
│   │   │           └── service/            # Application services
│   │   │               └── service.go      # Use case implementations
│   │   │
│   │   ├── ordering/                       # 📦 Modul Ordering (Manajemen Pesanan)
│   │   │   ├── contract.go                 # Public API interface
│   │   │   ├── errors.go                   # Domain errors publik (aliasing)
│   │   │   ├── migration.go                # Expose embed.FS untuk migrator
│   │   │   ├── module.go                   # Dependency injection & wiring
│   │   │   └── internal/
│   │   │       ├── adapter/
│   │   │       │   ├── http/               # Driving Adapter: REST API
│   │   │       │   │   ├── handler.go
│   │   │       │   │   ├── routes.go
│   │   │       │   │   └── types.go
│   │   │       │   ├── inmemory/           # Driven Adapter: Event Subscribers
│   │   │       │   │   ├── handler.go
│   │   │       │   │   └── subscribers.go
│   │   │       │   └── postgres/           # Driven Adapter: Database
│   │   │       │       ├── dbtx.go
│   │   │       │       ├── repository.go
│   │   │       │       ├── tx_manager.go
│   │   │       │       └── migrations/
│   │   │       └── core/
│   │   │           ├── entity/
│   │   │           │   ├── order.go        # Order aggregate root
│   │   │           │   └── order_item.go   # OrderItem child entity
│   │   │           ├── port/
│   │   │           │   └── port.go
│   │   │           └── service/
│   │   │               └── service.go
│   │   │
│   │   └── payment/                        # 💳 Modul Payment (Manajemen Pembayaran)
│   │       ├── contract.go                 # Public API interface
│   │       ├── errors.go                   # Domain errors publik
│   │       └── internal/
│   │           ├── adapter/
│   │           │   ├── http/               # Driving Adapter: REST API
│   │           │   │   └── handler.go
│   │           │   └── postgres/           # Driven Adapter: Database
│   │           │       ├── repository.go
│   │           │       └── migrations/
│   │           └── core/
│   │               ├── entity/
│   │               │   ├── billing.go      # Billing aggregate root
│   │               │   ├── billing_status.go # BillingStatus value object
│   │               │   ├── event.go        # OutboxEvent & ProcessedEvent
│   │               │   ├── payment.go      # Sentinel errors
│   │               │   └── transaction.go  # Transaction entity
│   │               ├── port/
│   │               │   └── port.go
│   │               └── service/
│   │                   └── service.go
│   │
│   └── server/                             # Server bootstrapping
│       └── server.go                       # Inisialisasi server, wiring modul, graceful shutdown
│
├── .github/workflows/                      # GitHub Actions CI/CD
│   ├── ci.yml                              # Continuous Integration
│   ├── cd.yml                              # Continuous Deployment
│   └── security-scan.yml                   # Security vulnerability scanning
│
├── Dockerfile                              # Multi-stage Docker build
├── docker-compose.yml                      # Docker Compose (api, migrator, postgres, redis)
├── .env.example                            # Template konfigurasi environment
├── makefile                                # Automation commands
├── go.mod                                  # Go module definition
└── go.sum                                  # Go module checksum
```

---

## Modul Bisnis

### Modul Catalog

**Tanggung Jawab:** Manajemen produk dan inventaris.

| Operasi | HTTP Endpoint | Deskripsi |
|---------|--------------|-----------|
| `CreateProduct` | `POST /api/v1/products` | Membuat produk baru dengan nama, harga, dan stok awal |
| `RestockProduct` | `POST /api/v1/products/{productID}/restock` | Menambah stok produk yang sudah ada |
| `DispatchProducts` | *Event-driven* | Mengurangi stok produk saat pesanan dibuat (dipicu oleh event `order.created`) |

**Entity Utama:** [`Product`](internal/modules/catalog/internal/core/entity/product.go:25)

```go
type Product struct {
    ID        string          // ULID — identitas unik
    CreatedAt time.Time       // Waktu pembuatan
    Name      string          // Nama produk
    Price     decimal.Decimal // Harga (menggunakan decimal untuk presisi keuangan)
    Qty       int             // Jumlah stok
}
```

**Aturan Bisnis (Invariant):**
- Nama produk tidak boleh kosong
- Harga harus lebih besar dari nol
- Stok tidak boleh negatif
- Stok tidak boleh dikurangi melebihi stok yang tersedia

**Event yang Dikonsumsi:**
| Topic | Handler | Tujuan |
|-------|---------|--------|
| `order.created` | [`HandleOrderCreated`](internal/modules/catalog/internal/adapter/inmemory/handler.go:22) | Mengurangi stok produk sesuai pesanan |

### Modul Ordering

**Tanggung Jawab:** Manajemen siklus hidup pesanan.

| Operasi | HTTP Endpoint | Deskripsi |
|---------|--------------|-----------|
| `CreateOrder` | `POST /api/v1/orders` | Membuat pesanan baru dengan status `pending` |
| `AddItem` | `POST /api/v1/orders/{orderID}/items` | Menambahkan item ke dalam pesanan |
| `PayOrder` | `POST /api/v1/orders/{orderID}/pay` | Memproses pembayaran pesanan |

**Entity Utama:** [`Order`](internal/modules/ordering/internal/core/entity/order.go:34)

```go
type Order struct {
    ID          string              // ULID
    Items       []OrderItem         // Item-item dalam pesanan
    TotalAmount decimal.Decimal     // Total harga (dihitung otomatis)
    Status      OrderStatus         // pending | paid | shipped | completed | cancelled
    CreatedAt   time.Time
}
```

**State Machine Status Pesanan:**
```
pending ──▶ paid ──▶ shipped ──▶ completed
    │
    └──▶ cancelled
```

**Aturan Bisnis (Invariant):**
- Total amount dihitung otomatis dari item-item yang ditambahkan
- Pembayaran harus >= total amount
- Status hanya bertransisi sesuai state machine di atas

**Event yang Dipublikasikan (via Outbox Pattern):**
| Topic | Trigger | Tujuan |
|-------|---------|--------|
| `order.created` | Setelah pesanan dibuat | Memberi tahu modul Catalog untuk dispatch produk |

**Event yang Dikonsumsi:**
| Topic | Handler | Tujuan |
|-------|---------|--------|
| `payment.completed` | [`HandlePaymentCompleted`](internal/modules/ordering/internal/adapter/inmemory/handler.go:38) | Memperbarui status pesanan menjadi `paid` |

### Modul Payment

**Tanggung Jawab:** Manajemen billing dan transaksi pembayaran.

| Operasi | Deskripsi |
|---------|-----------|
| `DeductBalance` | Memotong saldo pengguna untuk pembayaran pesanan |
| `GetPaymentStatus` | Mendapatkan status pembayaran suatu pesanan |

**Entity Utama:** [`Billing`](internal/modules/payment/internal/core/entity/billing.go:11)

```go
type Billing struct {
    ID         string          // ULID
    CreatedAt  time.Time
    OrderID    string          // Soft reference ke Order
    Amount     decimal.Decimal // Total tagihan
    PaidAmount decimal.Decimal // Jumlah yang sudah dibayar
    Status     BillingStatus   // unpaid | partially_paid | paid
}
```

**State Machine Status Billing:**
```
unpaid ──▶ partially_paid ──▶ paid
```

**Aturan Bisnis (Invariant):**
- Order ID tidak boleh kosong
- Amount harus lebih besar dari nol
- Pembayaran tidak boleh melebihi sisa tagihan
- Jumlah pembayaran tidak boleh negatif

---

## Event-Driven Architecture

### In-Memory Event Bus

Proyek ini menggunakan **Watermill** dengan **GoChannel** sebagai in-memory event bus untuk komunikasi antar modul secara asynchronous.

```
┌──────────────┐     Publish("order.created")     ┌──────────────┐
│  Ordering    │ ────────────────────────────────▶ │    Event     │
│   Module     │                                   │     Bus      │
└──────────────┘                                   │  (InMemory)  │
                                                   └──────┬───────┘
                                                          │
                                            Subscribe("order.created")
                                                          │
                                                   ┌──────┴───────┐
                                                   │   Catalog    │
                                                   │   Module     │
                                                   └──────────────┘
```

**Implementasi:** [`eventbus.InMemory`](internal/infrastructure/eventbus/inmemory.go:12)

Fitur:
- Publish event ke topic tertentu dengan payload JSON
- Subscribe ke topic dengan handler function
- Automatic acknowledgment (Ack/Nack)
- Graceful shutdown via context cancellation
- Concurrent subscriber processing (goroutine per subscriber)

### Outbox Pattern

**Outbox Pattern** memastikan **reliable event delivery** dengan menyimpan event ke database dalam transaksi yang sama dengan operasi bisnis, kemudian mempublikasikannya secara asynchronous.

```
┌─────────────────────────────────────────────────────────────┐
│                    DATABASE TRANSACTION                       │
│                                                              │
│  1. Update status Order menjadi "paid"                       │
│  2. INSERT ke ordering.outbox_events (topic, payload)        │
│                                                              │
│  ✅ Atomic: Kedua operasi sukses atau gagal bersama-sama     │
└─────────────────────────────────────────────────────────────┘
                            │
                            ▼
              ┌─────────────────────────────┐
              │     Outbox Relay Worker      │
              │  (Polling setiap 2 detik)    │
              └────────────┬────────────────┘
                           │
              Fetch pending events → Publish ke Event Bus → Delete
```

**Implementasi:** [`eventbus.Outbox`](internal/infrastructure/eventbus/outbox.go:17)

Konfigurasi relay di [`module.go`](internal/modules/ordering/module.go:50):
```go
outbox.RunRelay(ctx, "ordering.outbox_events", 50, 2*time.Second)
// Parameter: context, table name, batch size, polling interval
```

**Keuntungan Outbox Pattern:**
1. **Exactly-Once Delivery** — Event tidak hilang meskipun aplikasi crash setelah transaksi
2. **Transactional Integrity** — Event disimpan dalam transaksi database yang sama dengan operasi bisnis
3. **Ordered Processing** — Event diproses sesuai urutan pembuatan (ORDER BY created_at ASC)
4. **Fault Tolerance** — Jika publish gagal, event akan di-retry pada siklus polling berikutnya

### Idempotency

Untuk memastikan event tidak diproses lebih dari sekali (duplicate detection), setiap modul menyimpan daftar event yang sudah diproses:

```sql
CREATE TABLE ordering.processed_events (
    event_id varchar(26) PRIMARY KEY,  -- Idempotency Key
    processed_at timestamp with time zone NOT NULL DEFAULT now()
);
```

Alur idempotency:
1. Terima event dengan ID tertentu
2. Cek apakah ID sudah ada di tabel `processed_events`
3. Jika sudah ada → skip (return nil)
4. Jika belum → proses event, simpan ID ke `processed_events` (dalam transaksi yang sama)

---

## Teknologi & Library

| Library | Kegunaan | Versi |
|---------|----------|-------|
| [Go](https://go.dev/) | Bahasa pemrograman utama | 1.25 |
| [go-chi/chi/v5](https://github.com/go-chi/chi) | HTTP router (lightweight, idiomatic) | v5.2.5 |
| [jackc/pgx/v5](https://github.com/jackc/pgx) | PostgreSQL driver & connection pool | v5.8.0 |
| [ThreeDotsLabs/watermill](https://github.com/ThreeDotsLabs/watermill) | Event bus (in-memory pub/sub) | v1.5.1 |
| [pressly/goose/v3](https://github.com/pressly/goose) | Database migration tool | v3.27.0 |
| [caarlos0/env/v11](https://github.com/caarlos0/env) | Environment variable parser | v11.4.0 |
| [joho/godotenv](https://github.com/joho/godotenv) | .env file loader | v1.5.1 |
| [oklog/ulid/v2](https://github.com/oklog/ulid) | ULID generation (sortable unique IDs) | v2.1.1 |
| [shopspring/decimal](https://github.com/shopspring/decimal) | Decimal arithmetic (keuangan) | v1.4.0 |
| [go-playground/validator/v10](https://github.com/go-playground/validator) | Request validation | v10.30.2 |
| [golangci-lint](https://golangci-lint.run/) | Linter (static analysis) | v2.5.0 |
| [air-verse/air](https://github.com/air-verse/air) | Hot reload untuk development | latest |

---

## Persyaratan Sistem

- **Go** 1.25 atau lebih baru
- **Docker** & **Docker Compose** (untuk containerized development)
- **PostgreSQL** 16 (atau gunakan Docker)
- **Redis** 7 (atau gunakan Docker)
- **Make** (opsional, untuk menggunakan Makefile commands)

---

## Panduan Memulai

### 1. Clone Repository

```bash
git clone https://github.com/aburizalpurnama/project-structure.git
cd project-structure
```

### 2. Konfigurasi Environment

```bash
cp .env.example .env
# Edit .env sesuai kebutuhan Anda
```

Konfigurasi minimal yang diperlukan:
```env
DB_HOST=localhost
DB_PORT=5432
DB_USERNAME=postgres
DB_PASSWORD=postgres
DB_NAME=project
REDIS_HOST=localhost
JWT_SECRET=your-secure-secret-key
MAILGUN_API_KEY=your-mailgun-key
MAILGUN_DOMAIN=your-domain
MAILGUN_SENDER_EMAIL=sender@your-domain.com
```

### 3. Menjalankan dengan Docker Compose

Cara termudah untuk menjalankan seluruh stack:

```bash
# Build & jalankan semua service
docker compose up -d --build

# Lihat logs
docker compose logs -f

# Hentikan semua service
docker compose down
```

Ini akan menjalankan:
- **PostgreSQL 16** — Database utama
- **Redis 7** — Cache / session store
- **Migrator** — Menjalankan migrasi database (one-shot)
- **API Server** — HTTP API (port 3000)

### 4. Menjalankan Secara Lokal

```bash
# Pastikan PostgreSQL dan Redis sudah berjalan (via Docker atau lokal)

# Install dependencies
go mod tidy

# Jalankan migrasi database
make migration-up

# Jalankan API server
make run
```

Server akan berjalan di `http://localhost:3000`.

### 5. Menjalankan Migrasi Database

```bash
# Menjalankan semua migrasi yang pending
make migration-up

# Rollback migrasi terakhir
make migration-down

# Melihat status migrasi
make migration-status

# Membuat file migrasi baru
make migration-create NAME=create_users_table
```

---

## API Reference

Semua response API mengikuti format envelope standar:

**Success Response:**
```json
{
    "success": true,
    "data": { ... },
    "message": "optional message"
}
```

**Error Response:**
```json
{
    "success": false,
    "error": {
        "code": "ERROR_CODE",
        "message": "Human-readable description",
        "details": "Optional debug info (hanya di non-production)"
    }
}
```

**Paginated Response:**
```json
{
    "success": true,
    "data": [ ... ],
    "pagination": {
        "page": 1,
        "per_page": 20,
        "total": 100,
        "total_pages": 5
    }
}
```

### Catalog API

#### `POST /api/v1/products`

Membuat produk baru.

**Request Body:**
```json
{
    "name": "Kaos Polos Premium",
    "price": "150000.00",
    "qty": 100
}
```

**Response (201 Created):**
```json
{
    "success": true,
    "data": {
        "id": "01JQXYZ...",
        "name": "Kaos Polos Premium",
        "price": "150000.00",
        "quantity": 100
    },
    "message": "product created successfully"
}
```

#### `POST /api/v1/products/{productID}/restock`

Menambah stok produk.

**Request Body:**
```json
{
    "qty": 50
}
```

**Response (200 OK):**
```json
{
    "success": true,
    "data": {
        "message": "product restocked successfully",
        "product_id": "01JQXYZ...",
        "new_qty": 50
    }
}
```

### Ordering API

#### `POST /api/v1/orders`

Membuat pesanan baru (kosong).

**Response (201 Created):**
```json
{
    "success": true,
    "data": {
        "id": "01JQXYZ...",
        "status": "pending"
    },
    "message": "order created successfully"
}
```

#### `POST /api/v1/orders/{orderID}/items`

Menambahkan item ke pesanan.

**Request Body:**
```json
{
    "product_id": "01JQXYZ...",
    "quantity": 2,
    "price": "150000.00"
}
```

**Response (200 OK):**
```json
{
    "success": true,
    "data": {
        "message": "item added successfully",
        "order_id": "01JQXYZ..."
    }
}
```

#### `POST /api/v1/orders/{orderID}/pay`

Memproses pembayaran pesanan.

**Request Body:**
```json
{
    "amount": "300000.00"
}
```

**Response (200 OK):**
```json
{
    "success": true,
    "data": {
        "message": "payment processed successfully",
        "order_id": "01JQXYZ...",
        "status": "paid"
    }
}
```

---

## Pengembangan

### Makefile Commands

| Command | Deskripsi |
|---------|-----------|
| `make build` | Build binary produksi ke `./build/` |
| `make run` | Menjalankan aplikasi |
| `make run-hot` | Menjalankan dengan hot-reload (memerlukan `air`) |
| `make test` | Menjalankan semua unit test |
| `make test-cover` | Menjalankan test dengan coverage report |
| `make lint` | Menjalankan golangci-lint |
| `make tidy` | Membersihkan go.mod dan go.sum |
| `make clean` | Membersihkan build artifacts |
| `make install-tools` | Menginstall alat pengembangan (goose, air, golangci-lint) |
| `make migration-up` | Menjalankan migrasi database |
| `make migration-down` | Rollback migrasi terakhir |
| `make migration-status` | Melihat status migrasi |
| `make docker-build-all` | Build semua Docker images |
| `make docker-compose-up` | Menjalankan semua service Docker |
| `make docker-compose-down` | Menghentikan semua service Docker |
| `make help` | Menampilkan help (default target) |

### Testing

```bash
# Menjalankan semua unit test
make test

# Menjalankan test dengan coverage
make test-cover

# Menjalankan test secara spesifik
go test -v -run TestCreateOrder ./internal/modules/ordering/...
```

### Linting

```bash
# Menjalankan linter
make lint

# Atau langsung dengan golangci-lint
golangci-lint run
```

### Hot Reload

Untuk development yang lebih cepat, gunakan **Air** untuk hot-reload:

```bash
# Install Air
make install-tools

# Jalankan dengan hot-reload
make run-hot
```

Air akan secara otomatis me-rebuild dan me-restart aplikasi setiap kali ada perubahan kode.

---

## CI/CD Pipeline

### Continuous Integration (CI)

File: [`.github/workflows/ci.yml`](.github/workflows/ci.yml)

Dipicu pada setiap push dan pull request ke branch `main` dan `develop`.

**Jobs:**
1. **Lint** — Static analysis dengan golangci-lint (timeout: 10 menit)
2. **Test** — Unit test dengan race detection dan coverage (timeout: 10 menit)
3. **Build** — Verifikasi Docker images dapat dibangun (timeout: 15 menit, dependen pada lint & test)

### Continuous Deployment (CD)

File: [`.github/workflows/cd.yml`](.github/workflows/cd.yml)

Dipicu pada push ke branch `main`.

**Jobs:**
1. **Quality Gate** — Menjalankan ulang CI sebagai gate
2. **Publish** — Build dan push Docker images ke GitHub Container Registry (GHCR)
3. **Deploy** — Deploy ke server via SSH + Docker Compose

**Tagging Strategy:**
- `semver` — Berdasarkan version tag (e.g., `v1.2.3`)
- `sha` — Berdasarkan commit SHA
- `latest` — Branch default (main)

### Security Scan

File: [`.github/workflows/security-scan.yml`](.github/workflows/security-scan.yml)

Dijadwalkan setiap hari Senin pukul 06:00 UTC, dan dapat dipicu manual.

**Jobs:**
1. **Go Vulnerability Check** — Menggunakan `govulncheck` untuk memindai dependensi Go
2. **Trivy Container Scan** — Memindai Docker image untuk CVE kritis dan tinggi

---

## Docker & Container

### Multi-Stage Build

File: [`Dockerfile`](Dockerfile)

Menggunakan **multi-stage build** untuk menghasilkan image yang kecil, aman, dan efisien.

**Stage Build:**
| Stage | Base Image | Tujuan |
|-------|-----------|--------|
| `builder` | `golang:1.25-alpine` | Download dependencies & compile |
| `server-builder` | `builder` | Compile binary server |
| `migrator-builder` | `builder` | Compile binary migrator |
| `server` | `gcr.io/distroless/static-debian12:nonroot` | Production server image |
| `migrator` | `gcr.io/distroless/static-debian12:nonroot` | Production migrator image |

**Keamanan:**
- **Distroless base image** — Tidak ada shell, package manager, atau tools yang tidak perlu
- **Non-root user** — Aplikasi berjalan sebagai `nonroot:nonroot`
- **CGO disabled** — Static binary tanpa ketergantungan sistem
- **Stripped binary** — `-ldflags="-s -w"` untuk ukuran binary minimal
- **CA certificates & timezone** — Disalin dari builder stage

### Docker Compose Services

File: [`docker-compose.yml`](docker-compose.yml)

| Service | Image | Fungsi | Dependensi |
|---------|-------|--------|-----------|
| `postgres` | `postgres:16-alpine` | Database utama | - |
| `redis` | `redis:7-alpine` | Cache / session store | - |
| `migrator` | `project-migrator:latest` | Menjalankan migrasi DB (one-shot) | postgres (healthcheck) |
| `api` | `project-api:latest` | HTTP API server | migrator (completed), redis (healthy) |

**Service Dependencies:**
- `migrator` menunggu `postgres` sehat (healthcheck)
- `api` menunggu `migrator` selesai dengan sukses DAN `redis` sehat
- Urutan ini memastikan database siap dan termigrasi sebelum API menerima request

**Healthcheck:**
```yaml
api:
  healthcheck:
    test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:3000/health"]
    interval: 15s
    timeout: 5s
    retries: 3
    start_period: 30s
```

---

## Graceful Shutdown

Aplikasi mendukung **Graceful Shutdown** untuk menangani sinyal terminasi dari OS atau Kubernetes (SIGINT/SIGTERM) dengan aman.

**Alur Graceful Shutdown:**

```
SIGTERM (dari Kubernetes) / SIGINT (Ctrl+C)
                    │
                    ▼
          ┌─────────────────┐
          │  1. Terima      │
          │     Sinyal      │
          └────────┬────────┘
                   │
          ┌────────┴────────┐
          │  2. HTTP Server │
          │     Berhenti    │
          │     Menerima    │
          │     Request     │
          │     Baru        │
          └────────┬────────┘
                   │
          ┌────────┴────────┐
          │  3. Tunggu      │
          │     Request     │
          │     Sedang      │
          │     Berjalan    │
          │     (max 10s)   │
          └────────┬────────┘
                   │
          ┌────────┴────────┐
          │  4. Tutup       │
          │     Event Bus   │
          └────────┬────────┘
                   │
          ┌────────┴────────┐
          │  5. Tutup       │
          │     Koneksi     │
          │     Database    │
          └────────┬────────┘
                   │
                   ▼
          ✅ Server berhenti dengan aman
```

**Implementasi:** [`cmd/api/main.go`](cmd/api/main.go:27)

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

// ... start server in goroutine ...

<-ctx.Done()  // Block sampai sinyal diterima

// Graceful shutdown dengan timeout 10 detik
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

srv.Shutdown(ctx)
```

**Urutan shutdown** (di [`server.go`](internal/server/server.go:129)):
1. HTTP Server berhenti menerima request baru
2. Event bus (gochannel) ditutup
3. Koneksi database ditutup

---

## Konfigurasi Aplikasi

File: [`internal/config/config.go`](internal/config/config.go)

Konfigurasi dikelola melalui **environment variables** dengan parsing otomatis menggunakan library [`caarlos0/env`](https://github.com/caarlos0/env). File `.env` didukung untuk lingkungan development.

### Application Settings

| Variable | Default | Deskripsi |
|----------|---------|-----------|
| `APP_ENV` | `development` | Environment (`development`, `staging`, `production`) |
| `APP_NAME` | `my-project` | Nama aplikasi |
| `APP_LOG_LEVEL` | `info` | Level logging |
| `SERVER_PORT` | `3000` | Port HTTP server |

### Database Configuration

| Variable | Default | Required | Deskripsi |
|----------|---------|----------|-----------|
| `DATABASE_URL` | - | No | Full DSN (alternatif ke per-field) |
| `DB_HOST` | - | ✅ Yes | Host database |
| `DB_PORT` | `5432` | No | Port database |
| `DB_USERNAME` | - | ✅ Yes | Username database |
| `DB_PASSWORD` | - | ✅ Yes | Password database (teredact di log) |
| `DB_NAME` | - | ✅ Yes | Nama database |
| `DB_SSLMODE` | `disable` | No | SSL mode |
| `DB_TIMEZONE` | `Asia/Jakarta` | No | Timezone |
| `DB_MAX_IDLE_CONNS` | `10` | No | Max idle connections |
| `DB_MAX_OPEN_CONNS` | `100` | No | Max open connections |
| `DB_CONN_MAX_LIFETIME` | `1h` | No | Max connection lifetime |

### Redis Configuration

| Variable | Default | Required | Deskripsi |
|----------|---------|----------|-----------|
| `REDIS_HOST` | - | ✅ Yes | Host Redis |
| `REDIS_PORT` | `6379` | No | Port Redis |
| `REDIS_PASSWORD` | - | No | Password Redis (teredact) |
| `REDIS_DB` | `0` | No | Database index Redis |

### Security Configuration

| Variable | Default | Required | Deskripsi |
|----------|---------|----------|-----------|
| `JWT_SECRET` | - | ✅ Yes | Secret key JWT (teredact) |
| `JWT_EXPIRATION_MINUTES` | `60` | No | Masa berlaku token JWT |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:5173,http://localhost:3000` | No | Origin yang diizinkan CORS |

### Email Service (Mailgun)

| Variable | Required | Deskripsi |
|----------|----------|-----------|
| `MAILGUN_API_KEY` | ✅ Yes | API Key Mailgun (teredact) |
| `MAILGUN_DOMAIN` | ✅ Yes | Domain Mailgun |
| `MAILGUN_SENDER_EMAIL` | ✅ Yes | Email pengirim |

### OpenTelemetry Tracing

| Variable | Default | Deskripsi |
|----------|---------|-----------|
| `TRACING_ENABLED` | `false` | Mengaktifkan tracing |
| `TRACING_EXPORTER` | `stdout` | Exporter (`stdout` atau `otlp`) |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `localhost:4317` | OTLP endpoint |
| `OTEL_EXPORTER_OTLP_INSECURE` | `true` | Gunakan koneksi insecure |
| `OTEL_EXPORTER_OTLP_HEADERS` | - | Headers untuk OTLP (teredact) |

### Security: Secret Masking

Struct [`Config`](internal/config/config.go:15) mengimplementasikan [`fmt.Stringer`](internal/config/config.go:66) untuk mencegah kebocoran secret saat logging:

```go
func (c *Config) String() string {
    // Field dengan tag `mask:"true"` akan ditampilkan sebagai [REDACTED]
}
```

---

## Panduan Kontribusi

Kami menyambut kontribusi dari siapa pun! Berikut panduan untuk berkontribusi:

### Branch Strategy

- `main` — Branch produksi (stable)
- `develop` — Branch pengembangan (integration)
- `feature/*` — Branch untuk fitur baru (e.g., `feature/payment-module`)
- `fix/*` — Branch untuk perbaikan bug (e.g., `fix/order-validation`)
- `docs/*` — Branch untuk dokumentasi (e.g., `docs/api-reference`)

### Workflow Kontribusi

1. **Fork** repository ini
2. Buat branch baru: `git checkout -b feature/your-feature-name`
3. Lakukan perubahan yang diperlukan
4. Pastikan semua test lulus: `make test`
5. Pastikan linter bersih: `make lint`
6. Commit dengan pesan yang jelas dan deskriptif
7. Push ke branch Anda: `git push origin feature/your-feature-name`
8. Buat **Pull Request** ke branch `develop`

### Panduan Penulisan Kode

- Ikuti [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- Gunakan nama yang deskriptif untuk variable, function, dan type
- Tulis unit test untuk setiap use case baru
- Dokumentasikan public API dengan komentar Go-style
- Jaga agar package tetap fokus pada satu tanggung jawab
- Hindari cyclic dependencies antar modul

### Menambahkan Modul Baru

Untuk menambahkan modul bisnis baru, ikuti struktur yang sudah ada:

1. Buat direktori di `internal/modules/{nama-modul}/`
2. Definisikan **public contract** di `contract.go`
3. Definisikan **domain errors** di `errors.go`
4. Buat **module initializer** di `module.go`
5. Implementasi **core layer** (entity, port, service)
6. Implementasi **adapter layer** (HTTP, PostgreSQL, event handlers)
7. Daftarkan modul di [`server.go`](internal/server/server.go:78)
8. Buat SQL migration di `internal/adapter/postgres/migrations/`

---

## Lisensi

Proyek ini dilisensikan di bawah **MIT License**. Lihat file [LICENSE](LICENSE) untuk informasi lebih lanjut.

---

<p align="center">
  Dibuat dengan ❤️ menggunakan Go, DDD, dan Hexagonal Architecture
</p>