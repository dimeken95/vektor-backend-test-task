package domain

import "errors"

var (
	ErrInvalidReference   = errors.New("reference number is required")
	ErrInvalidLocation    = errors.New("origin and destination are required")
	ErrInvalidTransition  = errors.New("invalid shipment status transition")
	ErrDuplicateStatus    = errors.New("shipment already has this status")
	ErrShipmentNotFound   = errors.New("shipment not found")
	ErrReferenceExists    = errors.New("reference number already exists")
	ErrInvalidStatus      = errors.New("invalid or unspecified status")
	ErrTerminalShipment   = errors.New("shipment is in a terminal state")
	ErrNegativeAmount     = errors.New("amount must be non-negative")
	ErrNegativeRevenue    = errors.New("driver revenue must be non-negative")
)
