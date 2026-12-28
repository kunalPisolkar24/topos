package userinteractions

import (
	"context"

	"go.uber.org/zap"

	aiclient "github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/ai"
)

type AIClient interface {
	RecordInteraction(ctx context.Context, in aiclient.InteractionInput, idempotencyKey string) error
}

type Dependencies struct {
	AI     AIClient
	Logger *zap.Logger
}
