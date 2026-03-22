package application

import (
	"context"

	"github.com/google/uuid"

	"vektor-test-task/internal/domain"
)

// Repository persists shipments and their status history.
type Repository interface {
	CreateShipment(ctx context.Context, s *domain.Shipment, initial domain.StatusEvent) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Shipment, error)
	AppendEvent(ctx context.Context, s *domain.Shipment, ev *domain.StatusEvent) error
	ListEvents(ctx context.Context, shipmentID uuid.UUID) ([]domain.StatusEvent, error)
}
