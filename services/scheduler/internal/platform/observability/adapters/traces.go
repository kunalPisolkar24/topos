package adapters

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// TracesAdapter owns one TracerProvider built from the injected exporter.
type TracesAdapter struct {
	exporter    sdktrace.SpanExporter
	sampleRatio float64
	provider    *sdktrace.TracerProvider
}

func NewTracesAdapter(exporter sdktrace.SpanExporter, sampleRatio float64) *TracesAdapter {
	return &TracesAdapter{exporter: exporter, sampleRatio: sampleRatio}
}

// Start builds the provider once; a second call is a wiring bug.
func (a *TracesAdapter) Start(res *resource.Resource) error {
	if a.provider != nil {
		return fmt.Errorf("adapters: the traces provider already started")
	}
	a.provider = sdktrace.NewTracerProvider(
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(a.sampleRatio))),
	)
	a.provider.RegisterSpanProcessor(sdktrace.NewBatchSpanProcessor(a.exporter))
	return nil
}

// Provider returns the started provider; call after Start.
func (a *TracesAdapter) Provider() *sdktrace.TracerProvider {
	return a.provider
}

// Flush pushes pending spans without tearing the provider down.
func (a *TracesAdapter) Flush(ctx context.Context) error {
	if a.provider == nil {
		return nil
	}
	drain, cancel := context.WithTimeout(ctx, FlushTimeout)
	defer cancel()
	return a.provider.ForceFlush(drain)
}

// Shutdown force-flushes without racing the retrying worker past its cap.
func (a *TracesAdapter) Shutdown(ctx context.Context) error {
	if a.provider == nil {
		return nil
	}
	provider := a.provider
	a.provider = nil
	drain, cancel := context.WithTimeout(ctx, FlushTimeout)
	defer cancel()
	return provider.Shutdown(drain)
}
