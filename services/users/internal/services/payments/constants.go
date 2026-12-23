package payments

const (
	maxPaymentBatch   = 10000
	maxPaymentEvents  = 5
	maxOrphanAttempts = 50

	reasonUserNotResolved               = "user not resolved"
	reasonSubscriptionNotPresent        = "subscription not present yet"
	reasonAttemptsExhausted             = "attempts exhausted"
	reasonUnknownEventType              = "unknown event type"
	reasonSubscriptionOwnerMismatch     = "subscription owner mismatch"
	reasonTransactionOwnerMismatch      = "transaction owner mismatch"
	reasonCustomerOwnerMismatch         = "customer owner mismatch"
	reasonAddressCustomerMismatch       = "address customer mismatch"
	reasonPaymentMethodCustomerMismatch = "payment method customer mismatch"
	reasonStaleOccurrence               = "stale occurrence"

	statusReceived = "received"
	statusOrphan   = "orphan"
	statusFailed   = "failed"
	statusApplied  = "applied"
	statusStale    = "stale"
	statusIgnored  = "ignored"
	statusCanceled = "canceled"

	outcomeApplied  = "applied"
	outcomeStale    = "stale"
	outcomeIgnored  = "ignored"
	outcomeRetried  = "retried"
	outcomeOrphaned = "orphaned"
)

const (
	defaultTransactionPageSize = 20
	maxTransactionPageSize     = 100
	maxInvoiceContainsLength   = 100
)

var visibleTransactionStatuses = []string{"billed", "paid", "pending", "completed", "past_due", "canceled", "voided"}

var knownTransactionStatuses = map[string]bool{
	"draft": true, "ready": true, "billed": true, "paid": true,
	"pending": true, "completed": true, "past_due": true,
	"canceled": true, "voided": true,
}

const (
	eventSubscriptionCreated   = "subscription.created"
	eventSubscriptionUpdated   = "subscription.updated"
	eventSubscriptionActivated = "subscription.activated"
	eventSubscriptionCanceled  = "subscription.canceled"
	eventUserCancel            = "user.cancel_subscription"
)
