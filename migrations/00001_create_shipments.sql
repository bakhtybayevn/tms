-- +goose Up
CREATE TABLE shipments (
    id               UUID PRIMARY KEY,
    reference_number VARCHAR(255) NOT NULL UNIQUE,
    origin           VARCHAR(255) NOT NULL,
    destination      VARCHAR(255) NOT NULL,
    current_status   INT NOT NULL DEFAULT 1,
    driver_name      VARCHAR(255) NOT NULL,
    driver_phone     VARCHAR(50)  NOT NULL,
    driver_license   VARCHAR(100) NOT NULL,
    unit_number      VARCHAR(100) NOT NULL,
    unit_type        VARCHAR(100) NOT NULL,
    shipment_amount  NUMERIC(12,2) NOT NULL,
    driver_revenue   NUMERIC(12,2) NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_shipments_reference ON shipments(reference_number);
CREATE INDEX idx_shipments_status ON shipments(current_status);

-- +goose Down
DROP TABLE IF EXISTS shipments;
