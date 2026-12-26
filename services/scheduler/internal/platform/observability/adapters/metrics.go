package adapters

import (
	"context"
	"fmt"

	otelmetric "go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdkmetricdata "go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/resource"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability/utils"
)

type MetricsAdapter struct {
	exporter sdkmetric.Exporter
	provider *sdkmetric.MeterProvider
}

func NewMetricsAdapter(exporter sdkmetric.Exporter) *MetricsAdapter {
	return &MetricsAdapter{exporter: exporter}
}

func (a *MetricsAdapter) Start(res *resource.Resource) error {
	if a.provider != nil {
		return fmt.Errorf("adapters: the metrics provider already started")
	}
	reader := sdkmetric.NewPeriodicReader(a.exporter, sdkmetric.WithInterval(exportInterval))
	a.provider = sdkmetric.NewMeterProvider(sdkmetric.WithResource(res), sdkmetric.WithReader(reader))
	return nil
}

func (a *MetricsAdapter) Meter() (otelmetric.Meter, error) {
	if a.provider == nil {
		return nil, fmt.Errorf("adapters: the metrics provider never started")
	}
	return a.provider.Meter("scheduler"), nil
}

func (a *MetricsAdapter) Flush(ctx context.Context) error {
	if a.provider == nil {
		return nil
	}
	return utils.Flush(ctx, a.provider)
}

func (a *MetricsAdapter) Shutdown(ctx context.Context) error {
	if a.provider == nil {
		return nil
	}
	provider := a.provider
	a.provider = nil
	return utils.Shutdown(ctx, provider)
}

func DeltaTemporality(kind sdkmetric.InstrumentKind) sdkmetricdata.Temporality {
	switch kind {
	case sdkmetric.InstrumentKindCounter, sdkmetric.InstrumentKindHistogram:
		return sdkmetricdata.DeltaTemporality
	default:
		return sdkmetricdata.CumulativeTemporality
	}
}
