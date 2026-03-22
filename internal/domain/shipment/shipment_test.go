package shipment

import (
	"errors"
	"testing"
)

func newTestShipment(t *testing.T) *Shipment {
	t.Helper()
	s, err := NewShipment(
		"SH-001", "Moscow", "Saint Petersburg",
		"Ivan Ivanov", "+7-999-123-4567", "DL-12345",
		"UNIT-001", "truck",
		1000.0, 700.0,
	)
	if err != nil {
		t.Fatalf("failed to create test shipment: %v", err)
	}
	return s
}

func TestNewShipment_Success(t *testing.T) {
	s := newTestShipment(t)

	if s.ID == "" {
		t.Error("expected non-empty ID")
	}
	if s.ReferenceNumber != "SH-001" {
		t.Errorf("expected reference SH-001, got %s", s.ReferenceNumber)
	}
	if s.CurrentStatus != StatusPending {
		t.Errorf("expected status pending, got %s", s.CurrentStatus)
	}
	if s.Margin.Value() != 300 {
		t.Errorf("expected margin 300, got %v", s.Margin.Value())
	}
	if s.CreatedAt.IsZero() {
		t.Error("expected non-zero created_at")
	}
}

func TestNewShipment_EmptyReferenceNumber(t *testing.T) {
	_, err := NewShipment("", "A", "B", "Driver", "+1", "DL", "U1", "truck", 100, 50)
	if err == nil {
		t.Fatal("expected error for empty reference number")
	}
	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestNewShipment_EmptyOrigin(t *testing.T) {
	_, err := NewShipment("REF", "", "B", "Driver", "+1", "DL", "U1", "truck", 100, 50)
	if err == nil {
		t.Fatal("expected error for empty origin")
	}
	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestNewShipment_EmptyDestination(t *testing.T) {
	_, err := NewShipment("REF", "A", "", "Driver", "+1", "DL", "U1", "truck", 100, 50)
	if err == nil {
		t.Fatal("expected error for empty destination")
	}
}

func TestNewShipment_EmptyDriverName(t *testing.T) {
	_, err := NewShipment("REF", "A", "B", "", "+1", "DL", "U1", "truck", 100, 50)
	if err == nil {
		t.Fatal("expected error for empty driver name")
	}
}

func TestNewShipment_EmptyUnitNumber(t *testing.T) {
	_, err := NewShipment("REF", "A", "B", "Driver", "+1", "DL", "", "truck", 100, 50)
	if err == nil {
		t.Fatal("expected error for empty unit number")
	}
}

func TestNewShipment_InvalidMargin(t *testing.T) {
	_, err := NewShipment("REF", "A", "B", "Driver", "+1", "DL", "U1", "truck", 100, 200)
	if err == nil {
		t.Fatal("expected error when revenue exceeds amount")
	}
	if !errors.Is(err, ErrValidation) {
		t.Errorf("expected ErrValidation, got %v", err)
	}
}

func TestShipment_ApplyStatus_ValidTransition(t *testing.T) {
	s := newTestShipment(t)

	err := s.ApplyStatus(StatusPickedUp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.CurrentStatus != StatusPickedUp {
		t.Errorf("expected picked_up, got %s", s.CurrentStatus)
	}
}

func TestShipment_ApplyStatus_InvalidTransition(t *testing.T) {
	s := newTestShipment(t)

	err := s.ApplyStatus(StatusDelivered)
	if err == nil {
		t.Fatal("expected error for invalid transition pending -> delivered")
	}
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
	if s.CurrentStatus != StatusPending {
		t.Errorf("status should remain pending after failed transition, got %s", s.CurrentStatus)
	}
}

func TestShipment_ApplyStatus_FullLifecycle(t *testing.T) {
	s := newTestShipment(t)

	transitions := []Status{StatusPickedUp, StatusInTransit, StatusDelivered}
	for _, status := range transitions {
		if err := s.ApplyStatus(status); err != nil {
			t.Fatalf("unexpected error transitioning to %s: %v", status, err)
		}
	}
	if s.CurrentStatus != StatusDelivered {
		t.Errorf("expected delivered, got %s", s.CurrentStatus)
	}

	// Cannot transition from delivered
	if err := s.ApplyStatus(StatusPending); err == nil {
		t.Error("expected error transitioning from delivered")
	}
}

func TestShipment_Cancel(t *testing.T) {
	s := newTestShipment(t)

	err := s.Cancel()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.CurrentStatus != StatusCancelled {
		t.Errorf("expected cancelled, got %s", s.CurrentStatus)
	}
}

func TestShipment_Cancel_FromDelivered(t *testing.T) {
	s := newTestShipment(t)
	_ = s.ApplyStatus(StatusPickedUp)
	_ = s.ApplyStatus(StatusInTransit)
	_ = s.ApplyStatus(StatusDelivered)

	err := s.Cancel()
	if err == nil {
		t.Fatal("expected error cancelling delivered shipment")
	}
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got %v", err)
	}
}
