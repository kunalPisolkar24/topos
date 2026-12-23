// Package boot assembles and runs the users service.
package boot

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/app/server"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/config"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	otelobs "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability/otel"
)

func Run() error {
	early := observability.NewLogger("info", "", "", "", nil, nil)
	zap.ReplaceGlobals(early)
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("boot: load config: %w", err)
	}

	lifecycle := newLifecycle(early)
	defer lifecycle.drain()

	telemetry, logger, err := otelobs.Boot(otelobs.Config{
		Endpoint:       cfg.OTelEndpoint,
		LicenseKey:     cfg.NewRelicKey,
		ServiceName:    cfg.OTelName,
		ServiceVersion: cfg.OTelVersion,
		SampleRatio:    cfg.OTelSampleRatio,
		Level:          cfg.LogLevel,
		Environment:    cfg.DeploymentEnvironment,
	})
	if err != nil {
		return fmt.Errorf("boot: observability: %w", err)
	}
	lifecycle.add("observability", telemetry.Shutdown)

	bootCtx, cancel := context.WithTimeout(context.Background(), bootBudget)
	defer cancel()

	deps, err := newDependencies(bootCtx, cfg, lifecycle, telemetry, logger)
	if err != nil {
		return err
	}

	srv := newHTTPServer(cfg, newRouter(cfg, deps))
	if err := server.Run(srv, cfg.DrainTimeout, early); err != nil {
		return fmt.Errorf("server exited: %w", err)
	}
	return nil
}
