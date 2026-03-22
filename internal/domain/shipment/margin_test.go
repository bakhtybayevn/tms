package shipment

import (
	"math"
	"testing"
)

func TestNewMargin_Valid(t *testing.T) {
	m, err := NewMargin(1000, 700)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.ShipmentAmount != 1000 {
		t.Errorf("expected shipment amount 1000, got %v", m.ShipmentAmount)
	}
	if m.DriverRevenue != 700 {
		t.Errorf("expected driver revenue 700, got %v", m.DriverRevenue)
	}
}

func TestNewMargin_ZeroValues(t *testing.T) {
	m, err := NewMargin(0, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Value() != 0 {
		t.Errorf("expected margin 0, got %v", m.Value())
	}
}

func TestNewMargin_NegativeAmount(t *testing.T) {
	_, err := NewMargin(-100, 50)
	if err == nil {
		t.Fatal("expected error for negative shipment amount")
	}
}

func TestNewMargin_NegativeRevenue(t *testing.T) {
	_, err := NewMargin(100, -50)
	if err == nil {
		t.Fatal("expected error for negative driver revenue")
	}
}

func TestNewMargin_RevenueExceedsAmount(t *testing.T) {
	_, err := NewMargin(100, 200)
	if err == nil {
		t.Fatal("expected error when revenue exceeds amount")
	}
}

func TestMargin_Value(t *testing.T) {
	m, _ := NewMargin(1000, 700)
	if m.Value() != 300 {
		t.Errorf("expected margin value 300, got %v", m.Value())
	}
}

func TestMargin_Percentage(t *testing.T) {
	m, _ := NewMargin(1000, 700)
	expected := 30.0
	if math.Abs(m.Percentage()-expected) > 0.01 {
		t.Errorf("expected margin percentage %v, got %v", expected, m.Percentage())
	}
}

func TestMargin_Percentage_ZeroAmount(t *testing.T) {
	m, _ := NewMargin(0, 0)
	if m.Percentage() != 0 {
		t.Errorf("expected 0%% for zero amount, got %v", m.Percentage())
	}
}
