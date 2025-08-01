package log

import (
	"context"

	"crawler/pkg/config"

	"go.opentelemetry.io/contrib/bridges/otelzap"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Global logger for backward compatibility
var globalLogger *zap.Logger

// L returns a logger with trace context from the given context
func L(ctx context.Context) *zap.Logger {
	if globalLogger == nil {
		return zap.NewNop()
	}

	// Extract trace context and add it as fields
	span := trace.SpanFromContext(ctx)
	if span.SpanContext().IsValid() {
		return globalLogger.With(
			zap.String("trace_id", span.SpanContext().TraceID().String()),
			zap.String("span_id", span.SpanContext().SpanID().String()),
		)
	}

	return globalLogger
}

// S returns a sugared logger with trace context from the given context
func S(ctx context.Context) *zap.SugaredLogger {
	return L(ctx).Sugar()
}

// Configures the global logger.
func Init(
	cfg *config.LogConfig,
) {
	var logger *zap.Logger
	var err error

	if cfg.EnableTelemetry {
		// When telemetry is enabled, use otelzap bridge
		// This sends logs to OpenTelemetry collector while also writing to console
		conf := zap.NewDevelopmentConfig()
		conf.Level = cfg.Level

		// Create base logger with console output
		baseLogger, err := conf.Build()
		if err != nil {
			panic(err)
		}

		// Create otelzap core that sends to OpenTelemetry
		// The otelzap core will use the global LoggerProvider set up in telemetry.InitOTel
		otelCore := otelzap.NewCore("crawler")

		// Combine both cores so logs go to console AND OpenTelemetry
		core := zapcore.NewTee(
			baseLogger.Core(),
			otelCore,
		)

		logger = zap.New(
			core,
			zap.AddCaller(),
			zap.AddStacktrace(zapcore.ErrorLevel),
		)
	} else {
		// When telemetry is disabled, use standard zap logger with console output only
		conf := zap.NewDevelopmentConfig()
		conf.Level = cfg.Level
		logger, err = conf.Build()
		if err != nil {
			panic(err)
		}
	}

	globalLogger = logger
	zap.ReplaceGlobals(logger)
}

type NoopLogger struct{}

func (l NoopLogger) Printf(ctx context.Context, format string, v ...any) {}
