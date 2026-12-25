package boot

import (
	"context"
	"fmt"

	"github.com/robfig/cron/v3"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/config"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/runner"
)

// NewScheduler registers only jobs with a configured spec; unset specs leave
// a job available to the runner without scheduling it.
func NewScheduler(cfg config.Config, run *runner.Runner) (*cron.Cron, error) {
	scheduler := cron.New()
	entries := []struct {
		name string
		spec string
	}{
		{jobs.SessionCleanupName, cfg.SessionCleanupSpec},
		{jobs.PaymentSweepName, cfg.PaymentSweepSpec},
		{jobs.PaymentEventsCleanupName, cfg.PaymentEventsCleanupSpec},
		{jobs.PaymentBatchName, cfg.PaymentBatchSpec},
	}
	for _, entry := range entries {
		if entry.spec == "" {
			continue
		}
		name := entry.name
		if _, err := scheduler.AddFunc(entry.spec, func() {
			ctx, cancel := context.WithTimeout(context.Background(), run.Timeout(name))
			defer cancel()
			_, _ = run.Run(ctx, name)
		}); err != nil {
			return nil, fmt.Errorf("cron spec for %s: %w", name, err)
		}
	}
	scheduler.Start()
	return scheduler, nil
}
