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

type Event struct {
	Job string `json:"job"`
}

func LambdaHandler() func(context.Context, Event) error {
	early := observability.NewLogger("info", "", "", "", nil, nil)
	zap.ReplaceGlobals(early)
	cfg, err := config.Load()
	if err != nil {
		return failedHandler(fmt.Errorf("boot: load config: %w", err))
	}
	core, err := newCore(context.Background(), cfg, nil)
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
