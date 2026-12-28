package kafka

import (
	"context"
	"math/rand/v2"
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

type Runner struct {
	fetcher        Fetcher
	consumer       contracts.Consumer
	dlq            DLQPublisher
	maxAttempts    int
	backoff        time.Duration
	processTimeout time.Duration
	telemetry      observability.Telemetry
	logger         *zap.Logger
}

func NewRunner(deps RunnerDependencies) *Runner {
	maxAttempts := deps.MaxAttempts
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	telemetry := deps.Telemetry
	if telemetry == nil {
		telemetry = observability.NullTelemetry{}
	}
	logger := deps.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Runner{
		fetcher:        deps.Fetcher,
		consumer:       deps.Consumer,
		dlq:            deps.DLQ,
		maxAttempts:    maxAttempts,
		backoff:        deps.Backoff,
		processTimeout: deps.ProcessTimeout,
		telemetry:      telemetry,
		logger:         logger,
	}
}

func (r *Runner) Run(ctx context.Context) {
	for ctx.Err() == nil {
		msg, err := r.fetcher.Fetch(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			r.logger.Warn("kafka: fetch failed",
				zap.String("consumer", r.consumer.Name()),
				zap.Error(err))
			if sleepErr := sleep(ctx, r.backoff); sleepErr != nil {
				return
			}
			continue
		}
		if !r.process(ctx, msg) {
			return
		}
	}
}

func (r *Runner) process(ctx context.Context, msg Message) bool {
	var lastErr error
	for attempt := 1; attempt <= r.maxAttempts; attempt++ {
		lastErr = processOne(ctx, r.telemetry, r.logger, r.consumer, msg.Contracts(), r.processTimeout)
		if lastErr == nil {
			r.commit(ctx, msg)
			return true
		}
		if contracts.IsPermanent(lastErr) {
			break
		}
		if attempt < r.maxAttempts {
			if err := sleep(ctx, r.retryDelay(attempt)); err != nil {
				return false
			}
		}
	}
	if r.dlq == nil {
		r.logger.Error("kafka: dead-letter publisher not configured; message left uncommitted",
			zap.String("consumer", r.consumer.Name()),
			zap.String("topic", msg.Topic),
			zap.Int("partition", msg.Partition),
			zap.Int64("offset", msg.Offset),
			zap.Error(lastErr))
		return false
	}
	if err := r.dlq.Publish(ctx, msg, lastErr); err != nil {
		r.logger.Error("kafka: dead-letter publish failed; message left uncommitted",
			zap.String("consumer", r.consumer.Name()),
			zap.String("topic", msg.Topic),
			zap.Int("partition", msg.Partition),
			zap.Int64("offset", msg.Offset),
			zap.Error(err))
		return false
	}
	r.commit(ctx, msg)
	return true
}

func (r *Runner) commit(ctx context.Context, msg Message) {
	if err := r.fetcher.Commit(ctx, msg); err != nil {
		r.logger.Warn("kafka: commit failed; message will redeliver",
			zap.String("consumer", r.consumer.Name()),
			zap.String("topic", msg.Topic),
			zap.Int("partition", msg.Partition),
			zap.Int64("offset", msg.Offset),
			zap.Error(err))
	}
}

func (r *Runner) retryDelay(attempt int) time.Duration {
	delay := r.backoff << (attempt - 1)
	if r.backoff > 0 {
		delay += time.Duration(rand.Int64N(int64(r.backoff)))
	}
	return delay
}

func processOne(ctx context.Context, telemetry observability.Telemetry, logger *zap.Logger, consumer contracts.Consumer, msg contracts.Message, timeout time.Duration) error {
	started := time.Now()
	trackCtx, end := telemetry.TrackJob(ctx, consumer.Name())
	defer end()

	msgCtx := trackCtx
	var cancel context.CancelFunc
	if timeout > 0 {
		msgCtx, cancel = context.WithTimeout(trackCtx, timeout)
		defer cancel()
	}
	err := consumer.Handle(msgCtx, msg)
	status := observability.JobSuccess
	if err != nil {
		status = observability.JobError
		telemetry.RecordFailure(consumer.Name(), observability.FailureMessageFailed)
		logger.Warn("kafka: message failed",
			zap.String("consumer", consumer.Name()),
			zap.String("topic", msg.Topic),
			zap.Int("partition", msg.Partition),
			zap.Int64("offset", msg.Offset),
			zap.Error(err))
	}
	telemetry.RecordJob(consumer.Name(), status, time.Since(started))
	return err
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
