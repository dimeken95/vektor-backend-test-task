package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"vektor-test-task/internal/domain"
)

type fakeRepo struct {
	shipments map[uuid.UUID]*domain.Shipment
	events    map[uuid.UUID][]domain.StatusEvent
	byRef     map[string]uuid.UUID
	nextEvID  int64
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		shipments: make(map[uuid.UUID]*domain.Shipment),
		events:    make(map[uuid.UUID][]domain.StatusEvent),
		byRef:     make(map[string]uuid.UUID),
	}
}

func (f *fakeRepo) CreateShipment(ctx context.Context, s *domain.Shipment, initial domain.StatusEvent) error {
	if _, ok := f.byRef[s.ReferenceNumber]; ok {
		return domain.ErrReferenceExists
	}
	cp := *s
	f.shipments[s.ID] = &cp
	f.byRef[s.ReferenceNumber] = s.ID
	f.nextEvID++
	ev := initial
	ev.ID = f.nextEvID
	f.events[s.ID] = append(f.events[s.ID], ev)
	return nil
}

func (f *fakeRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Shipment, error) {
	s, ok := f.shipments[id]
	if !ok {
		return nil, domain.ErrShipmentNotFound
	}
	cp := *s
	return &cp, nil
}

func (f *fakeRepo) AppendEvent(ctx context.Context, s *domain.Shipment, ev *domain.StatusEvent) error {
	if _, ok := f.shipments[s.ID]; !ok {
		return domain.ErrShipmentNotFound
	}
	f.nextEvID++
	ev.ID = f.nextEvID
	cp := *s
	f.shipments[s.ID] = &cp
	f.events[s.ID] = append(f.events[s.ID], *ev)
	return nil
}

func (f *fakeRepo) ListEvents(ctx context.Context, shipmentID uuid.UUID) ([]domain.StatusEvent, error) {
	if _, ok := f.shipments[shipmentID]; !ok {
		return nil, domain.ErrShipmentNotFound
	}
	return append([]domain.StatusEvent(nil), f.events[shipmentID]...), nil
}

func TestShipmentService_CreateAndGet(t *testing.T) {
	t.Parallel()
	clock := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	svc := &ShipmentService{
		Repo:  newFakeRepo(),
		Clock: func() time.Time { return clock },
	}
	ctx := context.Background()
	s, err := svc.CreateShipment(ctx, CreateShipmentInput{
		ReferenceNumber: "R1", Origin: "A", Destination: "B",
		DriverID: "d", UnitID: "u", AmountMinor: 1, DriverRevenueMinor: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetShipment(ctx, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ReferenceNumber != "R1" || got.CurrentStatus != domain.StatusPending {
		t.Fatalf("%+v", got)
	}
}

func TestShipmentService_DuplicateReference(t *testing.T) {
	t.Parallel()
	svc := &ShipmentService{Repo: newFakeRepo(), Clock: func() time.Time { return time.Now().UTC() }}
	ctx := context.Background()
	in := CreateShipmentInput{ReferenceNumber: "R", Origin: "A", Destination: "B"}
	_, err := svc.CreateShipment(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.CreateShipment(ctx, in)
	if !errors.Is(err, domain.ErrReferenceExists) {
		t.Fatalf("want ErrReferenceExists, got %v", err)
	}
}

func TestShipmentService_AddStatusEvent_InvalidTransition(t *testing.T) {
	t.Parallel()
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	svc := &ShipmentService{Repo: newFakeRepo(), Clock: func() time.Time { return now }}
	ctx := context.Background()
	s, err := svc.CreateShipment(ctx, CreateShipmentInput{
		ReferenceNumber: "R", Origin: "A", Destination: "B",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = svc.AddStatusEvent(ctx, s.ID, domain.StatusDelivered, now)
	if !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("want ErrInvalidTransition, got %v", err)
	}
}

func TestShipmentService_ListEvents_Order(t *testing.T) {
	t.Parallel()
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	svc := &ShipmentService{Repo: newFakeRepo(), Clock: func() time.Time { return now }}
	ctx := context.Background()
	s, err := svc.CreateShipment(ctx, CreateShipmentInput{
		ReferenceNumber: "R", Origin: "A", Destination: "B",
	})
	if err != nil {
		t.Fatal(err)
	}
	t1 := now.Add(time.Minute)
	_, _, err = svc.AddStatusEvent(ctx, s.ID, domain.StatusPickedUp, t1)
	if err != nil {
		t.Fatal(err)
	}
	evs, err := svc.ListEvents(ctx, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 2 {
		t.Fatalf("len %d", len(evs))
	}
	if evs[0].Status != domain.StatusPending || evs[1].Status != domain.StatusPickedUp {
		t.Fatalf("%+v", evs)
	}
}
