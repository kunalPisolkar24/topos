package adapters

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability/utils"
)

type TracesAdapter struct {
	exporter    sdktrace.SpanExporter
	sampleRatio float64
	provider    *sdktrace.TracerProvider
}

func NewTracesAdapter(exporter sdktrace.SpanExporter, sampleRatio float64) *TracesAdapter {
	return &TracesAdapter{exporter: exporter, sampleRatio: sampleRatio}
}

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

func (a *TracesAdapter) Provider() *sdktrace.TracerProvider {
	return a.provider
}

func (a *TracesAdapter) Flush(ctx context.Context) error {
	if a.provider == nil {
		return nil
	}
	return utils.Flush(ctx, a.provider)
}

func (a *TracesAdapter) Shutdown(ctx context.Context) error {
	if a.provider == nil {
		return nil
	}
	provider := a.provider
	a.provider = nil
	return utils.Shutdown(ctx, provider)
}
