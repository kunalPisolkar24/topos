package stub

import (
	"context"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
)

type Stub struct {
	logger *zap.Logger
}

func NewStub(logger *zap.Logger) *Stub {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Stub{logger: logger}
}

func (s *Stub) Name() string { return "stub" }

func (s *Stub) Handle(_ context.Context, msg contracts.Message) error {
	s.logger.Info("kafka: stub consumer handled message",
		zap.String("topic", msg.Topic),
		zap.Int("partition", msg.Partition),
		zap.Int64("offset", msg.Offset),
		zap.ByteString("key", msg.Key),
		zap.Int("value_bytes", len(msg.Value)),
		zap.Any("headers", msg.Headers))
	return nil
}
