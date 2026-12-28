package posts

import (
	"context"
	"time"

	"go.uber.org/zap"

	aiclient "github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/ai"
	contentclient "github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/content"
)

type ContentClient interface {
	GetPost(ctx context.Context, id string) (contentclient.Post, error)
	SetSummary(ctx context.Context, id, summary string, baseUpdatedAt time.Time) (bool, error)
	MarkSummaryFailed(ctx context.Context, id string, baseUpdatedAt time.Time) (bool, error)
}

type AIClient interface {
	CreateSummary(ctx context.Context, text string) (string, error)
	IndexPost(ctx context.Context, in aiclient.IndexInput, idempotencyKey string) error
	DeletePost(ctx context.Context, postID, idempotencyKey string) error
}

type Dependencies struct {
	Content ContentClient
	AI      AIClient
	Logger  *zap.Logger
}
