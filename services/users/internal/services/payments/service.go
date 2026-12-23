package payments

import (
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

func NewPaymentService(deps Dependencies) *PaymentService {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &PaymentService{
		tx:            deps.Tx,
		events:        deps.Events,
		subscriptions: deps.Subscriptions,
		subWriter:     deps.SubscriptionsWriter,
		transactions:  deps.Transactions,
		methods:       deps.Methods,
		addresses:     deps.Addresses,
		paddle:        deps.Paddle,
		cache:         deps.Cache,
		subCache:      deps.SubscriptionCache,
		telemetry:     deps.Telemetry,
		environment:   deps.Environment,
		logger:        deps.Logger,
	}
}

var _ services.PaymentService = (*PaymentService)(nil)
