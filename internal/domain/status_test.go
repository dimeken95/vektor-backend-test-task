package domain

import "testing"

func TestCanTransition(t *testing.T) {
	t.Parallel()
	cases := []struct {
		from, to Status
		want     bool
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
	for _, tc := range cases {
		if got := CanTransition(tc.from, tc.to); got != tc.want {
			t.Errorf("CanTransition(%v,%v) = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestIsTerminal(t *testing.T) {
	t.Parallel()
	if !IsTerminal(StatusDelivered) || !IsTerminal(StatusCancelled) {
		t.Fatal("delivered/cancelled should be terminal")
	}
	if IsTerminal(StatusPending) || IsTerminal(StatusInTransit) {
		t.Fatal("non-terminal misclassified")
	}
}
