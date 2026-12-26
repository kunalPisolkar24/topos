package runner

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

type Runner struct {
	clients    jobs.Clients
	registry   *jobs.Registry
	params     jobs.Parameters
	obs        observability.Telemetry
	logger     *zap.Logger
	jobTimeout time.Duration
}

func New(deps Dependencies) *Runner {
	logger := deps.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Runner{
		clients:    deps.Clients,
		registry:   deps.Registry,
		params:     deps.Params,
		obs:        deps.Telemetry,
		logger:     logger,
		jobTimeout: deps.JobTimeout,
	}
}

func (r *Runner) Names() []string { return r.registry.Names() }

func (r *Runner) Timeout() time.Duration {
	return r.jobTimeout
}

func (r *Runner) Run(ctx context.Context, name string) (jobs.Result, error) {
	job, ok := r.registry.Lookup(name)
	if !ok {
		return jobs.Result{}, fmt.Errorf("runner: unknown job %q", name)
	}
	ctx, cancel := context.WithTimeout(ctx, r.Timeout())
	defer cancel()

	ctx, end := r.obs.TrackJob(ctx, name)
	defer end()

	started := time.Now()
	result, err := job.Run(ctx, r.clients, r.params)
	elapsed := time.Since(started)
	status := observability.JobSuccess
	if err != nil {
		status = observability.JobError
		r.obs.RecordFailure(name, observability.FailureAPICall)
		observability.FromContext(ctx, r.logger).Error("job failed",
			zap.String("job", name),
			zap.String("status", string(status)),
			zap.Int64("duration_ms", elapsed.Milliseconds()),
			zap.Int("claimed", result.Claimed),
			zap.Int("published", result.Published),
			zap.Int("failed", result.Failed),
			zap.Error(err))
	} else {
		observability.FromContext(ctx, r.logger).Info("job completed",
			zap.String("job", name),
			zap.String("status", string(status)),
			zap.Int64("duration_ms", elapsed.Milliseconds()),
			zap.Int("deleted", result.Deleted),
			zap.Int("claimed", result.Claimed),
			zap.Int("published", result.Published),
			zap.Int("failed", result.Failed))
	}
	r.obs.RecordJob(name, status, elapsed)
	if err != nil {
		return jobs.Result{}, fmt.Errorf("runner: %s: %w", name, err)
	}
	return result, nil
}
