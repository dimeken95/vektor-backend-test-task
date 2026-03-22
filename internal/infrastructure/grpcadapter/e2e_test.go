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

func TestE2E_CreateGetEventsOverGRPC(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dsn := "file:" + filepath.ToSlash(filepath.Join(dir, "e2e.db"))
	repo, err := sqlite.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	now := time.Date(2025, 7, 1, 12, 0, 0, 0, time.UTC)
	svc := &application.ShipmentService{Repo: repo, Clock: func() time.Time { return now }}

	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug}))
	srv := grpc.NewServer(grpc.ChainUnaryInterceptor(grpcadapter.UnaryLoggingInterceptor(log)))
	shipmentv1.RegisterShipmentServiceServer(srv, grpcadapter.NewServer(svc))

	lis := bufconn.Listen(1024 * 1024)
	go func() {
		if err := srv.Serve(lis); err != nil {
			t.Logf("serve: %v", err)
		}
	}()
	t.Cleanup(func() { srv.Stop() })

	conn, err := grpc.DialContext(ctx, "bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	client := shipmentv1.NewShipmentServiceClient(conn)

	createResp, err := client.CreateShipment(ctx, &shipmentv1.CreateShipmentRequest{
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
	id := createResp.GetShipment().GetId()

	getResp, err := client.GetShipment(ctx, &shipmentv1.GetShipmentRequest{Id: id})
	if err != nil {
		t.Fatal(err)
	}
	if getResp.GetShipment().GetCurrentStatus() != shipmentv1.ShipmentStatus_SHIPMENT_STATUS_PENDING {
		t.Fatalf("status %v", getResp.GetShipment().GetCurrentStatus())
	}

	_, err = client.AddStatusEvent(ctx, &shipmentv1.AddStatusEventRequest{
		ShipmentId:       id,
		Status:           shipmentv1.ShipmentStatus_SHIPMENT_STATUS_PICKED_UP,
		OccurredAtUnixMs: now.Add(time.Minute).UnixMilli(),
	})
	if err != nil {
		t.Fatal(err)
	}

	listResp, err := client.ListShipmentEvents(ctx, &shipmentv1.ListShipmentEventsRequest{ShipmentId: id})
	if err != nil {
		t.Fatal(err)
	}
	if len(listResp.GetEvents()) != 2 {
		t.Fatalf("events: %v", listResp.GetEvents())
	}
}
