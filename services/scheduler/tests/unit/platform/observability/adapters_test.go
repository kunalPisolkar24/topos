package observability_test

import (
	"context"
	"testing"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdkmetricdata "go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/resource"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability/adapters"
)

func TestAdaptersStartOnceAndGuardUnstartedUse(t *testing.T) {
	res := resource.NewSchemaless()
	ctx := context.Background()

	traces := adapters.NewTracesAdapter(nil, 1)
	if err := traces.Flush(ctx); err != nil {
		t.Fatalf("unstarted trace flush = %v", err)
	}
	if err := traces.Shutdown(ctx); err != nil {
		t.Fatalf("unstarted trace shutdown = %v", err)
	}
	if err := traces.Start(res); err != nil {
		t.Fatal(err)
	}
	if err := traces.Start(res); err == nil {
		t.Fatal("a second traces Start must fail")
	}

	metrics := adapters.NewMetricsAdapter(nil)
	if _, err := metrics.Meter(); err == nil {
		t.Fatal("Meter before Start must fail")
	}
	if err := metrics.Flush(ctx); err != nil {
		t.Fatalf("unstarted metric flush = %v", err)
	}
	if err := metrics.Shutdown(ctx); err != nil {
		t.Fatalf("unstarted metric shutdown = %v", err)
	}
	if err := metrics.Start(res); err != nil {
		t.Fatal(err)
	}
	if err := metrics.Start(res); err == nil {
		t.Fatal("a second metrics Start must fail")
	}
	if _, err := metrics.Meter(); err != nil {
		t.Fatal(err)
	}

	logs := adapters.NewLogsAdapter(nil)
	if err := logs.Flush(ctx); err != nil {
		t.Fatalf("unstarted log flush = %v", err)
	}
	if err := logs.Shutdown(ctx); err != nil {
		t.Fatalf("unstarted log shutdown = %v", err)
	}
	if err := logs.Start(res); err != nil {
		t.Fatal(err)
	}
	if err := logs.Start(res); err == nil {
		t.Fatal("a second logs Start must fail")
	}
}

func TestDeltaTemporality(t *testing.T) {
	if got := adapters.DeltaTemporality(sdkmetric.InstrumentKindCounter); got != sdkmetricdata.DeltaTemporality {
		t.Fatalf("counter temporality = %v", got)
	}
	if got := adapters.DeltaTemporality(sdkmetric.InstrumentKindHistogram); got != sdkmetricdata.DeltaTemporality {
		t.Fatalf("histogram temporality = %v", got)
	}
	if got := adapters.DeltaTemporality(sdkmetric.InstrumentKindGauge); got != sdkmetricdata.CumulativeTemporality {
		t.Fatalf("gauge temporality = %v", got)
	}
}
