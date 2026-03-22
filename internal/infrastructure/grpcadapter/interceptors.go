package grpcadapter

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

// UnaryLoggingInterceptor logs each unary RPC with method, duration and status code.
func UnaryLoggingInterceptor(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		dur := time.Since(start)
		if err != nil {
			st, _ := status.FromError(err)
			log.WarnContext(ctx, "grpc request",
				slog.String("method", info.FullMethod),
				slog.Duration("duration", dur),
				slog.String("code", st.Code().String()),
				slog.String("msg", st.Message()),
			)
			return resp, err
		}
		log.InfoContext(ctx, "grpc request",
			slog.String("method", info.FullMethod),
			slog.Duration("duration", dur),
			slog.String("code", "OK"),
		)
		return resp, nil
	}
}
