package log

import (
	"context"

	"crawler/pkg/config"

	"go.uber.org/zap"
)

// Configures the global logger.
func Init(
	cfg config.LogConfig,
) {
	conf := zap.NewDevelopmentConfig()
	conf.Level.SetLevel(cfg.Level)

	zap.ReplaceGlobals(zap.Must(conf.Build()))
}

type NoopLogger struct{}

func (l NoopLogger) Printf(ctx context.Context, format string, v ...any) {}
