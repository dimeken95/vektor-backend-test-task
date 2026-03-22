package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"vektor-test-task/internal/domain"
)

// stubStore is just maps; enough for exercising the service.
type stubStore struct {
	byID  map[uuid.UUID]*domain.Shipment
	byRef map[string]uuid.UUID
	ev    map[uuid.UUID][]domain.StatusEvent
	seq   int64
}

func newStub() *stubStore {
	return &stubStore{
		byID:  make(map[uuid.UUID]*domain.Shipment),
		byRef: make(map[string]uuid.UUID),
		ev:    make(map[uuid.UUID][]domain.StatusEvent),
	}
}

func (m *stubStore) CreateShipment(ctx context.Context, s *domain.Shipment, initial domain.StatusEvent) error {
	if _, exists := m.byRef[s.ReferenceNumber]; exists {
		return domain.ErrReferenceExists
	}
	cl := *s
	m.byID[s.ID] = &cl
	m.byRef[s.ReferenceNumber] = s.ID
	m.seq++
	initial.ID = m.seq
	m.ev[s.ID] = append(m.ev[s.ID], initial)
	return nil
}

func (m *stubStore) GetByID(ctx context.Context, id uuid.UUID) (*domain.Shipment, error) {
	s, ok := m.byID[id]
	if !ok {
		return nil, domain.ErrShipmentNotFound
	}
	cl := *s
	return &cl, nil
}

func (m *stubStore) AppendEvent(ctx context.Context, s *domain.Shipment, ev *domain.StatusEvent) error {
	if _, ok := m.byID[s.ID]; !ok {
		return domain.ErrShipmentNotFound
	}
	m.seq++
	ev.ID = m.seq
	cl := *s
	m.byID[s.ID] = &cl
	m.ev[s.ID] = append(m.ev[s.ID], *ev)
	return nil
}

func (m *stubStore) ListEvents(ctx context.Context, shipmentID uuid.UUID) ([]domain.StatusEvent, error) {
	if _, ok := m.byID[shipmentID]; !ok {
		return nil, domain.ErrShipmentNotFound
	}
	return append([]domain.StatusEvent(nil), m.ev[shipmentID]...), nil
}

func TestService_createThenGet(t *testing.T) {
	frozen := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	svc := &ShipmentService{
		Repo:  newStub(),
		Clock: func() time.Time { return frozen },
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

func TestService_duplicateRef(t *testing.T) {
	svc := &ShipmentService{Repo: newStub(), Clock: func() time.Time { return time.Now().UTC() }}
	ctx := context.Background()
	in := CreateShipmentInput{ReferenceNumber: "R", Origin: "A", Destination: "B"}
	if _, err := svc.CreateShipment(ctx, in); err != nil {
		t.Fatal(err)
	}
	_, err := svc.CreateShipment(ctx, in)
	if !errors.Is(err, domain.ErrReferenceExists) {
		t.Fatalf("got %v", err)
	}
}

func TestService_badStatusJump(t *testing.T) {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	svc := &ShipmentService{Repo: newStub(), Clock: func() time.Time { return now }}
	ctx := context.Background()
	s, err := svc.CreateShipment(ctx, CreateShipmentInput{ReferenceNumber: "R", Origin: "A", Destination: "B"})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = svc.AddStatusEvent(ctx, s.ID, domain.StatusDelivered, now)
	if !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("got %v", err)
	}
}

func TestService_eventOrder(t *testing.T) {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	svc := &ShipmentService{Repo: newStub(), Clock: func() time.Time { return now }}
	ctx := context.Background()
	s, err := svc.CreateShipment(ctx, CreateShipmentInput{ReferenceNumber: "R", Origin: "A", Destination: "B"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.AddStatusEvent(ctx, s.ID, domain.StatusPickedUp, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	evs, err := svc.ListEvents(ctx, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 2 || evs[0].Status != domain.StatusPending || evs[1].Status != domain.StatusPickedUp {
		t.Fatalf("%+v", evs)
	}
}
