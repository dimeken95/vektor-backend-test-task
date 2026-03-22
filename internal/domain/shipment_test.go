package domain

import (
	"testing"
	"time"
)

func fixedTime() time.Time {
	return time.Date(2025, 3, 22, 12, 0, 0, 0, time.UTC)
}

func TestNewShipment(t *testing.T) {
	t.Parallel()
	s, ev, err := NewShipment("REF-1", "A", "B", "d1", "u1", 100, 10, fixedTime())
	if err != nil {
		t.Fatal(err)
	}
	if s.CurrentStatus != StatusPending {
		t.Fatalf("want pending, got %v", s.CurrentStatus)
	}
	if ev.Status != StatusPending || ev.ShipmentID != s.ID {
		t.Fatalf("initial event: %+v", ev)
	}
}

func TestNewShipmentValidation(t *testing.T) {
	t.Parallel()
	_, _, err := NewShipment("", "A", "B", "d", "u", 0, 0, fixedTime())
	if err != ErrInvalidReference {
		t.Fatalf("want ErrInvalidReference, got %v", err)
	}
	_, _, err = NewShipment("R", "", "B", "d", "u", 0, 0, fixedTime())
	if err != ErrInvalidLocation {
		t.Fatalf("want ErrInvalidLocation, got %v", err)
	}
	_, _, err = NewShipment("R", "A", "B", "d", "u", -1, 0, fixedTime())
	if err != ErrNegativeAmount {
		t.Fatalf("want ErrNegativeAmount, got %v", err)
	}
}

func TestValidTransitions(t *testing.T) {
	t.Parallel()
	now := fixedTime()
	s, _, err := NewShipment("R", "O", "D", "d", "u", 0, 0, now)
	if err != nil {
		t.Fatal(err)
	}
	steps := []Status{StatusPickedUp, StatusInTransit, StatusDelivered}
	for _, next := range steps {
		ev, err := s.ApplyTransition(next, now.Add(time.Minute))
		if err != nil {
			t.Fatalf("transition to %v: %v", next, err)
		}
		if ev.Status != next {
			t.Fatalf("event status %v, want %v", ev.Status, next)
		}
		if s.CurrentStatus != next {
			t.Fatalf("current %v, want %v", s.CurrentStatus, next)
		}
	}
}

func TestInvalidTransitions(t *testing.T) {
	t.Parallel()
	now := fixedTime()
	s, _, err := NewShipment("R", "O", "D", "d", "u", 0, 0, now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.ApplyTransition(StatusInTransit, now)
	if err != ErrInvalidTransition {
		t.Fatalf("pending -> in_transit: want ErrInvalidTransition, got %v", err)
	}
	_, err = s.ApplyTransition(StatusPending, now)
	if err != ErrInvalidTransition {
		t.Fatalf("re-apply pending: want ErrInvalidTransition, got %v", err)
	}
	_, err = s.ApplyTransition(StatusPickedUp, now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.ApplyTransition(StatusPickedUp, now)
	if err != ErrDuplicateStatus {
		t.Fatalf("duplicate status: want ErrDuplicateStatus, got %v", err)
	}
}

func TestTerminalNoFurtherTransitions(t *testing.T) {
	t.Parallel()
	now := fixedTime()
	s, _, err := NewShipment("R", "O", "D", "d", "u", 0, 0, now)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = s.ApplyTransition(StatusPickedUp, now)
	_, _ = s.ApplyTransition(StatusInTransit, now)
	_, _ = s.ApplyTransition(StatusDelivered, now)
	_, err = s.ApplyTransition(StatusCancelled, now.Add(time.Hour))
	if err != ErrTerminalShipment {
		t.Fatalf("want ErrTerminalShipment, got %v", err)
	}
}

func TestCancelFromPending(t *testing.T) {
	t.Parallel()
	now := fixedTime()
	s, _, err := NewShipment("R", "O", "D", "d", "u", 0, 0, now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.ApplyTransition(StatusCancelled, now)
	if err != nil {
		t.Fatal(err)
	}
	if s.CurrentStatus != StatusCancelled {
		t.Fatalf("got %v", s.CurrentStatus)
	}
}
