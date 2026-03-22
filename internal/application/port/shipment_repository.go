package port

import (
	"context"

	"github.com/bakhtybayevn/tms/internal/domain/shipment"
)

// ShipmentRepository defines the persistence contract for shipments.
type ShipmentRepository interface {
	Create(ctx context.Context, s *shipment.Shipment) error
	GetByID(ctx context.Context, id string) (*shipment.Shipment, error)
	GetByReferenceNumber(ctx context.Context, ref string) (*shipment.Shipment, error)
	Update(ctx context.Context, s *shipment.Shipment) error
	List(ctx context.Context, pageSize int, cursor string) ([]*shipment.Shipment, string, error)
}
