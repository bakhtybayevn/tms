package shipment

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Shipment is the aggregate root entity representing a logistics shipment.
type Shipment struct {
	ID              string
	ReferenceNumber string
	Origin          string
	Destination     string
	CurrentStatus   Status
	DriverName      string
	DriverPhone     string
	DriverLicense   string
	UnitNumber      string
	UnitType        string
	Margin          Margin
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// NewShipment creates a new Shipment with validated fields and initial status PENDING.
func NewShipment(
	referenceNumber, origin, destination string,
	driverName, driverPhone, driverLicense string,
	unitNumber, unitType string,
	shipmentAmount, driverRevenue float64,
) (*Shipment, error) {
	if referenceNumber == "" {
		return nil, fmt.Errorf("%w: reference number is required", ErrValidation)
	}
	if origin == "" {
		return nil, fmt.Errorf("%w: origin is required", ErrValidation)
	}
	if destination == "" {
		return nil, fmt.Errorf("%w: destination is required", ErrValidation)
	}
	if driverName == "" {
		return nil, fmt.Errorf("%w: driver name is required", ErrValidation)
	}
	if unitNumber == "" {
		return nil, fmt.Errorf("%w: unit number is required", ErrValidation)
	}

	margin, err := NewMargin(shipmentAmount, driverRevenue)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrValidation, err.Error())
	}

	now := time.Now()
	return &Shipment{
		ID:              uuid.New().String(),
		ReferenceNumber: referenceNumber,
		Origin:          origin,
		Destination:     destination,
		CurrentStatus:   StatusPending,
		DriverName:      driverName,
		DriverPhone:     driverPhone,
		DriverLicense:   driverLicense,
		UnitNumber:      unitNumber,
		UnitType:        unitType,
		Margin:          margin,
		CreatedAt:       now,
		UpdatedAt:       now,
	}, nil
}

// ApplyStatus validates and applies a new status to the shipment.
// Returns ErrInvalidTransition if the transition is not allowed by the FSM.
func (s *Shipment) ApplyStatus(newStatus Status) error {
	if !CanTransition(s.CurrentStatus, newStatus) {
		return fmt.Errorf("%w: cannot transition from %s to %s",
			ErrInvalidTransition, s.CurrentStatus, newStatus)
	}
	s.CurrentStatus = newStatus
	s.UpdatedAt = time.Now()
	return nil
}

// Cancel is a convenience method to cancel the shipment.
func (s *Shipment) Cancel() error {
	return s.ApplyStatus(StatusCancelled)
}
