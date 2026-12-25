// Package processor runs one batch through a consumer sequentially,
// preserving per-group FIFO order, and returns the failed message IDs.
package processor

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

// Process handles messages in order; a failure never stops the batch.
func Process(ctx context.Context, consumer contracts.Consumer, msgs []contracts.Message, timeout time.Duration, logger *zap.Logger) []string {
	if logger == nil {
		logger = zap.NewNop()
	}
	var failed []string
	for _, msg := range msgs {
		msgCtx := ctx
		var cancel context.CancelFunc
		if timeout > 0 {
			msgCtx, cancel = context.WithTimeout(ctx, timeout)
		}
		err := consumer.Handle(msgCtx, msg)
		if cancel != nil {
			cancel()
		}
		if err != nil {
			observability.FromContext(ctx, logger).Warn("processor: message failed",
				zap.String("consumer", consumer.Name()),
				zap.String("message_id", msg.ID),
				zap.Error(err))
			failed = append(failed, msg.ID)
		}
	}
	return failed
}
