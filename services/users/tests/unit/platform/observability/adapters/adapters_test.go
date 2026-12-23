package adapters_test

import (
	"context"
	"testing"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdkmetricdata "go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdkresource "go.opentelemetry.io/otel/sdk/resource"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability/adapters"
)

func testResource() *sdkresource.Resource {
	return sdkresource.NewSchemaless()
}

func TestTracesAdapterLifecycleBranches(t *testing.T) {
	adapter := adapters.NewTracesAdapter(nil, 1.0)
	if err := adapter.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown before Start: %v", err)
	}
	if err := adapter.Start(testResource()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := adapter.Start(testResource()); err == nil {
		t.Fatal("second Start succeeded, want already-started error")
	}
}

func TestMetricsAdapterLifecycleBranches(t *testing.T) {
	adapter := adapters.NewMetricsAdapter(nil)
	if _, err := adapter.Meter(); err == nil {
		t.Fatal("Meter before Start succeeded, want error")
	}
	if err := adapter.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown before Start: %v", err)
	}
	if err := adapter.Start(testResource()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := adapter.Start(testResource()); err == nil {
		t.Fatal("second Start succeeded, want already-started error")
	}
	if _, err := adapter.Meter(); err != nil {
		t.Fatalf("Meter after Start: %v", err)
	}
}

func TestLogsAdapterLifecycleBranches(t *testing.T) {
	adapter := adapters.NewLogsAdapter(nil)
	if err := adapter.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown before Start: %v", err)
	}
	if err := adapter.Start(testResource()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := adapter.Start(testResource()); err == nil {
		t.Fatal("second Start succeeded, want already-started error")
	}
}

func TestDeltaTemporalityKinds(t *testing.T) {
	if got := adapters.DeltaTemporality(sdkmetric.InstrumentKindCounter); got != sdkmetricdata.DeltaTemporality {
		t.Fatalf("counter temporality = %v, want delta", got)
	}
	if got := adapters.DeltaTemporality(sdkmetric.InstrumentKindHistogram); got != sdkmetricdata.DeltaTemporality {
		t.Fatalf("histogram temporality = %v, want delta", got)
	}
	if got := adapters.DeltaTemporality(sdkmetric.InstrumentKindGauge); got != sdkmetricdata.CumulativeTemporality {
		t.Fatalf("gauge temporality = %v, want cumulative (default branch)", got)
	}
}
