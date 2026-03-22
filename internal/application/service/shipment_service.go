package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/bakhtybayevn/tms/internal/application/port"
	"github.com/bakhtybayevn/tms/internal/domain/event"
	"github.com/bakhtybayevn/tms/internal/domain/shipment"
)

// CreateParams holds the parameters for creating a new shipment.
type CreateParams struct {
	ReferenceNumber string
	Origin          string
	Destination     string
	DriverName      string
	DriverPhone     string
	DriverLicense   string
	UnitNumber      string
	UnitType        string
	ShipmentAmount  float64
	DriverRevenue   float64
}

// ShipmentService implements the application use-cases for shipment management.
type ShipmentService struct {
	shipmentRepo port.ShipmentRepository
	eventRepo    port.EventRepository
	publisher    port.EventPublisher
	cache        *ShipmentCache
	logger       *slog.Logger
}

// NewShipmentService creates a new ShipmentService with the given dependencies.
func NewShipmentService(
	shipmentRepo port.ShipmentRepository,
	eventRepo port.EventRepository,
	publisher port.EventPublisher,
	logger *slog.Logger,
	cacheTTL time.Duration,
) *ShipmentService {
	return &ShipmentService{
		shipmentRepo: shipmentRepo,
		eventRepo:    eventRepo,
		publisher:    publisher,
		cache:        NewShipmentCache(cacheTTL),
		logger:       logger,
	}
}

// CreateShipment creates a new shipment with initial status PENDING.
func (s *ShipmentService) CreateShipment(ctx context.Context, params CreateParams) (*shipment.Shipment, error) {
	existing, err := s.shipmentRepo.GetByReferenceNumber(ctx, params.ReferenceNumber)
	if err != nil {
		return nil, fmt.Errorf("checking duplicate reference: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("%w: reference number %q", shipment.ErrAlreadyExists, params.ReferenceNumber)
	}

	entity, err := shipment.NewShipment(
		params.ReferenceNumber, params.Origin, params.Destination,
		params.DriverName, params.DriverPhone, params.DriverLicense,
		params.UnitNumber, params.UnitType,
		params.ShipmentAmount, params.DriverRevenue,
	)
	if err != nil {
		return nil, err
	}

	if err := s.shipmentRepo.Create(ctx, entity); err != nil {
		return nil, fmt.Errorf("creating shipment: %w", err)
	}

	initialEvent := event.NewStatusEvent(entity.ID, shipment.StatusPending, "Shipment created")
	if err := s.eventRepo.Create(ctx, initialEvent); err != nil {
		return nil, fmt.Errorf("creating initial event: %w", err)
	}

	if err := s.publisher.PublishStatusChanged(ctx, initialEvent); err != nil {
		s.logger.Warn("failed to publish initial event", "error", err, "shipment_id", entity.ID)
	}

	s.cache.Set(entity)
	s.logger.Info("shipment created", "id", entity.ID, "reference", entity.ReferenceNumber)
	return entity, nil
}

// GetShipment retrieves a shipment by its ID. Uses in-memory cache for hot reads.
func (s *ShipmentService) GetShipment(ctx context.Context, id string) (*shipment.Shipment, error) {
	if cached := s.cache.Get(id); cached != nil {
		return cached, nil
	}

	entity, err := s.shipmentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("getting shipment: %w", err)
	}
	if entity == nil {
		return nil, shipment.ErrNotFound
	}

	s.cache.Set(entity)
	return entity, nil
}

// ListShipments returns a paginated list of shipments.
func (s *ShipmentService) ListShipments(ctx context.Context, pageSize int, cursor string) ([]*shipment.Shipment, string, error) {
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return s.shipmentRepo.List(ctx, pageSize, cursor)
}

// AddShipmentEvent records a status change event for a shipment.
func (s *ShipmentService) AddShipmentEvent(ctx context.Context, shipmentID string, newStatus shipment.Status, note string) (*event.StatusEvent, error) {
	entity, err := s.shipmentRepo.GetByID(ctx, shipmentID)
	if err != nil {
		return nil, fmt.Errorf("getting shipment: %w", err)
	}
	if entity == nil {
		return nil, shipment.ErrNotFound
	}

	if err := entity.ApplyStatus(newStatus); err != nil {
		return nil, err
	}

	statusEvent := event.NewStatusEvent(shipmentID, newStatus, note)
	if err := s.eventRepo.Create(ctx, statusEvent); err != nil {
		return nil, fmt.Errorf("creating event: %w", err)
	}

	if err := s.shipmentRepo.Update(ctx, entity); err != nil {
		return nil, fmt.Errorf("updating shipment: %w", err)
	}

	if err := s.publisher.PublishStatusChanged(ctx, statusEvent); err != nil {
		s.logger.Warn("failed to publish status event", "error", err, "shipment_id", shipmentID)
	}

	s.cache.Invalidate(shipmentID)
	s.logger.Info("shipment status changed", "shipment_id", shipmentID, "new_status", newStatus.String())
	return statusEvent, nil
}

// GetShipmentEvents retrieves the status change history of a shipment.
func (s *ShipmentService) GetShipmentEvents(ctx context.Context, shipmentID string) ([]*event.StatusEvent, error) {
	entity, err := s.shipmentRepo.GetByID(ctx, shipmentID)
	if err != nil {
		return nil, fmt.Errorf("getting shipment: %w", err)
	}
	if entity == nil {
		return nil, shipment.ErrNotFound
	}

	events, err := s.eventRepo.ListByShipmentID(ctx, shipmentID)
	if err != nil {
		return nil, fmt.Errorf("listing events: %w", err)
	}
	return events, nil
}

// CancelShipment cancels a shipment with a reason.
func (s *ShipmentService) CancelShipment(ctx context.Context, id string, reason string) (*shipment.Shipment, error) {
	entity, err := s.shipmentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("getting shipment: %w", err)
	}
	if entity == nil {
		return nil, shipment.ErrNotFound
	}

	if err := entity.Cancel(); err != nil {
		return nil, err
	}

	cancelEvent := event.NewStatusEvent(id, shipment.StatusCancelled, reason)
	if err := s.eventRepo.Create(ctx, cancelEvent); err != nil {
		return nil, fmt.Errorf("creating cancel event: %w", err)
	}

	if err := s.shipmentRepo.Update(ctx, entity); err != nil {
		return nil, fmt.Errorf("updating shipment: %w", err)
	}

	if err := s.publisher.PublishStatusChanged(ctx, cancelEvent); err != nil {
		s.logger.Warn("failed to publish cancel event", "error", err, "shipment_id", id)
	}

	s.cache.Invalidate(id)
	s.logger.Info("shipment cancelled", "id", id, "reason", reason)
	return entity, nil
}
