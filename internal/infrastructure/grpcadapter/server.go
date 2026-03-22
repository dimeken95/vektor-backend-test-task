package grpcadapter

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	shipmentv1 "vektor-test-task/api/shipment/v1"
	"vektor-test-task/internal/application"
	"vektor-test-task/internal/domain"
)

// Server implements shipment gRPC API; transport-only mapping and status codes.
type Server struct {
	shipmentv1.UnimplementedShipmentServiceServer
	svc *application.ShipmentService
}

func NewServer(svc *application.ShipmentService) *Server {
	return &Server{svc: svc}
}

func (s *Server) CreateShipment(ctx context.Context, req *shipmentv1.CreateShipmentRequest) (*shipmentv1.CreateShipmentResponse, error) {
	if req.GetReferenceNumber() == "" {
		return nil, status.Error(codes.InvalidArgument, "reference_number is required")
	}
	sh, err := s.svc.CreateShipment(ctx, application.CreateShipmentInput{
		ReferenceNumber:    req.GetReferenceNumber(),
		Origin:             req.GetOrigin(),
		Destination:        req.GetDestination(),
		DriverID:           req.GetDriverId(),
		UnitID:             req.GetUnitId(),
		AmountMinor:        req.GetAmountMinor(),
		DriverRevenueMinor: req.GetDriverRevenueMinor(),
	})
	if err != nil {
		return nil, mapDomainErr(err)
	}
	return &shipmentv1.CreateShipmentResponse{Shipment: domainShipmentToProto(sh)}, nil
}

func (s *Server) GetShipment(ctx context.Context, req *shipmentv1.GetShipmentRequest) (*shipmentv1.GetShipmentResponse, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid shipment id")
	}
	sh, err := s.svc.GetShipment(ctx, id)
	if err != nil {
		return nil, mapDomainErr(err)
	}
	return &shipmentv1.GetShipmentResponse{Shipment: domainShipmentToProto(sh)}, nil
}

func (s *Server) AddStatusEvent(ctx context.Context, req *shipmentv1.AddStatusEventRequest) (*shipmentv1.AddStatusEventResponse, error) {
	sid, err := uuid.Parse(req.GetShipmentId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid shipment id")
	}
	st, err := protoToDomainStatus(req.GetStatus())
	if err != nil {
		return nil, mapDomainErr(err)
	}
	var t time.Time
	if req.GetOccurredAtUnixMs() == 0 {
		t = s.svc.Now()
	} else {
		t = time.UnixMilli(req.GetOccurredAtUnixMs()).UTC()
	}
	sh, ev, err := s.svc.AddStatusEvent(ctx, sid, st, t)
	if err != nil {
		return nil, mapDomainErr(err)
	}
	return &shipmentv1.AddStatusEventResponse{
		Shipment: domainShipmentToProto(sh),
		Event:    domainEventToProto(ev),
	}, nil
}

func (s *Server) ListShipmentEvents(ctx context.Context, req *shipmentv1.ListShipmentEventsRequest) (*shipmentv1.ListShipmentEventsResponse, error) {
	sid, err := uuid.Parse(req.GetShipmentId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid shipment id")
	}
	events, err := s.svc.ListEvents(ctx, sid)
	if err != nil {
		return nil, mapDomainErr(err)
	}
	out := make([]*shipmentv1.StatusEvent, 0, len(events))
	for i := range events {
		out = append(out, domainEventToProto(events[i]))
	}
	return &shipmentv1.ListShipmentEventsResponse{Events: out}, nil
}

func mapDomainErr(err error) error {
	switch {
	case errors.Is(err, domain.ErrShipmentNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrReferenceExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, domain.ErrInvalidReference),
		errors.Is(err, domain.ErrInvalidLocation),
		errors.Is(err, domain.ErrNegativeAmount),
		errors.Is(err, domain.ErrNegativeRevenue),
		errors.Is(err, domain.ErrInvalidStatus):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrInvalidTransition),
		errors.Is(err, domain.ErrDuplicateStatus),
		errors.Is(err, domain.ErrTerminalShipment):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

func protoToDomainStatus(s shipmentv1.ShipmentStatus) (domain.Status, error) {
	switch s {
	case shipmentv1.ShipmentStatus_SHIPMENT_STATUS_PENDING:
		return domain.StatusPending, nil
	case shipmentv1.ShipmentStatus_SHIPMENT_STATUS_PICKED_UP:
		return domain.StatusPickedUp, nil
	case shipmentv1.ShipmentStatus_SHIPMENT_STATUS_IN_TRANSIT:
		return domain.StatusInTransit, nil
	case shipmentv1.ShipmentStatus_SHIPMENT_STATUS_DELIVERED:
		return domain.StatusDelivered, nil
	case shipmentv1.ShipmentStatus_SHIPMENT_STATUS_CANCELLED:
		return domain.StatusCancelled, nil
	default:
		return 0, domain.ErrInvalidStatus
	}
}

func domainStatusToProto(s domain.Status) shipmentv1.ShipmentStatus {
	switch s {
	case domain.StatusPending:
		return shipmentv1.ShipmentStatus_SHIPMENT_STATUS_PENDING
	case domain.StatusPickedUp:
		return shipmentv1.ShipmentStatus_SHIPMENT_STATUS_PICKED_UP
	case domain.StatusInTransit:
		return shipmentv1.ShipmentStatus_SHIPMENT_STATUS_IN_TRANSIT
	case domain.StatusDelivered:
		return shipmentv1.ShipmentStatus_SHIPMENT_STATUS_DELIVERED
	case domain.StatusCancelled:
		return shipmentv1.ShipmentStatus_SHIPMENT_STATUS_CANCELLED
	default:
		return shipmentv1.ShipmentStatus_SHIPMENT_STATUS_UNSPECIFIED
	}
}

func domainShipmentToProto(s *domain.Shipment) *shipmentv1.Shipment {
	return &shipmentv1.Shipment{
		Id:                 s.ID.String(),
		ReferenceNumber:    s.ReferenceNumber,
		Origin:             s.Origin,
		Destination:        s.Destination,
		CurrentStatus:      domainStatusToProto(s.CurrentStatus),
		DriverId:           s.DriverID,
		UnitId:             s.UnitID,
		AmountMinor:        s.AmountMinor,
		DriverRevenueMinor: s.DriverRevenueMinor,
		CreatedAtUnixMs:    s.CreatedAt.UnixMilli(),
		UpdatedAtUnixMs:    s.UpdatedAt.UnixMilli(),
	}
}

func domainEventToProto(ev domain.StatusEvent) *shipmentv1.StatusEvent {
	return &shipmentv1.StatusEvent{
		Id:               ev.ID,
		ShipmentId:       ev.ShipmentID.String(),
		Status:           domainStatusToProto(ev.Status),
		OccurredAtUnixMs: ev.OccurredAt.UnixMilli(),
	}
}
