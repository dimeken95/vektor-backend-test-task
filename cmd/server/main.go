package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	shipmentv1 "vektor-test-task/api/shipment/v1"
	"vektor-test-task/internal/application"
	"vektor-test-task/internal/config"
	"vektor-test-task/internal/infrastructure/grpcadapter"
	"vektor-test-task/internal/infrastructure/sqlite"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", slog.Any("err", err))
		os.Exit(1)
	}
	if err := cfg.Validate(); err != nil {
		slog.Error("config invalid", slog.Any("err", err))
		os.Exit(1)
	}

	log := config.NewLogger(cfg)
	slog.SetDefault(log)

	if dir := cfg.DefaultDataDir(); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Error("mkdir data", slog.Any("err", err))
			os.Exit(1)
		}
	}

	repo, err := sqlite.Open(cfg.SQLiteDSN)
	if err != nil {
		log.Error("open db", slog.Any("err", err))
		os.Exit(1)
	}
	defer func() { _ = repo.Close() }()

	appSvc := &application.ShipmentService{Repo: repo}
	grpcSrv := grpc.NewServer(grpc.ChainUnaryInterceptor(
		grpcadapter.UnaryLoggingInterceptor(log),
	))
	shipmentv1.RegisterShipmentServiceServer(grpcSrv, grpcadapter.NewServer(appSvc))

	lis, err := net.Listen("tcp", cfg.GRPCListenAddr)
	if err != nil {
		log.Error("listen", slog.String("addr", cfg.GRPCListenAddr), slog.Any("err", err))
		os.Exit(1)
	}

	go func() {
		log.Info("gRPC server started",
			slog.String("addr", cfg.GRPCListenAddr),
			slog.String("db_dsn", cfg.SQLiteDSN),
		)
		if err := grpcSrv.Serve(lis); err != nil {
			log.Error("serve stopped", slog.Any("err", err))
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Info("shutdown signal received")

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
		log.Warn("graceful stop timed out, forcing stop")
		grpcSrv.Stop()
	}
	log.Info("server stopped")
}
