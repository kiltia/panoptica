// Package log provides logger utilities for the project.
package log

import (
	"context"

	"crawler/pkg/config"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Init configures the global zap logger.
func Init(
	cfg *config.LogConfig,
) {
	conf := zap.NewDevelopmentConfig()
	// NOTE(evgenymng): It's okay to use console encoding here, since
	// they should be sent in JSON format to OTel anyway.
	conf.Encoding = "console"
	conf.Level = cfg.Level

	logger := zap.Must(conf.Build())
	zap.ReplaceGlobals(logger)

	// wrap with OpenTelemetry integration
	otelLogger := otelzap.New(logger, otelzap.WithMinLevel(zapcore.DebugLevel))
	otelzap.ReplaceGlobals(otelLogger)
}

type NoopLogger struct{}

func (l NoopLogger) Printf(ctx context.Context, format string, v ...any) {}
