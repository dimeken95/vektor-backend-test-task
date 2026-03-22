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
		slog.Error("load config", slog.Any("err", err))
		os.Exit(1)
	}
	if err := cfg.Validate(); err != nil {
		slog.Error("bad config", slog.Any("err", err))
		os.Exit(1)
	}

	log := config.NewLogger(cfg)
	slog.SetDefault(log)

	if dir := cfg.DefaultDataDir(); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Error("mkdir", slog.String("dir", dir), slog.Any("err", err))
			os.Exit(1)
		}
	}

	repo, err := sqlite.Open(cfg.SQLiteDSN)
	if err != nil {
		log.Error("sqlite open", slog.Any("err", err))
		os.Exit(1)
	}
	defer func() { _ = repo.Close() }()

	svc := &application.ShipmentService{Repo: repo}
	grpcSrv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(grpcadapter.UnaryLoggingInterceptor(log)),
	)
	shipmentv1.RegisterShipmentServiceServer(grpcSrv, grpcadapter.NewServer(svc))

	lis, err := net.Listen("tcp", cfg.GRPCListenAddr)
	if err != nil {
		log.Error("listen", slog.String("addr", cfg.GRPCListenAddr), slog.Any("err", err))
		os.Exit(1)
	}

	go func() {
		log.Info("listening", slog.String("addr", lis.Addr().String()))
		if err := grpcSrv.Serve(lis); err != nil {
			log.Error("grpc serve", slog.Any("err", err))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("stopping")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	stopped := make(chan struct{})
	go func() {
		grpcSrv.GracefulStop()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-ctx.Done():
		log.Warn("graceful timeout, hard stop")
		grpcSrv.Stop()
	}
}
