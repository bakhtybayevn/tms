package port

import (
	"context"

	"github.com/bakhtybayevn/tms/internal/domain/event"
)

// EventPublisher defines the contract for publishing shipment events
// to an external event bus (e.g., Kafka) for downstream consumers.
type EventPublisher interface {
	PublishStatusChanged(ctx context.Context, event *event.StatusEvent) error
}
