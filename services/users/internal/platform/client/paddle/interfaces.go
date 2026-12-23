// Package paddle is the outbound client for the Paddle Billing API,
// spoken to over HTTPS with bearer auth.
package paddle

import (
	"context"
	"time"
)

type Client interface {
	GetInvoiceURL(ctx context.Context, environment, transactionID string) (InvoiceURL, error)
	GetPaymentMethod(ctx context.Context, environment, customerID, paymentMethodID string) (*PaymentMethod, error)
	GetUpdatePaymentMethodTransaction(ctx context.Context, environment, subscriptionID string) (string, error)
	UpdateAddress(ctx context.Context, environment, customerID, addressID string, update AddressUpdate) (Address, error)
	CancelSubscription(ctx context.Context, environment, subscriptionID, effectiveFrom string) (Subscription, error)
	PauseSubscription(ctx context.Context, environment, subscriptionID, effectiveFrom string, resumeAt time.Time, onResume string) (Subscription, error)
	ResumeSubscription(ctx context.Context, environment, subscriptionID, effectiveFrom, onResume string) (Subscription, error)
	RemoveScheduledChange(ctx context.Context, environment, subscriptionID string) (Subscription, error)
}
