package domain

// Values line up with protobuf enum (1..5).
type Status int

const (
	StatusPending Status = 1 + iota
	StatusPickedUp
	StatusInTransit
	StatusDelivered
	StatusCancelled
)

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

func IsTerminal(s Status) bool {
	return s == StatusDelivered || s == StatusCancelled
}
