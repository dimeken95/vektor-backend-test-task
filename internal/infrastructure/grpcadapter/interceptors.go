package grpcadapter

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

func UnaryLoggingInterceptor(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		t0 := time.Now()
		resp, err := handler(ctx, req)
		elapsed := time.Since(t0)
		if err != nil {
			st, _ := status.FromError(err)
			log.WarnContext(ctx, info.FullMethod,
				slog.Duration("took", elapsed),
				slog.String("grpc_code", st.Code().String()),
			)
			return resp, err
		}
		log.InfoContext(ctx, info.FullMethod, slog.Duration("took", elapsed))
		return resp, nil
	}
}
