-- +goose Up
-- +goose StatementBegin
CREATE SCHEMA IF NOT EXISTS payment;

CREATE TYPE payment.billing_status_enum AS ENUM ('paid', 'unpaid', 'partially_paid');

CREATE TABLE IF NOT EXISTS payment.billings (
    id varchar(26) NOT NULL PRIMARY KEY,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    order_id varchar(26) NOT NULL, -- SOFT REFERENCE ke ordering.orders
    amount numeric(18,2) NOT NULL,
    paid_amount numeric(18,2) NOT NULL DEFAULT 0,
    status payment.billing_status_enum NOT NULL DEFAULT 'unpaid'
);
CREATE INDEX idx_payment_billings_order_id ON payment.billings(order_id);

CREATE TABLE IF NOT EXISTS payment.transactions (
    id varchar(26) NOT NULL PRIMARY KEY,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    billing_id varchar(26) NOT NULL,
    amount numeric(18,2) NOT NULL,
    FOREIGN KEY (billing_id) REFERENCES payment.billings(id) ON DELETE CASCADE
);

-- Infrastruktur Event-Driven khusus Modul Payment
CREATE TABLE IF NOT EXISTS payment.outbox_events (
    id varchar(26) NOT NULL PRIMARY KEY,
    topic varchar(255) NOT NULL,
    payload jsonb NOT NULL,
    created_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS payment.processed_events (
    event_id varchar(26) NOT NULL PRIMARY KEY,
    processed_at timestamp with time zone NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS payment.processed_events;
DROP TABLE IF EXISTS payment.outbox_events;
DROP TABLE IF EXISTS payment.transactions;
DROP TABLE IF EXISTS payment.billings;
DROP TYPE IF EXISTS payment.billing_status_enum;
DROP SCHEMA IF EXISTS payment;
-- +goose StatementEnd
