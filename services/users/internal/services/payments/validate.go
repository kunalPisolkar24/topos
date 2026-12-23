package payments

import (
	"strings"
	"time"

	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
)

// validateIngestPayload checks only stateless structure: the payload parses,
// its envelope agrees with the request envelope, and handled event types
// carry the fields processing deterministically requires. State-dependent
// rules (existence, staleness, transitions) stay in ProcessBatch. The
// returned reason is a fixed category for logs; empty means acceptable.
func validateIngestPayload(event paymentmodels.PaymentEvent) string {
	if event.OccurredAt.IsZero() {
		return "missing_occurred_at"
	}
	if event.OccurredAt.After(time.Now().Add(5 * time.Minute)) {
		return "future_occurred_at"
	}
	parsed, err := parsePaddleEvent(event.Payload)
	if err != nil {
		return "malformed_payload"
	}
	if parsed.EventID != "" && parsed.EventID != event.EventID {
		return "envelope_mismatch"
	}
	if parsed.EventType != "" && parsed.EventType != event.EventType {
		return "envelope_mismatch"
	}
	if parsed.OccurredAt != "" {
		occurred, err := parseEnvelopeTime(parsed.OccurredAt)
		if err != nil {
			return "bad_occurred_at"
		}
		if !occurred.Equal(event.OccurredAt) {
			return "envelope_mismatch"
		}
	}

	switch {
	case isSubscriptionEvent(event.EventType):
		if firstNonEmpty(parsed.SubscriptionID, event.SubscriptionID.String) == "" {
			return "missing_subscription_id"
		}
		if parsed.Status == "" && !isDerivedCanceled(event.EventType) {
			return "missing_status"
		}
	case strings.HasPrefix(event.EventType, "transaction."):
		if firstNonEmpty(parsed.TransactionID, event.TransactionID.String) == "" {
			return "missing_transaction_id"
		}
		if parsed.Status == "" {
			return "missing_status"
		}
		if parsed.CurrencyCode == "" {
			return "missing_currency"
		}
	case strings.HasPrefix(event.EventType, "customer."):
		if firstNonEmpty(parsed.CustomerID, event.CustomerID.String) == "" {
			return "missing_customer_id"
		}
	case strings.HasPrefix(event.EventType, "address."):
		if parsed.AddressID == "" {
			return "missing_address_id"
		}
		if firstNonEmpty(parsed.CustomerID, event.CustomerID.String) == "" {
			return "missing_customer_id"
		}
		if parsed.CountryCode == "" {
			return "missing_country_code"
		}
	case strings.HasPrefix(event.EventType, "payment_method."):
		if parsed.PaymentMethodID == "" {
			return "missing_payment_method_id"
		}
		if firstNonEmpty(parsed.CustomerID, event.CustomerID.String) == "" {
			return "missing_customer_id"
		}
		if event.EventType != "payment_method.deleted" && parsed.PaymentMethodType == "" {
			return "missing_payment_method_type"
		}
	}
	return ""
}

func isDerivedCanceled(eventType string) bool {
	return eventType == eventSubscriptionCanceled || eventType == eventUserCancel
}

func parseEnvelopeTime(raw string) (time.Time, error) {
	if parsed, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return parsed, nil
	}
	return time.Parse(time.RFC3339, raw)
}
