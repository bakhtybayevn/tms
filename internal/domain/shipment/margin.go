package shipment

import (
	"errors"
	"math"
)

// Margin is a value object representing the financial margin of a shipment.
// It encapsulates the business rule: margin = shipment_amount - driver_revenue.
type Margin struct {
	ShipmentAmount float64
	DriverRevenue  float64
}

// NewMargin creates a validated Margin value object.
// Validates that both values are non-negative and that revenue does not exceed the shipment amount.
func NewMargin(shipmentAmount, driverRevenue float64) (Margin, error) {
	if shipmentAmount < 0 {
		return Margin{}, errors.New("shipment amount must be non-negative")
	}
	if driverRevenue < 0 {
		return Margin{}, errors.New("driver revenue must be non-negative")
	}
	if driverRevenue > shipmentAmount {
		return Margin{}, errors.New("driver revenue cannot exceed shipment amount")
	}
	return Margin{
		ShipmentAmount: shipmentAmount,
		DriverRevenue:  driverRevenue,
	}, nil
}

// Value returns the absolute margin (shipment_amount - driver_revenue).
func (m Margin) Value() float64 {
	return m.ShipmentAmount - m.DriverRevenue
}

// Percentage returns the margin as a percentage of the shipment amount.
// Returns 0 if the shipment amount is zero.
func (m Margin) Percentage() float64 {
	if m.ShipmentAmount == 0 {
		return 0
	}
	return math.Round((m.Value()/m.ShipmentAmount)*10000) / 100
}
