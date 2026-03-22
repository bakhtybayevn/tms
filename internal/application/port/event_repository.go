package port

import (
	"context"

	"github.com/bakhtybayevn/tms/internal/domain/event"
)

// EventRepository defines the persistence contract for shipment status events.
type EventRepository interface {
	Create(ctx context.Context, e *event.StatusEvent) error
	ListByShipmentID(ctx context.Context, shipmentID string) ([]*event.StatusEvent, error)
}
