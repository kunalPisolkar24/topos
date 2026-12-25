package boot

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/config"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

// Event is the constant input EventBridge Scheduler sends for one rule.
type Event struct {
	Job string `json:"job"`
}

// LambdaHandler builds the dependencies once at cold start and returns the
// per-invocation function; no cron loop or HTTP server runs in this plane.
func LambdaHandler() func(context.Context, Event) error {
	flick, err := config.DeploymentFlick()
	if err != nil {
		return failedHandler(fmt.Errorf("boot: deployment flick: %w", err))
	}
	early := observability.NewLogger("info", "", "", flick, nil, nil)
	zap.ReplaceGlobals(early)
	cfg, err := config.Load()
	if err != nil {
		return failedHandler(fmt.Errorf("boot: load config: %w", err))
	}
	core, err := newCore(context.Background(), cfg, flick, nil)
	if err != nil {
		return failedHandler(err)
	}
	return func(ctx context.Context, event Event) error {
		defer func() {
			if err := core.Obs.Flush(ctx); err != nil {
				observability.FromContext(ctx, core.Logger).Warn("telemetry flush failed", zap.Error(err))
			}
		}()
		job := strings.TrimSpace(event.Job)
		if job == "" {
			return errors.New("lambda: missing job in event")
		}
		_, err := core.Runner.Run(ctx, job)
		return err
	}
}

func failedHandler(err error) func(context.Context, Event) error {
	return func(context.Context, Event) error { return err }
}
