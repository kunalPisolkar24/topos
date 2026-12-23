package payments

import paymentsv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/users/payments"

const (
	SubscriptionEffectiveFrom_SUBSCRIPTION_EFFECTIVE_FROM_UNSPECIFIED         = paymentsv1.SubscriptionEffectiveFrom_SUBSCRIPTION_EFFECTIVE_FROM_UNSPECIFIED
	SubscriptionEffectiveFrom_SUBSCRIPTION_EFFECTIVE_FROM_NEXT_BILLING_PERIOD = paymentsv1.SubscriptionEffectiveFrom_SUBSCRIPTION_EFFECTIVE_FROM_NEXT_BILLING_PERIOD
	SubscriptionEffectiveFrom_SUBSCRIPTION_EFFECTIVE_FROM_IMMEDIATELY         = paymentsv1.SubscriptionEffectiveFrom_SUBSCRIPTION_EFFECTIVE_FROM_IMMEDIATELY
	OnResume_ON_RESUME_UNSPECIFIED                                            = paymentsv1.OnResume_ON_RESUME_UNSPECIFIED
	OnResume_ON_RESUME_START_NEW_BILLING_PERIOD                               = paymentsv1.OnResume_ON_RESUME_START_NEW_BILLING_PERIOD
	OnResume_ON_RESUME_CONTINUE_EXISTING_BILLING_PERIOD                       = paymentsv1.OnResume_ON_RESUME_CONTINUE_EXISTING_BILLING_PERIOD
)
