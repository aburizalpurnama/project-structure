-- +goose Up
-- +goose StatementBegin
CREATE SCHEMA IF NOT EXISTS catalog; -- Namespace untuk modul product

CREATE TABLE IF NOT EXISTS catalog.products (
    id varchar(26) NOT NULL PRIMARY KEY,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    name varchar(255) NOT NULL,
    price numeric(18,2) NOT NULL,
    qty integer NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS catalog.products;
DROP SCHEMA IF EXISTS catalog;
-- +goose StatementEnd
