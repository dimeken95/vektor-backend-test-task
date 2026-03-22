package domain

import (
	"time"

	"github.com/google/uuid"
)

// Shipment is the aggregate root for tracking.
type Shipment struct {
	ID                 uuid.UUID
	ReferenceNumber    string
	Origin             string
	Destination        string
	CurrentStatus      Status
	DriverID           string
	UnitID             string
	AmountMinor        int64
	DriverRevenueMinor int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// StatusEvent is an append-only log entry for a status change.
type StatusEvent struct {
	ID         int64
	ShipmentID uuid.UUID
	Status     Status
	OccurredAt time.Time
}

// NewShipment creates a shipment in StatusPending and the initial history event.
func NewShipment(
	referenceNumber, origin, destination, driverID, unitID string,
	amountMinor, driverRevenueMinor int64,
	now time.Time,
) (*Shipment, StatusEvent, error) {
	if referenceNumber == "" {
		return nil, StatusEvent{}, ErrInvalidReference
	}
	if origin == "" || destination == "" {
		return nil, StatusEvent{}, ErrInvalidLocation
	}
	if amountMinor < 0 {
		return nil, StatusEvent{}, ErrNegativeAmount
	}
	if driverRevenueMinor < 0 {
		return nil, StatusEvent{}, ErrNegativeRevenue
	}
	id, err := uuid.NewRandom()
	if err != nil {
		return nil, StatusEvent{}, err
	}
	s := &Shipment{
		ID:                 id,
		ReferenceNumber:    referenceNumber,
		Origin:             origin,
		Destination:        destination,
		CurrentStatus:      StatusPending,
		DriverID:           driverID,
		UnitID:             unitID,
		AmountMinor:        amountMinor,
		DriverRevenueMinor: driverRevenueMinor,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	ev := StatusEvent{
		ShipmentID: id,
		Status:     StatusPending,
		OccurredAt: now,
	}
	return s, ev, nil
}

// ApplyTransition validates and applies a new status, returning the event to persist.
func (s *Shipment) ApplyTransition(to Status, at time.Time) (StatusEvent, error) {
	if to == StatusPending {
		return StatusEvent{}, ErrInvalidTransition
	}
	if IsTerminal(s.CurrentStatus) {
		return StatusEvent{}, ErrTerminalShipment
	}
	if s.CurrentStatus == to {
		return StatusEvent{}, ErrDuplicateStatus
	}
	if !CanTransition(s.CurrentStatus, to) {
		return StatusEvent{}, ErrInvalidTransition
	}
	s.CurrentStatus = to
	s.UpdatedAt = at
	return StatusEvent{
		ShipmentID: s.ID,
		Status:     to,
		OccurredAt: at,
	}, nil
}
