// Package boot assembles and runs the workers service.
package boot

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/config"
	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers"
	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/payments"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability/otel"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/usersclient"
)

// Core is the dependency set both entrypoints share.
type Core struct {
	Registry *consumers.Registry
	Payments contracts.Consumer
	Obs      observability.Telemetry
	Logger   *zap.Logger
}

// newCore is the single composition point for the dev and Lambda entrypoints.
// Adding a worker means registering its consumer under its queue ARN here.
func newCore(ctx context.Context, cfg config.Config, flick string, lifecycle *Lifecycle) (*Core, error) {
	obs, logger, err := BootObservability(cfg, flick, lifecycle)
	if err != nil {
		return nil, fmt.Errorf("boot: observability: %w", err)
	}
	client := usersclient.New(usersclient.Dependencies{
		BaseURL:   cfg.UsersBaseURL,
		APIKey:    cfg.UsersAPIKey,
		Telemetry: obs,
	})
	paymentsConsumer := payments.NewPayments(client, cfg.PaddleEnvironment, logger)
	registry := consumers.NewRegistry(map[string]contracts.Consumer{
		cfg.PaymentsQueueARN: paymentsConsumer,
	})
	return &Core{Registry: registry, Payments: paymentsConsumer, Obs: obs, Logger: logger}, nil
}

// BootObservability boots telemetry and the service logger together, and
// registers the drain.
func BootObservability(cfg config.Config, flick string, lifecycle *Lifecycle) (observability.Telemetry, *zap.Logger, error) {
	obs, logger, err := otel.Boot(otel.Config{
		Endpoint:       cfg.OTelEndpoint,
		LicenseKey:     cfg.NewRelicKey,
		ServiceName:    cfg.OTelName,
		ServiceVersion: cfg.OTelVersion,
		SampleRatio:    cfg.OTelSampleRatio,
		Level:          cfg.LogLevel,
	}, flick)
	if err != nil {
		return nil, nil, err
	}
	if lifecycle != nil {
		lifecycle.Add("observability drain incomplete", telemetryBudget, obs.Shutdown)
	}
	return obs, logger, nil
}

// NewHTTPServer binds the dev probe surface.
func NewHTTPServer(cfg config.Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:    ":" + strconv.Itoa(cfg.Port),
		Handler: handler,
	}
}
