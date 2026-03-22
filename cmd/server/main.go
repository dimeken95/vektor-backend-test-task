package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	shipmentv1 "vektor-test-task/api/shipment/v1"
	"vektor-test-task/internal/application"
	"vektor-test-task/internal/infrastructure/grpcadapter"
	"vektor-test-task/internal/infrastructure/sqlite"
)

func main() {
	addr := getenv("SHIPMENT_GRPC_ADDR", ":50051")
	dsn := getenv("SHIPMENT_DB_DSN", "file:data/shipments.db")

	if err := os.MkdirAll("data", 0o755); err != nil {
		log.Fatalf("mkdir data: %v", err)
	}

	repo, err := sqlite.Open(dsn)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer func() { _ = repo.Close() }()

	appSvc := &application.ShipmentService{Repo: repo}
	grpcSrv := grpc.NewServer()
	adapter := grpcadapter.NewServer(appSvc)
	shipmentv1.RegisterShipmentServiceServer(grpcSrv, adapter)

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	go func() {
		log.Printf("gRPC listening on %s", addr)
		if err := grpcSrv.Serve(lis); err != nil {
			log.Fatalf("serve: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() {
		grpcSrv.GracefulStop()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
		grpcSrv.Stop()
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
