package payments

import "errors"

var (
	ErrInvoiceUnavailable = errors.New("payments: invoice unavailable")
	ErrSubscriptionLocked = errors.New("payments: subscription state does not allow this operation")
	errNoMoreEvents       = errors.New("services: no more payment events")
)
