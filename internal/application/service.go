package application

import (
	"context"
	"time"

	"github.com/google/uuid"

	"vektor-test-task/internal/domain"
)

// ShipmentService orchestrates use cases; depends on Repository and clock (testability).
type ShipmentService struct {
	Repo  Repository
	Clock func() time.Time
}

func (svc *ShipmentService) now() time.Time {
	if svc.Clock != nil {
		return svc.Clock()
	}
	return time.Now().UTC()
}

// Now is the clock used for default timestamps (exported for transport layer).
func (svc *ShipmentService) Now() time.Time {
	return svc.now()
}

type CreateShipmentInput struct {
	ReferenceNumber    string
	Origin             string
	Destination        string
	DriverID           string
	UnitID             string
	AmountMinor        int64
	DriverRevenueMinor int64
}

func (svc *ShipmentService) CreateShipment(ctx context.Context, in CreateShipmentInput) (*domain.Shipment, error) {
	now := svc.now()
	s, ev, err := domain.NewShipment(
		in.ReferenceNumber,
		in.Origin,
		in.Destination,
		in.DriverID,
		in.UnitID,
		in.AmountMinor,
		in.DriverRevenueMinor,
		now,
	)
	if err != nil {
		return nil, err
	}
	if err := svc.Repo.CreateShipment(ctx, s, ev); err != nil {
		return nil, err
	}
	return s, nil
}

func (svc *ShipmentService) GetShipment(ctx context.Context, id uuid.UUID) (*domain.Shipment, error) {
	s, err := svc.Repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (svc *ShipmentService) AddStatusEvent(ctx context.Context, shipmentID uuid.UUID, to domain.Status, at time.Time) (*domain.Shipment, domain.StatusEvent, error) {
	s, err := svc.Repo.GetByID(ctx, shipmentID)
	if err != nil {
		return nil, domain.StatusEvent{}, err
	}
	mut := *s
	ev, err := mut.ApplyTransition(to, at)
	if err != nil {
		return nil, domain.StatusEvent{}, err
	}
	if err := svc.Repo.AppendEvent(ctx, &mut, &ev); err != nil {
		return nil, domain.StatusEvent{}, err
	}
	return &mut, ev, nil
}

func (svc *ShipmentService) ListEvents(ctx context.Context, shipmentID uuid.UUID) ([]domain.StatusEvent, error) {
	if _, err := svc.Repo.GetByID(ctx, shipmentID); err != nil {
		return nil, err
	}
	return svc.Repo.ListEvents(ctx, shipmentID)
}
