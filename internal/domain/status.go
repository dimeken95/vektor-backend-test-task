package domain

// Status is the shipment lifecycle state (values match proto enum 1..5, excluding UNSPECIFIED).
type Status int

const (
	StatusPending Status = 1 + iota
	StatusPickedUp
	StatusInTransit
	StatusDelivered
	StatusCancelled
)

// CanTransition reports whether moving from -> to is allowed.
func CanTransition(from, to Status) bool {
	if from == to {
		return false
	}
	switch from {
	case StatusPending:
		return to == StatusPickedUp || to == StatusCancelled
	case StatusPickedUp:
		return to == StatusInTransit || to == StatusCancelled
	case StatusInTransit:
		return to == StatusDelivered || to == StatusCancelled
	case StatusDelivered, StatusCancelled:
		return false
	default:
		return false
	}
}

// IsTerminal is true when no further transitions are allowed.
func IsTerminal(s Status) bool {
	return s == StatusDelivered || s == StatusCancelled
}
