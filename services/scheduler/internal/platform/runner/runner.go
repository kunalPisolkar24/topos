// Package runner executes one named job behind a shared timeout and telemetry path.
package runner

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

// Runner is the single execution seam shared by the dev scheduler and the Lambda.
type Runner struct {
	client       jobs.Poster
	registry     *jobs.Registry
	params       jobs.Parameters
	obs          observability.Telemetry
	logger       *zap.Logger
	jobTimeout   time.Duration
	batchTimeout time.Duration
}

// New wires the runner from the boot dependencies.
func New(deps Dependencies) *Runner {
	logger := deps.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Runner{
		client:       deps.Client,
		registry:     deps.Registry,
		params:       deps.Params,
		obs:          deps.Telemetry,
		logger:       logger,
		jobTimeout:   deps.JobTimeout,
		batchTimeout: deps.BatchTimeout,
	}
}

// Names exposes the registered jobs for scheduler setup.
func (r *Runner) Names() []string { return r.registry.Names() }

// Timeout is the configured budget for one job.
func (r *Runner) Timeout(name string) time.Duration {
	if name == jobs.PaymentBatchName {
		return r.batchTimeout
	}
	return r.jobTimeout
}

// Run executes one job with its configured timeout and records its outcome.
func (r *Runner) Run(ctx context.Context, name string) (jobs.Result, error) {
	job, ok := r.registry.Lookup(name)
	if !ok {
		return jobs.Result{}, fmt.Errorf("runner: unknown job %q", name)
	}
	ctx, cancel := context.WithTimeout(ctx, r.Timeout(name))
	defer cancel()

	ctx, end := r.obs.TrackJob(ctx, name)
	defer end()

	started := time.Now()
	result, err := job.Run(ctx, r.client, r.params)
	elapsed := time.Since(started)
	status := observability.JobSuccess
	if err != nil {
		status = observability.JobError
		r.obs.RecordFailure(name, observability.FailureAPICall)
		observability.FromContext(ctx, r.logger).Error("job failed",
			zap.String("job", name),
			zap.String("status", string(status)),
			zap.Int64("duration_ms", elapsed.Milliseconds()),
			zap.Error(err))
	} else {
		observability.FromContext(ctx, r.logger).Info("job completed",
			zap.String("job", name),
			zap.String("status", string(status)),
			zap.Int64("duration_ms", elapsed.Milliseconds()),
			zap.Int("deleted", result.Deleted),
			zap.Int("canceled", result.Canceled),
			zap.Int("applied", result.Applied),
			zap.Int("stale", result.Stale),
			zap.Int("ignored", result.Ignored),
			zap.Int("retried", result.Retried),
			zap.Int("orphaned", result.Orphaned))
	}
	r.obs.RecordJob(name, status, elapsed)
	if err != nil {
		return jobs.Result{}, fmt.Errorf("runner: %s: %w", name, err)
	}
	return result, nil
}
