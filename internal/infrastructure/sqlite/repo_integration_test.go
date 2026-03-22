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

func TestRepository_createShipment_roundTripAndEvents(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dsn := "file:" + filepath.ToSlash(filepath.Join(dir, "integration.db"))
	repo, err := sqlite.Open(dsn)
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
		t.Fatalf("got %+v", got)
	}

	t2 := now.Add(time.Hour)
	ev, err := s.ApplyTransition(domain.StatusPickedUp, t2)
	if err != nil {
		t.Fatal(err)
	}
	mut := *s
	if err := repo.AppendEvent(ctx, &mut, &ev); err != nil {
		t.Fatal(err)
	}

	again, err := repo.GetByID(ctx, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again.CurrentStatus != domain.StatusPickedUp {
		t.Fatalf("status %v", again.CurrentStatus)
	}

	events, err := repo.ListEvents(ctx, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("events: %+v", events)
	}
	if events[0].Status != domain.StatusPending || events[1].Status != domain.StatusPickedUp {
		t.Fatalf("order/status: %+v", events)
	}
}

func TestRepository_duplicateReference(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dsn := "file:" + filepath.ToSlash(filepath.Join(dir, "dup.db"))
	repo, err := sqlite.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	now := time.Now().UTC()
	s1, ev1, err := domain.NewShipment("SAME", "A", "B", "", "", 0, 0, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateShipment(ctx, s1, ev1); err != nil {
		t.Fatal(err)
	}

	s2, ev2, err := domain.NewShipment("SAME", "A", "B", "", "", 0, 0, now)
	if err != nil {
		t.Fatal(err)
	}
	err = repo.CreateShipment(ctx, s2, ev2)
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, domain.ErrReferenceExists) {
		t.Fatalf("want ErrReferenceExists, got %v", err)
	}
}

func TestRepository_notFound(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dsn := "file:" + filepath.ToSlash(filepath.Join(dir, "nf.db"))
	repo, err := sqlite.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	_, err = repo.GetByID(ctx, uuid.MustParse("00000000-0000-4000-8000-000000000001"))
	if !errors.Is(err, domain.ErrShipmentNotFound) {
		t.Fatalf("got %v", err)
	}
}
