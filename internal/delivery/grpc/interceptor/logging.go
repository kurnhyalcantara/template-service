package interceptor

import (
	"context"
	"time"

	"github.com/koer/koer-module/pkg/logger"
	"google.golang.org/grpc"
)

// Logging returns a unary interceptor that logs every request with method, duration, and error.
func Logging(log *logger.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		ev := log.Info().Str("method", info.FullMethod).Dur("duration", time.Since(start))
		if err != nil {
			ev = log.Error().Str("method", info.FullMethod).Dur("duration", time.Since(start)).Err(err)
		}
		ev.Msg("gRPC unary")
		return resp, err
	}
}

// StreamLogging returns a stream interceptor that logs stream lifecycle events.
func StreamLogging(log *logger.Logger) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()
		err := handler(srv, ss)
		ev := log.Info().Str("method", info.FullMethod).Dur("duration", time.Since(start))
		if err != nil {
			ev = log.Error().Str("method", info.FullMethod).Dur("duration", time.Since(start)).Err(err)
		}
		ev.Msg("gRPC stream")
		return err
	}
}
