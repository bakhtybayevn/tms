package postgres

import (
	"context"
	"fmt"

	"github.com/bakhtybayevn/tms/internal/domain/event"
	"github.com/bakhtybayevn/tms/internal/domain/shipment"
	"github.com/jackc/pgx/v5/pgxpool"
)

// EventRepository implements port.EventRepository using PostgreSQL.
type EventRepository struct {
	pool *pgxpool.Pool
}

// NewEventRepository creates a new EventRepository.
func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

// Create inserts a new status event into the database.
func (r *EventRepository) Create(ctx context.Context, e *event.StatusEvent) error {
	query := `
		INSERT INTO shipment_events (id, shipment_id, status, note, occurred_at)
		VALUES ($1, $2, $3, $4, $5)`

	_, err := r.pool.Exec(ctx, query,
		e.ID, e.ShipmentID, int(e.Status), e.Note, e.OccurredAt,
	)
	if err != nil {
		return fmt.Errorf("inserting event: %w", err)
	}
	return nil
}

// ListByShipmentID retrieves all status events for a shipment, ordered by occurred_at.
func (r *EventRepository) ListByShipmentID(ctx context.Context, shipmentID string) ([]*event.StatusEvent, error) {
	query := `
		SELECT id, shipment_id, status, note, occurred_at
		FROM shipment_events
		WHERE shipment_id = $1
		ORDER BY occurred_at ASC`

	rows, err := r.pool.Query(ctx, query, shipmentID)
	if err != nil {
		return nil, fmt.Errorf("listing events: %w", err)
	}
	defer rows.Close()

	var events []*event.StatusEvent
	for rows.Next() {
		var e event.StatusEvent
		var status int
		if err := rows.Scan(&e.ID, &e.ShipmentID, &status, &e.Note, &e.OccurredAt); err != nil {
			return nil, fmt.Errorf("scanning event: %w", err)
		}
		e.Status = shipment.Status(status)
		events = append(events, &e)
	}

	return events, nil
}
