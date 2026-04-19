-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS ulid;
CREATE SCHEMA IF NOT EXISTS ordering; -- Namespace untuk modul order

CREATE TYPE ordering.order_status_enum AS ENUM ('pending', 'paid', 'shipped', 'completed', 'cancelled');

CREATE TABLE IF NOT EXISTS ordering.orders (
    id ulid NOT NULL DEFAULT gen_ulid() PRIMARY KEY,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    total_amount numeric(18,2) NOT NULL,
    status ordering.order_status_enum NOT NULL DEFAULT 'pending'
);

CREATE TABLE IF NOT EXISTS ordering.order_items (
    id ulid NOT NULL DEFAULT gen_ulid() PRIMARY KEY,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    order_id ulid NOT NULL,
    product_id ulid NOT NULL, -- SOFT REFERENCE (Tidak ada FK ke catalog.products)
    quantity integer NOT NULL,
    price numeric(18,2) NOT NULL,
    -- FK diperbolehkan jika masih di dalam SATU MODUL (Aggregate)
    FOREIGN KEY (order_id) REFERENCES ordering.orders(id) ON DELETE CASCADE
);

-- Index sangat wajib untuk Soft Reference agar query tidak lambat
CREATE INDEX idx_ordering_order_items_product_id ON ordering.order_items(product_id);

-- Infrastruktur Event-Driven khusus Modul Order
CREATE TABLE IF NOT EXISTS ordering.outbox_events (
    id ulid NOT NULL DEFAULT gen_ulid() PRIMARY KEY,
    topic varchar(255) NOT NULL,
    payload jsonb NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS ordering.processed_events (
    event_id ulid PRIMARY KEY, -- Idempotency Key
    processed_at timestamp with time zone NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS ordering.processed_events;
DROP TABLE IF EXISTS ordering.outbox_events;
DROP TABLE IF EXISTS ordering.order_items;
DROP TABLE IF EXISTS ordering.orders;
DROP TYPE IF EXISTS ordering.order_status_enum;
DROP SCHEMA IF EXISTS ordering;
DROP EXTENSION IF EXISTS ulid;
-- +goose StatementEnd
