package shipment

import (
	"testing"
)

func TestCanTransition_ValidTransitions(t *testing.T) {
	tests := []struct {
		from Status
		to   Status
	}{
		{StatusPending, StatusPickedUp},
		{StatusPending, StatusCancelled},
		{StatusPickedUp, StatusInTransit},
		{StatusPickedUp, StatusCancelled},
		{StatusInTransit, StatusDelivered},
		{StatusInTransit, StatusCancelled},
	}

	for _, tt := range tests {
		t.Run(tt.from.String()+"->"+tt.to.String(), func(t *testing.T) {
			if !CanTransition(tt.from, tt.to) {
				t.Errorf("expected transition from %s to %s to be valid", tt.from, tt.to)
			}
		})
	}
}

func TestCanTransition_InvalidTransitions(t *testing.T) {
	tests := []struct {
		from Status
		to   Status
	}{
		{StatusPending, StatusInTransit},
		{StatusPending, StatusDelivered},
		{StatusPickedUp, StatusPending},
		{StatusPickedUp, StatusDelivered},
		{StatusInTransit, StatusPending},
		{StatusInTransit, StatusPickedUp},
		{StatusDelivered, StatusPending},
		{StatusDelivered, StatusPickedUp},
		{StatusDelivered, StatusInTransit},
		{StatusDelivered, StatusCancelled},
		{StatusCancelled, StatusPending},
		{StatusCancelled, StatusPickedUp},
		{StatusCancelled, StatusInTransit},
		{StatusCancelled, StatusDelivered},
	}

	for _, tt := range tests {
		t.Run(tt.from.String()+"->"+tt.to.String(), func(t *testing.T) {
			if CanTransition(tt.from, tt.to) {
				t.Errorf("expected transition from %s to %s to be invalid", tt.from, tt.to)
			}
		})
	}
}

func TestStatus_IsTerminal(t *testing.T) {
	if StatusPending.IsTerminal() {
		t.Error("pending should not be terminal")
	}
	if StatusPickedUp.IsTerminal() {
		t.Error("picked_up should not be terminal")
	}
	if StatusInTransit.IsTerminal() {
		t.Error("in_transit should not be terminal")
	}
	if !StatusDelivered.IsTerminal() {
		t.Error("delivered should be terminal")
	}
	if !StatusCancelled.IsTerminal() {
		t.Error("cancelled should be terminal")
	}
}

func TestStatus_String(t *testing.T) {
	tests := []struct {
		status   Status
		expected string
	}{
		{StatusPending, "pending"},
		{StatusPickedUp, "picked_up"},
		{StatusInTransit, "in_transit"},
		{StatusDelivered, "delivered"},
		{StatusCancelled, "cancelled"},
	}

	for _, tt := range tests {
		if tt.status.String() != tt.expected {
			t.Errorf("expected %q, got %q", tt.expected, tt.status.String())
		}
	}
}

func TestStatusFromString(t *testing.T) {
	tests := []struct {
		input    string
		expected Status
		wantErr  bool
	}{
		{"pending", StatusPending, false},
		{"picked_up", StatusPickedUp, false},
		{"in_transit", StatusInTransit, false},
		{"delivered", StatusDelivered, false},
		{"cancelled", StatusCancelled, false},
		{"invalid", 0, true},
		{"", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := StatusFromString(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("StatusFromString(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if got != tt.expected {
				t.Errorf("StatusFromString(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}
