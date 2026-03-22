package domain

import "testing"

func TestCanTransition_matrix(t *testing.T) {
	tab := []struct {
		from, to Status
		ok       bool
	}{
		{StatusPending, StatusPickedUp, true},
		{StatusPending, StatusCancelled, true},
		{StatusPending, StatusInTransit, false},
		{StatusPickedUp, StatusInTransit, true},
		{StatusPickedUp, StatusDelivered, false},
		{StatusInTransit, StatusDelivered, true},
		{StatusDelivered, StatusCancelled, false},
		{StatusCancelled, StatusPickedUp, false},
		{StatusPending, StatusPending, false},
	}
	for _, row := range tab {
		if got := CanTransition(row.from, row.to); got != row.ok {
			t.Errorf("%v -> %v: got %v want %v", row.from, row.to, got, row.ok)
		}
	}
}

func TestIsTerminal(t *testing.T) {
	for _, s := range []Status{StatusDelivered, StatusCancelled} {
		if !IsTerminal(s) {
			t.Errorf("%v should be terminal", s)
		}
	}
	if IsTerminal(StatusPending) {
		t.Error("pending is not terminal")
	}
}
