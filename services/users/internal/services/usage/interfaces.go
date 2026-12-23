package usage

import (
	"context"
	"time"

	"github.com/google/uuid"

	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	usagemodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/usage"
)

type Counter interface {
	ConsumeUsage(ctx context.Context, userID uuid.UUID, day time.Time, limit int) (usagemodels.UsageDecision, error)
	GetUsage(ctx context.Context, userID uuid.UUID, day time.Time, limit int) (usagemodels.Usage, error)
}

type Subscriptions interface {
	ListPaymentSubscriptionsForUser(ctx context.Context, userID uuid.UUID) ([]paymentmodels.PaymentSubscription, error)
}
