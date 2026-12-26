package adapters

import (
	"context"
	"fmt"

	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability/utils"
)

type LogsAdapter struct {
	exporter sdklog.Exporter
	provider *sdklog.LoggerProvider
}

func NewLogsAdapter(exporter sdklog.Exporter) *LogsAdapter {
	return &LogsAdapter{exporter: exporter}
}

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

func (a *LogsAdapter) Provider() *sdklog.LoggerProvider {
	return a.provider
}

func (a *LogsAdapter) Flush(ctx context.Context) error {
	if a.provider == nil {
		return nil
	}
	return utils.Flush(ctx, a.provider)
}

func (a *LogsAdapter) Shutdown(ctx context.Context) error {
	if a.provider == nil {
		return nil
	}
	provider := a.provider
	a.provider = nil
	return utils.Shutdown(ctx, provider)
}
