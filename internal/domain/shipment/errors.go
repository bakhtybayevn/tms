package shipment

import "errors"

var (
	// ErrInvalidTransition is returned when a status transition violates the FSM rules.
	ErrInvalidTransition = errors.New("invalid status transition")

	// ErrAlreadyExists is returned when a shipment with the same reference number already exists.
	ErrAlreadyExists = errors.New("shipment already exists")

	// ErrNotFound is returned when a shipment is not found.
	ErrNotFound = errors.New("shipment not found")

	// ErrValidation is returned when input validation fails.
	ErrValidation = errors.New("validation error")
)
