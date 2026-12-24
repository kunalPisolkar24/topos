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

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability/adapters"
)

type Config struct {
	Endpoint       string
	LicenseKey     string
	ServiceName    string
	ServiceVersion string
	SampleRatio    float64
	Level          string
}

// Boot builds the telemetry pipeline and the service logger together: the
// plain stdout JSON logger on the null boot, and the same logger tee'd
// into the OTLP logs bridge on a wired boot.
func Boot(cfg Config, flick string) (observability.Telemetry, *zap.Logger, error) {
	if cfg.Endpoint == "" {
		return observability.NullTelemetry{}, observability.NewLogger(cfg.Level, serviceName(cfg), serviceVersion(cfg), flick, nil, nil), nil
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

	res := buildResource(serviceName(cfg), serviceVersion(cfg), flick)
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
	// The SDK's global propagator is a no-op until one is registered, and
	// otelgin reads it when the middleware is built: without this the inbound
	// traceparent is dropped and every request starts an orphan trace. The
	// global tracer follows it so anything reaching for otel.Tracer lands in
	// this pipeline rather than in a second one.
	otel.SetTextMapPropagator(propagation.TraceContext{})
	otel.SetTracerProvider(traces.Provider())
	name := serviceName(cfg)
	version := serviceVersion(cfg)
	otelCore := otelzap.NewCore(name, otelzap.WithLoggerProvider(logs.Provider()))
	logger := observability.NewLogger(cfg.Level, name, version, flick, nil, otelCore)
	plain := observability.NewLogger(cfg.Level, name, version, flick, nil, nil)
	zap.ReplaceGlobals(logger)

	service, err := newTelemetryService(name, traces, metrics, logs, plain)
	if err != nil {
		return nil, nil, err
	}
	return service, logger, nil
}

// The resource identity falls back to the service's own defaults rather than
// shipping an empty service.name into New Relic.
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

func sampleRatio(cfg Config) float64 {
	if cfg.SampleRatio <= 0 {
		return defaultSampleRatio
	}
	return cfg.SampleRatio
}
