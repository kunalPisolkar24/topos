package payments

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/usersclient"
)

// Payments ingests payment events into the users service.
type Payments struct {
	client      *usersclient.Client
	environment string
	logger      *zap.Logger
}

func NewPayments(client *usersclient.Client, environment string, logger *zap.Logger) *Payments {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Payments{client: client, environment: environment, logger: logger}
}

func (p *Payments) Name() string { return consumerName }

// Handle acks permanently invalid messages instead of returning them for
// redelivery: an unmappable message, or one users rejected as structurally
// invalid, fails identically on every retry and would otherwise block its
// FIFO group until the receive budget sends it to the DLQ.
func (p *Payments) Handle(ctx context.Context, msg contracts.Message) error {
	request, err := mapMessage(msg, p.environment, p.logger)
	if err != nil {
		p.logger.Warn("payments: dropping unmappable message",
			zap.String("message_id", msg.ID),
			zap.Error(err))
		return nil
	}
	_, err = p.client.IngestEvent(ctx, request)
	if errors.Is(err, usersclient.ErrInvalidArgument) {
		p.logger.Warn("payments: dropping event rejected as invalid by users",
			zap.String("message_id", msg.ID),
			zap.String("event_id", request.EventID),
			zap.Error(err))
		return nil
	}
	return err
}
