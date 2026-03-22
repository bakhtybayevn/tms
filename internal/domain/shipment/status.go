package shipment

import "fmt"

// Status represents the lifecycle stage of a shipment.
type Status int

const (
	StatusPending   Status = 1
	StatusPickedUp  Status = 2
	StatusInTransit Status = 3
	StatusDelivered Status = 4
	StatusCancelled Status = 5
)

// validTransitions defines the allowed status transitions in the shipment lifecycle.
// Delivered and Cancelled are terminal states — no transitions out.
var validTransitions = map[Status][]Status{
	StatusPending:   {StatusPickedUp, StatusCancelled},
	StatusPickedUp:  {StatusInTransit, StatusCancelled},
	StatusInTransit: {StatusDelivered, StatusCancelled},
	StatusDelivered: {},
	StatusCancelled: {},
}

// CanTransition checks whether a transition from one status to another is valid.
func CanTransition(from, to Status) bool {
	allowed, ok := validTransitions[from]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == to {
			return true
		}
	}
	return false
}

// IsTerminal returns true if the status is a terminal state (no further transitions).
func (s Status) IsTerminal() bool {
	transitions, ok := validTransitions[s]
	return ok && len(transitions) == 0
}

// String returns the human-readable name of the status.
func (s Status) String() string {
	switch s {
	case StatusPending:
		return "pending"
	case StatusPickedUp:
		return "picked_up"
	case StatusInTransit:
		return "in_transit"
	case StatusDelivered:
		return "delivered"
	case StatusCancelled:
		return "cancelled"
	default:
		return fmt.Sprintf("unknown(%d)", int(s))
	}
}

// StatusFromString parses a status string into a Status value.
func StatusFromString(s string) (Status, error) {
	switch s {
	case "pending":
		return StatusPending, nil
	case "picked_up":
		return StatusPickedUp, nil
	case "in_transit":
		return StatusInTransit, nil
	case "delivered":
		return StatusDelivered, nil
	case "cancelled":
		return StatusCancelled, nil
	default:
		return 0, fmt.Errorf("unknown status: %q", s)
	}
}
