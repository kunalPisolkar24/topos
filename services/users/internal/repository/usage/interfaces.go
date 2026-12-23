package usage

import (
	"context"
	"time"

	"github.com/google/uuid"

	usagemodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/usage"
)

type UsageCounterRepository interface {
	ConsumeUsage(ctx context.Context, userID uuid.UUID, day time.Time, limit int) (usagemodels.UsageDecision, error)
	GetUsage(ctx context.Context, userID uuid.UUID, day time.Time, limit int) (usagemodels.Usage, error)
}
