package queue

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/processor"
)

// Poller long-polls one queue until its context is cancelled. Failed
// messages are left untouched: they reappear after the visibility timeout
// and redrive to the DLQ after the queue's receive budget is spent.
type Poller struct {
	queue         Queue
	consumer      contracts.Consumer
	batchSize     int
	wait          time.Duration
	backoff       time.Duration
	ingestTimeout time.Duration
	obs           observability.Telemetry
	logger        *zap.Logger
}

func NewPoller(deps Dependencies) *Poller {
	logger := deps.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Poller{
		queue: deps.Queue, consumer: deps.Consumer, batchSize: deps.BatchSize,
		wait: deps.Wait, backoff: deps.Backoff, ingestTimeout: deps.IngestTimeout, obs: deps.Telemetry, logger: logger,
	}
}

func (p *Poller) Run(ctx context.Context) {
	for ctx.Err() == nil {
		msgs, err := p.queue.Receive(ctx, p.batchSize, p.wait)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			p.logger.Warn("queue: receive failed",
				zap.String("consumer", p.consumer.Name()),
				zap.Error(err))
			if sleepErr := sleep(ctx, p.backoff); sleepErr != nil {
				return
			}
			continue
		}
		if len(msgs) == 0 {
			continue
		}
		p.process(ctx, msgs)
	}
}

func (p *Poller) process(ctx context.Context, msgs []Message) {
	started := time.Now()
	trackCtx, end := p.obs.TrackJob(ctx, p.consumer.Name())
	failed := processor.Process(trackCtx, p.consumer, contractsOf(msgs), p.ingestTimeout, p.logger)
	elapsed := time.Since(started)

	status := observability.JobSuccess
	if len(failed) > 0 {
		status = observability.JobError
		p.obs.RecordFailure(p.consumer.Name(), observability.FailureMessageFailed)
	}
	p.obs.RecordJob(p.consumer.Name(), status, elapsed)
	observability.FromContext(trackCtx, p.logger).Info("batch completed",
		zap.String("consumer", p.consumer.Name()),
		zap.String("status", string(status)),
		zap.Int("messages", len(msgs)),
		zap.Int("succeeded", len(msgs)-len(failed)),
		zap.Int("failed", len(failed)),
		zap.Int64("duration_ms", elapsed.Milliseconds()))
	end()

	failedSet := make(map[string]bool, len(failed))
	for _, id := range failed {
		failedSet[id] = true
	}
	var succeeded []Message
	for _, msg := range msgs {
		if !failedSet[msg.ID] {
			succeeded = append(succeeded, msg)
		}
	}
	if len(succeeded) == 0 {
		return
	}
	if err := p.queue.DeleteBatch(ctx, succeeded); err != nil {
		p.logger.Warn("queue: delete batch failed; messages will redeliver",
			zap.String("consumer", p.consumer.Name()),
			zap.Error(err))
	}
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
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
