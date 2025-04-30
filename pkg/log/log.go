package log

import (
	"context"

	"crawler/pkg/config"

	"go.uber.org/zap"
)

var S *zap.SugaredLogger

// Configures the global logger.
func Init(
	cfg config.LogConfig,
) {
	conf := zap.NewDevelopmentConfig()
	conf.Level.SetLevel(cfg.Level)
	S = zap.Must(conf.Build()).Sugar()
}

type NoopLogger struct{}

func (l NoopLogger) Printf(ctx context.Context, format string, v ...any) {}
