package cache

import (
	"context"

	"github.com/google/uuid"

	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
)

type SubscriptionLister interface {
	ListPaymentSubscriptionsForUser(ctx context.Context, userID uuid.UUID) ([]paymentmodels.PaymentSubscription, error)
}
