package adapters

import (
	"context"
	"fmt"

	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
)

// LogsAdapter owns one LoggerProvider built from the injected exporter.
type LogsAdapter struct {
	exporter sdklog.Exporter
	provider *sdklog.LoggerProvider
}

func NewLogsAdapter(exporter sdklog.Exporter) *LogsAdapter {
	return &LogsAdapter{exporter: exporter}
}

// Start builds the provider once; a second call is a wiring bug.
func (a *LogsAdapter) Start(res *resource.Resource) error {
	if a.provider != nil {
		return fmt.Errorf("adapters: the logs provider already started")
	}
	a.provider = sdklog.NewLoggerProvider(
		sdklog.WithResource(res),
		sdklog.WithProcessor(sdklog.NewBatchProcessor(a.exporter)),
	)
	return nil
}

// Provider returns the started provider; call after Start.
func (a *LogsAdapter) Provider() *sdklog.LoggerProvider {
	return a.provider
}

// Flush pushes pending logs without tearing the provider down.
func (a *LogsAdapter) Flush(ctx context.Context) error {
	if a.provider == nil {
		return nil
	}
	drain, cancel := context.WithTimeout(ctx, FlushTimeout)
	defer cancel()
	return a.provider.ForceFlush(drain)
}

// Shutdown stops the batching worker within its flush cap.
func (a *LogsAdapter) Shutdown(ctx context.Context) error {
	if a.provider == nil {
		return nil
	}
	provider := a.provider
	a.provider = nil
	drain, cancel := context.WithTimeout(ctx, FlushTimeout)
	defer cancel()
	return provider.Shutdown(drain)
}
