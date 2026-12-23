package otel

import (
	"context"
	"fmt"

	"go.opentelemetry.io/contrib/bridges/otelzap"
	"go.opentelemetry.io/otel"
	otlploghttp "go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	otlpmetrichttp "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	otlptracehttp "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability/adapters"
)

// Boot builds the telemetry pipeline and the service logger together: the
// plain stdout JSON logger on the null boot, and the same logger tee'd
// into the OTLP logs bridge on a wired boot.
func Boot(cfg Config) (observability.Telemetry, *zap.Logger, error) {
	if cfg.Endpoint == "" {
		return observability.NullTelemetry{}, observability.NewLogger(cfg.Level, serviceName(cfg), serviceVersion(cfg), environmentOf(cfg), nil, nil), nil
	}
	ctx := context.Background()
	headers := authHeaders(cfg.LicenseKey)

	traceExporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpointURL(signalURL(cfg.Endpoint, tracesSignal)),
		otlptracehttp.WithHeaders(headers),
		otlptracehttp.WithCompression(otlptracehttp.GzipCompression),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("observability: traces exporter: %w", err)
	}
	metricExporter, err := otlpmetrichttp.New(ctx,
		otlpmetrichttp.WithEndpointURL(signalURL(cfg.Endpoint, metricsSignal)),
		otlpmetrichttp.WithHeaders(headers),
		otlpmetrichttp.WithCompression(otlpmetrichttp.GzipCompression),
		otlpmetrichttp.WithTemporalitySelector(adapters.DeltaTemporality),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("observability: metrics exporter: %w", err)
	}
	logExporter, err := otlploghttp.New(ctx,
		otlploghttp.WithEndpointURL(signalURL(cfg.Endpoint, logsSignal)),
		otlploghttp.WithHeaders(headers),
		otlploghttp.WithCompression(otlploghttp.GzipCompression),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("observability: logs exporter: %w", err)
	}

	res := buildResource(serviceName(cfg), serviceVersion(cfg), environmentOf(cfg))
	traces := adapters.NewTracesAdapter(traceExporter, sampleRatio(cfg))
	if err := traces.Start(res); err != nil {
		return nil, nil, err
	}
	metrics := adapters.NewMetricsAdapter(metricExporter)
	if err := metrics.Start(res); err != nil {
		return nil, nil, err
	}
	logs := adapters.NewLogsAdapter(logExporter)
	if err := logs.Start(res); err != nil {
		return nil, nil, err
	}
	otel.SetTextMapPropagator(propagation.TraceContext{})
	otel.SetTracerProvider(traces.Provider())
	name := serviceName(cfg)
	version := serviceVersion(cfg)
	environment := environmentOf(cfg)
	otelCore := otelzap.NewCore(name, otelzap.WithLoggerProvider(logs.Provider()))
	logger := observability.NewLogger(cfg.Level, name, version, environment, nil, otelCore)
	plain := observability.NewLogger(cfg.Level, name, version, environment, nil, nil)
	zap.ReplaceGlobals(logger)

	service, err := newTelemetryService(name, traces, metrics, logs, plain)
	if err != nil {
		return nil, nil, err
	}
	return service, logger, nil
}

func serviceName(cfg Config) string {
	if cfg.ServiceName == "" {
		return defaultServiceName
	}
	return cfg.ServiceName
}

func serviceVersion(cfg Config) string {
	if cfg.ServiceVersion == "" {
		return defaultServiceVersion
	}
	return cfg.ServiceVersion
}

func environmentOf(cfg Config) string {
	if cfg.Environment == "" {
		return defaultEnvironment
	}
	return cfg.Environment
}

func sampleRatio(cfg Config) float64 {
	if cfg.SampleRatio <= 0 {
		return defaultSampleRatio
	}
	return cfg.SampleRatio
}
