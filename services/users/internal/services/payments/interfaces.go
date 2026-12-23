package payments

import (
	"context"

	"github.com/google/uuid"

	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
)

// outcomeRecorder is the telemetry seam ProcessBatch records outcomes on.
type outcomeRecorder interface {
	RecordPaymentEventOutcome(outcome string)
}

type SubscriptionLister interface {
	ListPaymentSubscriptionsForUser(ctx context.Context, userID uuid.UUID) ([]paymentmodels.PaymentSubscription, error)
}

type SubscriptionWriter interface {
	UpsertPaymentSubscription(ctx context.Context, subscription paymentmodels.PaymentSubscription) error
}
