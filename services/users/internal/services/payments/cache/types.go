package cache

import paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"

type envelope struct {
	Version       int                                 `json:"v"`
	Subscriptions []paymentmodels.PaymentSubscription `json:"subscriptions"`
}
