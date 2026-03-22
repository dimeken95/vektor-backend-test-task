package sqlite_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"vektor-test-task/internal/domain"
	"vektor-test-task/internal/infrastructure/sqlite"
)

func dsnInTemp(t *testing.T, name string) string {
	t.Helper()
	return "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), name))
}

func TestRepo_insertAndReadBack(t *testing.T) {
	ctx := context.Background()
	repo, err := sqlite.Open(dsnInTemp(t, "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	now := time.Date(2025, 6, 1, 10, 0, 0, 0, time.UTC)
	s, ev0, err := domain.NewShipment("INT-REF", "O", "D", "dr", "un", 500, 50, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateShipment(ctx, s, ev0); err != nil {
		t.Fatal(err)
	}

	got, err := repo.GetByID(ctx, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ReferenceNumber != "INT-REF" || got.CurrentStatus != domain.StatusPending {
		t.Fatalf("%+v", got)
	}

	ev, err := s.ApplyTransition(domain.StatusPickedUp, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	updated := *s
	if err := repo.AppendEvent(ctx, &updated, &ev); err != nil {
		t.Fatal(err)
	}

	again, err := repo.GetByID(ctx, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.CurrentStatus != domain.StatusPickedUp {
		t.Fatalf("want picked_up, got %v", again.CurrentStatus)
	}

	events, err := repo.ListEvents(ctx, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("len=%d %+v", len(events), events)
	}
	if events[0].Status != domain.StatusPending || events[1].Status != domain.StatusPickedUp {
		t.Fatalf("%+v", events)
	}
}

func TestRepo_uniqueReference(t *testing.T) {
	ctx := context.Background()
	repo, err := sqlite.Open(dsnInTemp(t, "dup.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	now := time.Now().UTC()
	a, evA, err := domain.NewShipment("SAME", "A", "B", "", "", 0, 0, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateShipment(ctx, a, evA); err != nil {
		t.Fatal(err)
	}

	b, evB, err := domain.NewShipment("SAME", "A", "B", "", "", 0, 0, now)
	if err != nil {
		t.Fatal(err)
	}
	err = repo.CreateShipment(ctx, b, evB)
	if !errors.Is(err, domain.ErrReferenceExists) {
		t.Fatalf("got %v", err)
	}
}

func TestRepo_missingRow(t *testing.T) {
	ctx := context.Background()
	repo, err := sqlite.Open(dsnInTemp(t, "nf.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	id := uuid.MustParse("00000000-0000-4000-8000-000000000001")
	_, err = repo.GetByID(ctx, id)
	if !errors.Is(err, domain.ErrShipmentNotFound) {
		t.Fatalf("got %v", err)
	}
}
