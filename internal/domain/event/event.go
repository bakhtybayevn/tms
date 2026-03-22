package event

import (
	"time"

	"github.com/bakhtybayevn/tms/internal/domain/shipment"
	"github.com/google/uuid"
)

// StatusEvent is an immutable record of a shipment status change.
type StatusEvent struct {
	ID         string
	ShipmentID string
	Status     shipment.Status
	Note       string
	OccurredAt time.Time
}

// NewStatusEvent creates a new StatusEvent with a generated UUID and current timestamp.
func NewStatusEvent(shipmentID string, status shipment.Status, note string) *StatusEvent {
	return &StatusEvent{
		ID:         uuid.New().String(),
		ShipmentID: shipmentID,
		Status:     status,
		Note:       note,
		OccurredAt: time.Now(),
	}
}
