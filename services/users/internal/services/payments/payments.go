package payments

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/paddle"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository"
	paymentsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

type PaymentService struct {
	tx            repository.Transactor
	events        paymentsrepo.PaymentEventRepository
	subscriptions SubscriptionLister
	subWriter     SubscriptionWriter
	transactions  paymentsrepo.PaymentTransactionRepository
	methods       paymentsrepo.PaymentMethodRepository
	addresses     paymentsrepo.PaymentAddressRepository
	paddle        paddle.Client
	cache         services.UserCacheInvalidator
	subCache      services.UserCacheInvalidator
	telemetry     outcomeRecorder
	environment   string
	logger        *zap.Logger
}

func (s *PaymentService) IngestEvent(ctx context.Context, event paymentmodels.PaymentEvent) (bool, error) {
	if reason := validateIngestPayload(event); reason != "" {
		s.logger.Warn("services: ingest payment event rejected", zap.String("event_id", event.EventID), zap.String("event_type", event.EventType), zap.String("reason", reason))
		return false, services.ErrInvalidInput
	}
	if event.UserID == nil {
		event.Status = statusOrphan
	} else {
		event.Status = statusReceived
	}
	inserted, err := s.events.CreatePaymentEvent(ctx, event)
	if err != nil {
		return false, fmt.Errorf("services: ingest payment event: %w", err)
	}
	return inserted, nil
}

func (s *PaymentService) ProcessBatch(ctx context.Context, in services.ProcessBatchInput) (services.PaymentBatchResult, error) {
	batchLimit, lease := in.BatchLimit, in.Lease
	var result services.PaymentBatchResult
	if batchLimit < 1 || batchLimit > maxPaymentBatch || lease <= 0 {
		return result, services.ErrInvalidInput
	}
	for range batchLimit {
		event, claimed, err := s.claimOne(ctx, lease)
		if err != nil {
			return result, fmt.Errorf("services: process payment batch: %w", err)
		}
		if !claimed {
			break
		}
		outcome, userID, enrich, err := s.processClaimed(ctx, event)
		if err != nil {
			if markErr := s.markClaimFailed(ctx, event, err); markErr != nil {
				return result, fmt.Errorf("services: process payment batch: %w", markErr)
			}
			result.Retried++
			s.recordOutcome(outcomeRetried)
			continue
		}
		switch outcome {
		case outcomeApplied:
			result.Applied++
		case outcomeStale:
			result.Stale++
		case outcomeIgnored:
			result.Ignored++
		case outcomeRetried:
			result.Retried++
		case outcomeOrphaned:
			result.Orphaned++
		}
		if enrich != nil && outcome == outcomeApplied {
			s.enrichPaymentMethod(ctx, enrich)
		}
		if userID != nil {
			s.invalidate(ctx, *userID)
		}
		s.recordOutcome(outcome)
	}
	return result, nil
}

// claimOne commits the claim (attempt increment and claimed_at) in its own
// transaction so a failed or crashed processing attempt still counts and
// the row becomes reclaimable after the lease.
func (s *PaymentService) claimOne(ctx context.Context, lease time.Duration) (paymentmodels.PaymentEvent, bool, error) {
	var event paymentmodels.PaymentEvent
	err := s.tx.WithTx(ctx, func(tx repository.Repositories) error {
		claimed, err := tx.Events.ClaimPaymentEvents(ctx, 1, lease)
		if err != nil {
			return err
		}
		if len(claimed) == 0 {
			return errNoMoreEvents
		}
		event = claimed[0]
		return nil
	})
	if errors.Is(err, errNoMoreEvents) {
		return paymentmodels.PaymentEvent{}, false, nil
	}
	if err != nil {
		return paymentmodels.PaymentEvent{}, false, err
	}
	return event, true, nil
}

func (s *PaymentService) processClaimed(ctx context.Context, event paymentmodels.PaymentEvent) (string, *uuid.UUID, *paymentMethodEnrichment, error) {
	var outcome string
	var userID *uuid.UUID
	var enrich *paymentMethodEnrichment
	err := s.tx.WithTx(ctx, func(tx repository.Repositories) error {
		var procErr error
		outcome, userID, enrich, procErr = s.processEvent(ctx, tx, event)
		return procErr
	})
	if err != nil {
		return "", nil, nil, err
	}
	return outcome, userID, enrich, nil
}

