package logger

import (
	"context"

	"go.uber.org/zap"
)

type KeyLogger struct {
	key string
}
type Logger struct {
	*zap.Logger
}

const (
	loggerKey = "logger"
	EnvProd   = "prod"
	EnvDev    = "dev"
)

func NewLogger(env string) *Logger {
	var logger *zap.Logger
	switch env {
	case EnvDev:
		logger = zap.Must(zap.NewDevelopment())
	case EnvProd:
		logger = zap.Must(zap.NewProduction())
	default:
		logger = zap.Must(zap.NewDevelopment())
	}
	return &Logger{logger}
}

func WithLogger(ctx context.Context, logger *Logger) context.Context {
	return context.WithValue(ctx, KeyLogger{key: loggerKey}, logger)
}

func FromLogger(ctx context.Context) *Logger {
	if logger, ok := ctx.Value(KeyLogger{key: loggerKey}).(*Logger); ok {
		return logger
	}
	return &Logger{zap.NewNop()}
}
