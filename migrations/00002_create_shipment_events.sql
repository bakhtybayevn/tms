-- +goose Up
CREATE TABLE shipment_events (
    id          UUID PRIMARY KEY,
    shipment_id UUID NOT NULL REFERENCES shipments(id),
    status      INT NOT NULL,
    note        TEXT NOT NULL DEFAULT '',
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_events_shipment ON shipment_events(shipment_id);
CREATE INDEX idx_events_occurred ON shipment_events(shipment_id, occurred_at);

-- +goose Down
DROP TABLE IF EXISTS shipment_events;
