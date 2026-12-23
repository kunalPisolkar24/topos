package paddle

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"
)

var errNotConfigured = errors.New("paddle client not configured")

func unavailable() error {
	return connect.NewError(connect.CodeUnavailable, errNotConfigured)
}

// Null is the client installed when no Paddle API key is configured.
type Null struct{}

func (Null) GetInvoiceURL(context.Context, string, string) (InvoiceURL, error) {
	return InvoiceURL{}, unavailable()
}

func (Null) GetPaymentMethod(context.Context, string, string, string) (*PaymentMethod, error) {
	return nil, unavailable()
}

func (Null) GetUpdatePaymentMethodTransaction(context.Context, string, string) (string, error) {
	return "", unavailable()
}

func (Null) UpdateAddress(context.Context, string, string, string, AddressUpdate) (Address, error) {
	return Address{}, unavailable()
}

func (Null) CancelSubscription(context.Context, string, string, string) (Subscription, error) {
	return Subscription{}, unavailable()
}

func (Null) PauseSubscription(context.Context, string, string, string, time.Time, string) (Subscription, error) {
	return Subscription{}, unavailable()
}

func (Null) ResumeSubscription(context.Context, string, string, string, string) (Subscription, error) {
	return Subscription{}, unavailable()
}

func (Null) RemoveScheduledChange(context.Context, string, string) (Subscription, error) {
	return Subscription{}, unavailable()
}