// markClaimFailed records a generic processing failure against the claimed
// event so the batch can continue with the next event instead of stalling
// on the same claim every run.
func (s *PaymentService) markClaimFailed(ctx context.Context, event paymentmodels.PaymentEvent, cause error) error {
	return s.tx.WithTx(ctx, func(tx repository.Repositories) error {
		_, _, _, err := s.retry(ctx, tx, event, cause.Error(), outcomeRetried)
		return err
	})
}

func attemptCap(event paymentmodels.PaymentEvent) int {
	if isOrphanReason(event.LastError.String) {
		return maxOrphanAttempts
	}
	return maxPaymentEvents
}

func isOrphanReason(reason string) bool {
	return reason == reasonUserNotResolved || reason == reasonSubscriptionNotPresent
}

func (s *PaymentService) recordOutcome(outcome string) {
	if s.telemetry != nil && outcome != "" {
		s.telemetry.RecordPaymentEventOutcome(outcome)
	}
}

func (s *PaymentService) Sweep(ctx context.Context, in services.SweepInput) (int, error) {
	environment, batchLimit, sweepTime := in.Environment, in.BatchLimit, in.SweepTime
	if batchLimit < 1 || batchLimit > maxPaymentBatch || sweepTime.IsZero() {
		return 0, services.ErrInvalidInput
	}
	affected := make(map[uuid.UUID]struct{})
	canceled := 0
	err := s.tx.WithTx(ctx, func(tx repository.Repositories) error {
		rows, err := tx.Subscriptions.ListDuePaymentSubscriptions(ctx, environment, sweepTime, batchLimit)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if row.LastOccurredAt.After(sweepTime) {
				continue
			}
			canceledRow, err := tx.Subscriptions.SweepCancelPaymentSubscription(ctx, environment, row.SubscriptionID, sweepTime)
			if err != nil {
				return err
			}
			if canceledRow {
				affected[row.UserID] = struct{}{}
				canceled++
			}
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("services: sweep payment subscriptions: %w", err)
	}
	for id := range affected {
		s.invalidate(ctx, id)
	}
	return canceled, nil
}

func (s *PaymentService) Cleanup(ctx context.Context, in services.CleanupInput) (int, error) {
	olderThan, batchLimit := in.OlderThan, in.BatchLimit
	if batchLimit < 1 || batchLimit > maxPaymentBatch || olderThan <= 0 {
		return 0, services.ErrInvalidInput
	}
	deleted, err := s.events.CleanupPaymentEvents(ctx, olderThan, batchLimit)
	if err != nil {
		return 0, fmt.Errorf("services: cleanup payment events: %w", err)
	}
	return deleted, nil
}

func (s *PaymentService) invalidate(ctx context.Context, id uuid.UUID) {
	if s.cache != nil {
		if err := s.cache.Invalidate(ctx, id); err != nil {
			s.logger.Warn("services: payment cache invalidation failed", zap.Error(err), zap.String("user_id", id.String()))
		}
	}
	if s.subCache != nil {
		if err := s.subCache.Invalidate(ctx, id); err != nil {
			s.logger.Warn("services: subscription cache invalidation failed", zap.Error(err), zap.String("user_id", id.String()))
		}
	}
}

func (s *PaymentService) processEvent(ctx context.Context, tx repository.Repositories, event paymentmodels.PaymentEvent) (string, *uuid.UUID, *paymentMethodEnrichment, error) {
	if event.Attempts >= attemptCap(event) {
		reason := reasonAttemptsExhausted
		if event.LastError.Valid && event.LastError.String != "" {
			reason = fmt.Sprintf("%s: %s", reasonAttemptsExhausted, event.LastError.String)
		}
		if err := tx.Events.SetPaymentEventStatus(ctx, event.EventID, statusIgnored, reason); err != nil {
			return "", nil, nil, err
		}
		return outcomeIgnored, event.UserID, nil, nil
	}

	parsed, err := parsePaddleEvent(event.Payload)
	if err != nil {
		return s.retry(ctx, tx, event, "malformed payload", outcomeRetried)
	}

	customerKeyed := strings.HasPrefix(event.EventType, "address.") || strings.HasPrefix(event.EventType, "payment_method.")
	var userID *uuid.UUID
	if customerKeyed {
		userID = event.UserID
	} else {
		userID, err = s.resolveUser(ctx, tx, event, parsed)
		if err != nil {
			return "", nil, nil, err
		}
		if userID == nil {
			return s.retry(ctx, tx, event, reasonUserNotResolved, outcomeOrphaned)
		}
	}

	var outcome string
	var enrich *paymentMethodEnrichment
	err = tx.WithSavepoint(ctx, func(sp repository.Repositories) error {
		switch {
		case strings.HasPrefix(event.EventType, "address."):
			outcome, err = s.applyAddress(ctx, sp, event, parsed)
		case strings.HasPrefix(event.EventType, "payment_method."):
			outcome, enrich, err = s.applyPaymentMethod(ctx, sp, event, parsed)
		case isSubscriptionEvent(event.EventType):
			outcome, err = s.applySubscription(ctx, sp, event, parsed, userID)
		case strings.HasPrefix(event.EventType, "transaction."):
			outcome, enrich, err = s.applyTransaction(ctx, sp, event, parsed, userID)
		case strings.HasPrefix(event.EventType, "customer."):
			outcome, err = s.applyCustomer(ctx, sp, event, parsed, userID)
		default:
			if err := sp.Events.SetPaymentEventStatus(ctx, event.EventID, statusIgnored, reasonUnknownEventType); err != nil {
				return err
			}
			outcome = outcomeIgnored
		}
		return err
	})
	if err != nil {
		if isDomainError(err) {
			return s.retry(ctx, tx, event, err.Error(), outcomeRetried)
		}
		return "", userID, nil, err
	}
	if outcome == outcomeStale || outcome == outcomeIgnored || outcome == outcomeRetried || outcome == outcomeOrphaned {
		return outcome, userID, nil, nil
	}
	if err := tx.Events.MarkPaymentEventApplied(ctx, event.EventID, time.Now().UTC()); err != nil {
		return "", nil, nil, err
	}
	return outcomeApplied, userID, enrich, nil
}

func isDomainError(err error) bool {
	return errors.Is(err, models.ErrNotFound) || errors.Is(err, models.ErrConflict)
}

func (s *PaymentService) resolveUser(ctx context.Context, tx repository.Repositories, event paymentmodels.PaymentEvent, parsed paddleEvent) (*uuid.UUID, error) {
	if event.UserID != nil {
		return event.UserID, nil
	}
	if parsed.UserID != "" {
		if id, err := uuid.Parse(parsed.UserID); err == nil {
			return &id, nil
		}
	}
	if event.CustomerID.Valid {
		customer, err := tx.Customers.GetPaymentCustomer(ctx, event.Environment, event.CustomerID.String)
		if err == nil {
			id := customer.UserID
			return &id, nil
		}
		if !errors.Is(err, models.ErrNotFound) {
			return nil, err
		}
	}
	return nil, nil
}

func (s *PaymentService) applySubscription(ctx context.Context, tx repository.Repositories, event paymentmodels.PaymentEvent, parsed paddleEvent, userID *uuid.UUID) (string, error) {
	subscriptionID := firstNonEmpty(parsed.SubscriptionID, event.SubscriptionID.String)
	if subscriptionID == "" {
		outcome, _, _, err := s.retry(ctx, tx, event, "missing subscription id", outcomeRetried)
		return outcome, err
	}

	desired := parsed.Status
	if event.EventType == eventSubscriptionCanceled || event.EventType == eventUserCancel {
		desired = statusCanceled
	}

	current, err := tx.Subscriptions.GetPaymentSubscription(ctx, event.Environment, subscriptionID)
	if err != nil && !errors.Is(err, models.ErrNotFound) {
		return "", err
	}

	if errors.Is(err, models.ErrNotFound) {
		if desired != paymentmodels.SubscriptionStatusActive && desired != paymentmodels.SubscriptionStatusTrialing && !strings.HasSuffix(event.EventType, ".imported") {
			outcome, _, _, err := s.retry(ctx, tx, event, reasonSubscriptionNotPresent, outcomeOrphaned)
			return outcome, err
		}
		current = paymentmodels.PaymentSubscription{
			Environment:    event.Environment,
			SubscriptionID: subscriptionID,
			UserID:         *userID,
			Status:         desired,
		}
	} else {
		if current.UserID != *userID {
			if err := tx.Events.SetPaymentEventStatus(ctx, event.EventID, statusIgnored, reasonSubscriptionOwnerMismatch); err != nil {
				return "", err
			}
			return outcomeIgnored, nil
		}
		if isStaleOccurrence(event.OccurredAt, current.LastOccurredAt) {
			if err := tx.Events.SetPaymentEventStatus(ctx, event.EventID, statusStale, reasonStaleOccurrence); err != nil {
				return "", err
			}
			return outcomeStale, nil
		}
		if !validTransition(current.Status, desired) {
			reason := fmt.Sprintf("invalid subscription transition: %s -> %s", current.Status, desired)
			if err := tx.Events.SetPaymentEventStatus(ctx, event.EventID, statusIgnored, reason); err != nil {
				return "", err
			}
			return outcomeIgnored, nil
		}
	}

	current.UserID = *userID
	if parsed.CustomerID != "" {
		current.CustomerID = sql.NullString{String: parsed.CustomerID, Valid: true}
	}
	if parsed.PriceID != "" {
		current.PriceID = sql.NullString{String: parsed.PriceID, Valid: true}
	}
	if parsed.AddressID != "" {
		current.AddressID = sql.NullString{String: parsed.AddressID, Valid: true}
	}
	if parsed.CurrencyCode != "" {
		current.CurrencyCode = sql.NullString{String: parsed.CurrencyCode, Valid: true}
	}
	current.Status = desired
	current.ScheduledAction = sql.NullString{String: parsed.ScheduledAction, Valid: parsed.ScheduledAction != ""}
	current.ScheduledEffectiveAt = nullTimeValue(parsed.ScheduledEffectiveAt)
	current.ScheduledResumeAt = nullTimeValue(parsed.ScheduledResumeAt)
	switch {
	case event.EventType == eventUserCancel:
		at := event.OccurredAt
		if !parsed.CanceledAt.IsZero() {
			at = parsed.CanceledAt
		}
		current.CancelRequestedAt = nullTimeValue(at)
	case parsed.ScheduledAction == paymentmodels.ScheduledActionCancel:
		if !current.CancelRequestedAt.Valid {
			current.CancelRequestedAt = nullTimeValue(event.OccurredAt)
		}
	default:
		current.CancelRequestedAt = sql.NullTime{}
	}
	if !parsed.CurrentPeriodStart.IsZero() {
		current.CurrentPeriodStart = nullTimeValue(parsed.CurrentPeriodStart)
	}
	if !parsed.CurrentPeriodEnd.IsZero() {
		current.CurrentPeriodEnd = nullTimeValue(parsed.CurrentPeriodEnd)
	}
	current.NextBilledAt = nullTimeValue(parsed.NextBilledAt)
	if desired == paymentmodels.SubscriptionStatusPaused {
		if !parsed.PausedAt.IsZero() {
			current.PausedAt = nullTimeValue(parsed.PausedAt)
		} else {
			current.PausedAt = nullTimeValue(event.OccurredAt)
		}
	} else {
		current.PausedAt = sql.NullTime{}
	}
	if !parsed.StartedAt.IsZero() {
		current.StartedAt = nullTimeValue(parsed.StartedAt)
	}
	if desired == statusCanceled {
		at := event.OccurredAt
		if !parsed.CanceledAt.IsZero() {
			at = parsed.CanceledAt
		}
		current.CanceledAt = nullTimeValue(at)
	} else {
		current.CanceledAt = sql.NullTime{}
	}
	current.LastEventID = event.EventID
	current.LastOccurredAt = event.OccurredAt
	if err := tx.Subscriptions.UpsertPaymentSubscription(ctx, current); err != nil {
		return "", err
	}
	if current.CustomerID.Valid && current.CustomerID.String != "" {
		if err := s.linkSubscriptionCustomer(ctx, tx, event, parsed, userID, current.CustomerID.String); err != nil {
			return "", err
		}
	}
	return outcomeApplied, nil
}

func (s *PaymentService) linkSubscriptionCustomer(ctx context.Context, tx repository.Repositories, event paymentmodels.PaymentEvent, parsed paddleEvent, userID *uuid.UUID, customerID string) error {
	existing, err := tx.Customers.GetPaymentCustomer(ctx, event.Environment, customerID)
	found := err == nil
	if err != nil && !errors.Is(err, models.ErrNotFound) {
		return err
	}
	if found && existing.UserID != *userID {
		return nil
	}
	customer := existing
	customer.Environment = event.Environment
	customer.CustomerID = customerID
	customer.UserID = *userID
	if parsed.Email != "" {
		customer.Email = nullableStringValue(parsed.Email)
	}
	customer.LastEventID = event.EventID
	customer.LastOccurredAt = event.OccurredAt
	return tx.Customers.UpsertPaymentCustomer(ctx, customer)
}

func (s *PaymentService) applyTransaction(ctx context.Context, tx repository.Repositories, event paymentmodels.PaymentEvent, parsed paddleEvent, userID *uuid.UUID) (string, *paymentMethodEnrichment, error) {
	transactionID := firstNonEmpty(parsed.TransactionID, event.TransactionID.String)
	if transactionID == "" || parsed.Status == "" || parsed.CurrencyCode == "" {
		outcome, _, _, err := s.retry(ctx, tx, event, "incomplete transaction event", outcomeRetried)
		return outcome, nil, err
	}
	existing, err := tx.Transactions.GetPaymentTransaction(ctx, event.Environment, transactionID)
	found := err == nil
	if err != nil && !errors.Is(err, models.ErrNotFound) {
		return "", nil, err
	}
	if found {
		if isStaleOccurrence(event.OccurredAt, existing.LastOccurredAt) {
			if err := tx.Events.SetPaymentEventStatus(ctx, event.EventID, statusStale, reasonStaleOccurrence); err != nil {
				return "", nil, err
			}
			return outcomeStale, nil, nil
		}
		if existing.UserID != nil && userID != nil && *existing.UserID != *userID {
			if err := tx.Events.SetPaymentEventStatus(ctx, event.EventID, statusIgnored, reasonTransactionOwnerMismatch); err != nil {
				return "", nil, err
			}
			return outcomeIgnored, nil, nil
		}
	}
	transaction := paymentmodels.PaymentTransaction{
		Environment:    event.Environment,
		TransactionID:  transactionID,
		UserID:         userID,
		SubscriptionID: nullableStringValue(parsed.SubscriptionID),
		CustomerID:     nullableStringValue(parsed.CustomerID),
		AddressID:      nullableStringValue(parsed.AddressID),
		Status:         parsed.Status,
		Origin:         nullableStringValue(parsed.Origin),
		InvoiceNumber:  nullableStringValue(parsed.InvoiceNumber),
		CurrencyCode:   parsed.CurrencyCode,
		SubtotalMinor:  parsed.SubtotalMinor,
		DiscountMinor:  parsed.DiscountMinor,
		TaxMinor:       parsed.TaxMinor,
		TotalMinor:     parsed.TotalMinor,
		BilledAt:       nullTimeValue(parsed.BilledAt),
		LastEventID:    event.EventID,
		LastOccurredAt: event.OccurredAt,
	}
	if !transaction.BilledAt.Valid {
		transaction.BilledAt = nullTimeValue(event.OccurredAt)
	}
	if err := tx.Transactions.UpsertPaymentTransaction(ctx, transaction); err != nil {
		return "", nil, err
	}
	enrich := s.upsertTransactionPaymentMethods(ctx, tx, event, parsed)
	return outcomeApplied, enrich, nil
}

func (s *PaymentService) upsertTransactionPaymentMethods(ctx context.Context, tx repository.Repositories, event paymentmodels.PaymentEvent, parsed paddleEvent) *paymentMethodEnrichment {
	if parsed.CustomerID == "" {
		return nil
	}
	var enrich *paymentMethodEnrichment
	for _, payment := range parsed.Payments {
		if payment.PaymentMethodID == "" || payment.Type == "" {
			continue
		}
		// Failed attempts can carry a declined card that was never saved on file.
		if payment.Status == "error" || payment.Status == "failed" || payment.Status == "declined" {
			continue
		}
		existing, err := tx.Methods.GetPaymentMethod(ctx, event.Environment, payment.PaymentMethodID)
		found := err == nil
		if err != nil && !errors.Is(err, models.ErrNotFound) {
			s.logger.Warn("services: transaction payment method read failed", zap.Error(err), zap.String("payment_method_id", payment.PaymentMethodID))
			continue
		}
		if found && existing.CustomerID != parsed.CustomerID {
			continue
		}
		occurredAt := event.OccurredAt
		if found && isStaleOccurrence(occurredAt, existing.LastOccurredAt) {
			continue
		}
		method := existing
		method.Environment = event.Environment
		method.PaymentMethodID = payment.PaymentMethodID
		method.CustomerID = parsed.CustomerID
		if parsed.AddressID != "" {
			method.AddressID = nullableStringValue(parsed.AddressID)
		}
		method.Type = payment.Type
		if payment.CardBrand != "" {
			method.Brand = nullableStringValue(payment.CardBrand)
		}
		if payment.CardLast4 != "" {
			method.Last4 = nullableStringValue(payment.CardLast4)
		}
		if payment.CardExpiryMonth != 0 {
			method.ExpiryMonth = payment.CardExpiryMonth
		}
		if payment.CardExpiryYear != 0 {
			method.ExpiryYear = payment.CardExpiryYear
		}
		if payment.PaypalEmail != "" {
			method.PaypalEmail = nullableStringValue(payment.PaypalEmail)
		}
		method.Status = paymentmodels.PaymentMethodStatusActive
		if !payment.CreatedAt.IsZero() {
			method.SavedAt = nullTimeValue(payment.CreatedAt)
		} else if !method.SavedAt.Valid {
			method.SavedAt = nullTimeValue(event.OccurredAt)
		}
		method.LastEventID = event.EventID
		method.LastOccurredAt = event.OccurredAt
		if err := tx.Methods.UpsertPaymentMethod(ctx, method); err != nil {
			s.logger.Warn("services: transaction payment method write failed", zap.Error(err), zap.String("payment_method_id", payment.PaymentMethodID))
			continue
		}
		if (method.Type == "card" && !method.Brand.Valid) || (method.Type == "paypal" && !method.PaypalEmail.Valid) {
			enrich = &paymentMethodEnrichment{
				environment:     event.Environment,
				customerID:      parsed.CustomerID,
				paymentMethodID: payment.PaymentMethodID,
			}
		}
	}
	return enrich
}

func (s *PaymentService) applyCustomer(ctx context.Context, tx repository.Repositories, event paymentmodels.PaymentEvent, parsed paddleEvent, userID *uuid.UUID) (string, error) {
	customerID := firstNonEmpty(parsed.CustomerID, event.CustomerID.String)
	if customerID == "" {
		outcome, _, _, err := s.retry(ctx, tx, event, "missing customer id", outcomeRetried)
		return outcome, err
	}
	existing, err := tx.Customers.GetPaymentCustomer(ctx, event.Environment, customerID)
	found := err == nil
	if err != nil && !errors.Is(err, models.ErrNotFound) {
		return "", err
	}
	if found {
		if isStaleOccurrence(event.OccurredAt, existing.LastOccurredAt) {
			if err := tx.Events.SetPaymentEventStatus(ctx, event.EventID, statusStale, reasonStaleOccurrence); err != nil {
				return "", err
			}
			return outcomeStale, nil
		}
		if existing.UserID != *userID {
			if err := tx.Events.SetPaymentEventStatus(ctx, event.EventID, statusIgnored, reasonCustomerOwnerMismatch); err != nil {
				return "", err
			}
			return outcomeIgnored, nil
		}
	}
	customer := paymentmodels.PaymentCustomer{
		Environment:    event.Environment,
		CustomerID:     customerID,
		UserID:         *userID,
		Email:          nullableStringValue(parsed.Email),
		Status:         nullableStringValue(parsed.Status),
		LastEventID:    event.EventID,
		LastOccurredAt: event.OccurredAt,
	}
	if err := tx.Customers.UpsertPaymentCustomer(ctx, customer); err != nil {
		return "", err
	}
	return outcomeApplied, nil
}

func (s *PaymentService) applyAddress(ctx context.Context, tx repository.Repositories, event paymentmodels.PaymentEvent, parsed paddleEvent) (string, error) {
	addressID := parsed.AddressID
	customerID := firstNonEmpty(parsed.CustomerID, event.CustomerID.String)
	if addressID == "" || customerID == "" || parsed.CountryCode == "" {
		outcome, _, _, err := s.retry(ctx, tx, event, "incomplete address event", outcomeRetried)
		return outcome, err
	}
	existing, err := tx.Addresses.GetPaymentAddress(ctx, event.Environment, addressID)
	if err != nil && !errors.Is(err, models.ErrNotFound) {
		return "", err
	}
	if err == nil && isStaleOccurrence(event.OccurredAt, existing.LastOccurredAt) {
		if err := tx.Events.SetPaymentEventStatus(ctx, event.EventID, statusStale, reasonStaleOccurrence); err != nil {
			return "", err
		}
		return outcomeStale, nil
	}
	if err == nil && existing.CustomerID != customerID {
		if err := tx.Events.SetPaymentEventStatus(ctx, event.EventID, statusIgnored, reasonAddressCustomerMismatch); err != nil {
			return "", err
		}
		return outcomeIgnored, nil
	}
	address := paymentmodels.PaymentAddress{
		Environment:    event.Environment,
		AddressID:      addressID,
		CustomerID:     customerID,
		CountryCode:    parsed.CountryCode,
		FirstLine:      nullableStringValue(parsed.FirstLine),
		SecondLine:     nullableStringValue(parsed.SecondLine),
		Region:         nullableStringValue(parsed.Region),
		City:           nullableStringValue(parsed.City),
		PostalCode:     nullableStringValue(parsed.PostalCode),
		Description:    nullableStringValue(parsed.Description),
		Status:         nullableStringValue(parsed.AddressStatus),
		LastEventID:    event.EventID,
		LastOccurredAt: event.OccurredAt,
	}
	if err := tx.Addresses.UpsertPaymentAddress(ctx, address); err != nil {
		return "", err
	}
	return outcomeApplied, nil
}

func (s *PaymentService) applyPaymentMethod(ctx context.Context, tx repository.Repositories, event paymentmodels.PaymentEvent, parsed paddleEvent) (string, *paymentMethodEnrichment, error) {
	paymentMethodID := parsed.PaymentMethodID
	customerID := firstNonEmpty(parsed.CustomerID, event.CustomerID.String)
	deleted := event.EventType == "payment_method.deleted"
	if paymentMethodID == "" || customerID == "" || (!deleted && parsed.PaymentMethodType == "") {
		outcome, _, _, err := s.retry(ctx, tx, event, "incomplete payment method event", outcomeRetried)
		return outcome, nil, err
	}
	existing, err := tx.Methods.GetPaymentMethod(ctx, event.Environment, paymentMethodID)
	found := err == nil
	if err != nil && !errors.Is(err, models.ErrNotFound) {
		return "", nil, err
	}
	if found && isStaleOccurrence(event.OccurredAt, existing.LastOccurredAt) {
		if err := tx.Events.SetPaymentEventStatus(ctx, event.EventID, statusStale, reasonStaleOccurrence); err != nil {
			return "", nil, err
		}
		return outcomeStale, nil, nil
	}
	if found && existing.CustomerID != customerID {
		if err := tx.Events.SetPaymentEventStatus(ctx, event.EventID, statusIgnored, reasonPaymentMethodCustomerMismatch); err != nil {
			return "", nil, err
		}
		return outcomeIgnored, nil, nil
	}

	var method paymentmodels.PaymentMethod
	if found {
		method = existing
	}
	method.Environment = event.Environment
	method.PaymentMethodID = paymentMethodID
	method.CustomerID = customerID
	if parsed.AddressID != "" {
		method.AddressID = nullableStringValue(parsed.AddressID)
	}
	if parsed.PaymentMethodType != "" {
		method.Type = parsed.PaymentMethodType
	}
	if parsed.CardBrand != "" {
		method.Brand = nullableStringValue(parsed.CardBrand)
	}
	if parsed.CardLast4 != "" {
		method.Last4 = nullableStringValue(parsed.CardLast4)
	}
	if parsed.CardExpiryMonth != 0 {
		method.ExpiryMonth = parsed.CardExpiryMonth
	}
	if parsed.CardExpiryYear != 0 {
		method.ExpiryYear = parsed.CardExpiryYear
	}
	if parsed.PaypalEmail != "" {
		method.PaypalEmail = nullableStringValue(parsed.PaypalEmail)
	}
	if parsed.PaymentMethodOrigin != "" {
		method.Origin = nullableStringValue(parsed.PaymentMethodOrigin)
	}
	if deleted {
		method.Status = "deleted"
	} else {
		method.Status = paymentmodels.PaymentMethodStatusActive
	}
	if !parsed.SavedAt.IsZero() {
		method.SavedAt = nullTimeValue(parsed.SavedAt)
	} else if !method.SavedAt.Valid {
		method.SavedAt = nullTimeValue(event.OccurredAt)
	}
	method.LastEventID = event.EventID
	method.LastOccurredAt = event.OccurredAt
	if err := tx.Methods.UpsertPaymentMethod(ctx, method); err != nil {
		return "", nil, err
	}

	var enrich *paymentMethodEnrichment
	if !deleted && ((method.Type == "card" && !method.Brand.Valid) || (method.Type == "paypal" && !method.PaypalEmail.Valid)) {
		enrich = &paymentMethodEnrichment{
			environment:     event.Environment,
			customerID:      customerID,
			paymentMethodID: paymentMethodID,
		}
	}
	return outcomeApplied, enrich, nil
}

func (s *PaymentService) enrichPaymentMethod(ctx context.Context, ref *paymentMethodEnrichment) {
	if s.paddle == nil || ref == nil {
		return
	}
	fetched, err := s.paddle.GetPaymentMethod(ctx, ref.environment, ref.customerID, ref.paymentMethodID)
	if err != nil {
		s.logger.Warn("services: payment method enrichment fetch failed", zap.Error(err), zap.String("payment_method_id", ref.paymentMethodID))
		return
	}
	current, err := s.methods.GetPaymentMethod(ctx, ref.environment, ref.paymentMethodID)
	if err != nil {
		s.logger.Warn("services: payment method enrichment read failed", zap.Error(err), zap.String("payment_method_id", ref.paymentMethodID))
		return
	}
	if current.Status == "deleted" {
		return
	}
	changed := false
	if !current.Brand.Valid && fetched.Brand != "" {
		current.Brand = nullableStringValue(fetched.Brand)
		changed = true
	}
	if !current.Last4.Valid && fetched.Last4 != "" {
		current.Last4 = nullableStringValue(fetched.Last4)
		changed = true
	}
	if current.ExpiryMonth == 0 && fetched.ExpiryMonth != 0 {
		current.ExpiryMonth = fetched.ExpiryMonth
		changed = true
	}
	if current.ExpiryYear == 0 && fetched.ExpiryYear != 0 {
		current.ExpiryYear = fetched.ExpiryYear
		changed = true
	}
	if !current.PaypalEmail.Valid && fetched.PaypalEmail != "" {
		current.PaypalEmail = nullableStringValue(fetched.PaypalEmail)
		changed = true
	}
	if !current.AddressID.Valid && fetched.AddressID != "" {
		current.AddressID = nullableStringValue(fetched.AddressID)
		changed = true
	}
	if current.Type == "" && fetched.Type != "" {
		current.Type = fetched.Type
		changed = true
	}
	if !changed {
		return
	}
	if err := s.methods.UpsertPaymentMethod(ctx, current); err != nil {
		s.logger.Warn("services: payment method enrichment write failed", zap.Error(err), zap.String("payment_method_id", ref.paymentMethodID))
	}
}

func isStaleOccurrence(occurredAt, lastOccurredAt time.Time) bool {
	return !lastOccurredAt.IsZero() && !lastOccurredAt.Before(occurredAt)
}

func (s *PaymentService) retry(ctx context.Context, tx repository.Repositories, event paymentmodels.PaymentEvent, reason, outcome string) (string, *uuid.UUID, *paymentMethodEnrichment, error) {
	next := time.Now().UTC().Add(retryDelayFor(reason, event.Attempts))
	if err := tx.Events.MarkPaymentEventFailed(ctx, event.EventID, reason, next); err != nil {
		return "", nil, nil, err
	}
	return outcome, event.UserID, nil, nil
}

func nullableStringValue(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func nullTimeValue(value time.Time) sql.NullTime {
	return sql.NullTime{Time: value, Valid: !value.IsZero()}
}
