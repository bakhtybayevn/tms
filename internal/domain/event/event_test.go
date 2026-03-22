package event

import (
	"testing"

	"github.com/bakhtybayevn/tms/internal/domain/shipment"
)

func TestNewStatusEvent(t *testing.T) {
	e := NewStatusEvent("shipment-123", shipment.StatusPickedUp, "Driver arrived")

	if e.ID == "" {
		t.Error("expected non-empty ID")
	}
	if e.ShipmentID != "shipment-123" {
		t.Errorf("expected shipment ID 'shipment-123', got %s", e.ShipmentID)
	}
	if e.Status != shipment.StatusPickedUp {
		t.Errorf("expected status picked_up, got %s", e.Status)
	}
	if e.Note != "Driver arrived" {
		t.Errorf("expected note 'Driver arrived', got %s", e.Note)
	}
	if e.OccurredAt.IsZero() {
		t.Error("expected non-zero occurred_at")
	}
}

func TestNewStatusEvent_EmptyNote(t *testing.T) {
	e := NewStatusEvent("shipment-456", shipment.StatusPending, "")

	if e.Note != "" {
		t.Errorf("expected empty note, got %s", e.Note)
	}
}
