package payments

import (
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/paddle"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository"
	paymentsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

type Dependencies struct {
	Tx                  repository.Transactor
	Events              paymentsrepo.PaymentEventRepository
	Subscriptions       SubscriptionLister
	SubscriptionsWriter SubscriptionWriter
	Transactions        paymentsrepo.PaymentTransactionRepository
	Methods             paymentsrepo.PaymentMethodRepository
	Addresses           paymentsrepo.PaymentAddressRepository
	Paddle              paddle.Client
	Cache               services.UserCacheInvalidator
	SubscriptionCache   services.UserCacheInvalidator
	Telemetry           outcomeRecorder
	Environment         string
	Logger              *zap.Logger
}
