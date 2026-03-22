package publisher

import (
	"context"
	"log/slog"

	"github.com/bakhtybayevn/tms/internal/domain/event"
)

// NoopPublisher is a no-op implementation of port.EventPublisher.
// In production, this would be replaced with a Kafka publisher.
type NoopPublisher struct {
	logger *slog.Logger
}

// NewNoopPublisher creates a new NoopPublisher.
func NewNoopPublisher(logger *slog.Logger) *NoopPublisher {
	return &NoopPublisher{logger: logger}
}

// PublishStatusChanged logs the event but does not publish it anywhere.
func (p *NoopPublisher) PublishStatusChanged(_ context.Context, e *event.StatusEvent) error {
	p.logger.Debug("event published (noop)",
		"event_id", e.ID,
		"shipment_id", e.ShipmentID,
		"status", e.Status.String(),
	)
	return nil
}
