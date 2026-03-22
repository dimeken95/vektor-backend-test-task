package domain

import (
	"testing"
	"time"
)

func tMarch() time.Time {
	return time.Date(2025, 3, 22, 12, 0, 0, 0, time.UTC)
}

func TestNewShipment_ok(t *testing.T) {
	s, ev, err := NewShipment("REF-1", "A", "B", "d1", "u1", 100, 10, tMarch())
	if err != nil {
		t.Fatal(err)
	}
	if s.CurrentStatus != StatusPending {
		t.Fatalf("got status %v", s.CurrentStatus)
	}
	if ev.Status != StatusPending || ev.ShipmentID != s.ID {
		t.Fatalf("bad first event: %+v", ev)
	}
}

func TestNewShipment_badInput(t *testing.T) {
	_, _, err := NewShipment("", "A", "B", "d", "u", 0, 0, tMarch())
	if err != ErrInvalidReference {
		t.Fatalf("got %v", err)
	}
	_, _, err = NewShipment("R", "", "B", "d", "u", 0, 0, tMarch())
	if err != ErrInvalidLocation {
		t.Fatalf("got %v", err)
	}
	_, _, err = NewShipment("R", "A", "B", "d", "u", -1, 0, tMarch())
	if err != ErrNegativeAmount {
		t.Fatalf("got %v", err)
	}
}

func TestTransitions_happyPath(t *testing.T) {
	now := tMarch()
	s, _, err := NewShipment("R", "O", "D", "d", "u", 0, 0, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, next := range []Status{StatusPickedUp, StatusInTransit, StatusDelivered} {
		ev, err := s.ApplyTransition(next, now.Add(time.Minute))
		if err != nil {
			t.Fatalf("%v -> %v: %v", s.CurrentStatus, next, err)
		}
		if ev.Status != next || s.CurrentStatus != next {
			t.Fatalf("after %v: shipment=%v event=%v", next, s.CurrentStatus, ev.Status)
		}
	}
}

func TestTransitions_rejectsNonsense(t *testing.T) {
	now := tMarch()
	s, _, err := NewShipment("R", "O", "D", "d", "u", 0, 0, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyTransition(StatusInTransit, now); err != ErrInvalidTransition {
		t.Fatalf("pending->in_transit: %v", err)
	}
	if _, err := s.ApplyTransition(StatusPending, now); err != ErrInvalidTransition {
		t.Fatalf("back to pending: %v", err)
	}
	if _, err := s.ApplyTransition(StatusPickedUp, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyTransition(StatusPickedUp, now); err != ErrDuplicateStatus {
		t.Fatalf("duplicate: %v", err)
	}
}

func TestTransitions_terminalLocked(t *testing.T) {
	now := tMarch()
	s, _, err := NewShipment("R", "O", "D", "d", "u", 0, 0, now)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = s.ApplyTransition(StatusPickedUp, now)
	_, _ = s.ApplyTransition(StatusInTransit, now)
	_, _ = s.ApplyTransition(StatusDelivered, now)
	if _, err := s.ApplyTransition(StatusCancelled, now.Add(time.Hour)); err != ErrTerminalShipment {
		t.Fatalf("want terminal lock, got %v", err)
	}
}

func TestTransitions_cancelFromPending(t *testing.T) {
	now := tMarch()
	s, _, err := NewShipment("R", "O", "D", "d", "u", 0, 0, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyTransition(StatusCancelled, now); err != nil {
		t.Fatal(err)
	}
	if s.CurrentStatus != StatusCancelled {
		t.Fatalf("got %v", s.CurrentStatus)
	}
}
