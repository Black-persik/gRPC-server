package app

import (
	"LyceumGo/pkg/logger"
	"context"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func LoggingInterceptor(log *logger.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		ctx = logger.WithLogger(ctx, log)
		start := time.Now()
		log.Info("begin request", zap.String("method", info.FullMethod))

		resp, err := handler(ctx, req)
		duration := time.Since(start)
		if err != nil {
			log.Error("handle request error", zap.String("method", info.FullMethod), zap.Error(err), zap.Duration("duration", duration))
		} else {
			log.Info("handle response", zap.String("method", info.FullMethod), zap.Duration("duration", duration))
		}
		return resp, err
	}
}
