// Package telemetry contains OpenTelemetry-related logic.
package telemetry

import (
	"context"
	"errors"
	"fmt"

	pubconfig "crawler/pkg/config"

	"github.com/go-logr/zapr"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/log/global"
	otlplog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	"go.uber.org/zap"
)

// InitOTel initializes telemetry providers for traces, metrics and logs,
// and sets them as global providers available anywhere in the code.
func InitOTel(
	ctx context.Context,
	cfg *pubconfig.OTelConfig,
) (shutdown func(context.Context) error, err error) {
	var shutdownFuncs []func(context.Context) error
	shutdown = func(ctx context.Context) (err error) {
		for _, fn := range shutdownFuncs {
			err = errors.Join(err, fn(ctx))
		}
		shutdownFuncs = nil
		return err
	}
	handleErr := func(inErr error) {
		err = errors.Join(inErr, shutdown(ctx))
	}

	// configure internal otel logger
	logger := zapr.NewLogger(zap.S().Desugar())
	// NOTE(evgenymng): At the moment of writing, this line produces
	// Invalid Logger name.	{"name": ""}
	// debug level log message. It's not our fault. It seems, they
	// use empty names for loggers internally.
	otel.SetLogger(logger)

	if !cfg.Enabled {
		// everything will be no-op
		return shutdown, err
	}

	// set up tracer provider
	tp, err := newTracerProvider(ctx, cfg)
	shutdownFuncs = append(shutdownFuncs, tp.Shutdown)
	if err != nil {
		handleErr(err)
		return shutdown, err
	}
	otel.SetTracerProvider(tp)
	zap.S().Debug("TracerProvider is initialized")

	// set up meter provider
	mp, err := newMeterProvider(ctx, cfg)
	shutdownFuncs = append(shutdownFuncs, mp.Shutdown)
	if err != nil {
		handleErr(err)
		return shutdown, err
	}
	otel.SetMeterProvider(mp)
	zap.S().Debug("MeterProvider is initialized")

	// set up logger provider
	lp, err := newLoggerProvider(ctx, cfg)
	shutdownFuncs = append(shutdownFuncs, lp.Shutdown)
	if err != nil {
		handleErr(err)
		return shutdown, err
	}
	global.SetLoggerProvider(lp)
	zap.S().Debug("LoggerProvider is initialized")

	return shutdown, err
}

func newTracerProvider(
	ctx context.Context,
	cfg *pubconfig.OTelConfig,
) (*sdktrace.TracerProvider, error) {
	opts := []otlptracegrpc.Option{
		otlptracegrpc.WithEndpoint(getGrpcAddress(cfg)),
	}
	if !cfg.Secure {
		opts = append(opts, otlptracegrpc.WithInsecure())
	}

	exporter, err := otlptracegrpc.New(ctx, opts...)
	if err != nil {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(cfg.ServiceName),
		)),
	)
	return tp, nil
}

func newMeterProvider(
	ctx context.Context,
	cfg *pubconfig.OTelConfig,
) (*metric.MeterProvider, error) {
	opts := []otlpmetricgrpc.Option{
		otlpmetricgrpc.WithEndpoint(getGrpcAddress(cfg)),
	}
	if !cfg.Secure {
		opts = append(opts, otlpmetricgrpc.WithInsecure())
	}

	metricExporter, err := otlpmetricgrpc.New(ctx, opts...)
	if err != nil {
		return nil, err
	}

	meterProvider := metric.NewMeterProvider(
		metric.WithReader(metric.NewPeriodicReader(metricExporter)),
		metric.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(cfg.ServiceName),
		)),
	)
	return meterProvider, nil
}

func newLoggerProvider(
	ctx context.Context,
	cfg *pubconfig.OTelConfig,
) (*otlplog.LoggerProvider, error) {
	opts := []otlploggrpc.Option{
		otlploggrpc.WithEndpoint(getGrpcAddress(cfg)),
	}
	if !cfg.Secure {
		opts = append(opts, otlploggrpc.WithInsecure())
	}

	logExporter, err := otlploggrpc.New(ctx, opts...)
	if err != nil {
		return nil, err
	}

	loggerProvider := otlplog.NewLoggerProvider(
		otlplog.WithProcessor(otlplog.NewBatchProcessor(logExporter)),
		otlplog.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(cfg.ServiceName),
		)),
	)
	return loggerProvider, nil
}

func getGrpcAddress(cfg *pubconfig.OTelConfig) string {
	return fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
}
