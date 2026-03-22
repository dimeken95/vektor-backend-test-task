package grpcadapter_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"path/filepath"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	shipmentv1 "vektor-test-task/api/shipment/v1"
	"vektor-test-task/internal/application"
	"vektor-test-task/internal/infrastructure/grpcadapter"
	"vektor-test-task/internal/infrastructure/sqlite"
)

func TestGRPC_overBufconn(t *testing.T) {
	ctx := context.Background()
	dsn := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "grpc.db"))
	repo, err := sqlite.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	now := time.Date(2025, 7, 1, 12, 0, 0, 0, time.UTC)
	svc := &application.ShipmentService{Repo: repo, Clock: func() time.Time { return now }}

	discard := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
	srv := grpc.NewServer(grpc.ChainUnaryInterceptor(grpcadapter.UnaryLoggingInterceptor(discard)))
	shipmentv1.RegisterShipmentServiceServer(srv, grpcadapter.NewServer(svc))

	lis := bufconn.Listen(1024 * 1024)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := grpc.DialContext(ctx, "buf",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	cli := shipmentv1.NewShipmentServiceClient(conn)

	created, err := cli.CreateShipment(ctx, &shipmentv1.CreateShipmentRequest{
		ReferenceNumber:    "E2E-1",
		Origin:             "X",
		Destination:        "Y",
		DriverId:           "d",
		UnitId:             "u",
		AmountMinor:        100,
		DriverRevenueMinor: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	id := created.GetShipment().GetId()

	got, err := cli.GetShipment(ctx, &shipmentv1.GetShipmentRequest{Id: id})
	if err != nil {
		t.Fatal(err)
	}
	if got.GetShipment().GetCurrentStatus() != shipmentv1.ShipmentStatus_SHIPMENT_STATUS_PENDING {
		t.Fatal("expected pending")
	}

	if _, err := cli.AddStatusEvent(ctx, &shipmentv1.AddStatusEventRequest{
		ShipmentId:       id,
		Status:           shipmentv1.ShipmentStatus_SHIPMENT_STATUS_PICKED_UP,
		OccurredAtUnixMs: now.Add(time.Minute).UnixMilli(),
	}); err != nil {
		t.Fatal(err)
	}

	list, err := cli.ListShipmentEvents(ctx, &shipmentv1.ListShipmentEventsRequest{ShipmentId: id})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(list.GetEvents()); n != 2 {
		t.Fatalf("want 2 events, got %d", n)
	}
}
