package payments_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/paddle"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	paymentsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/payments"
)

type fakeRepo struct {
	mu              sync.Mutex
	events          map[string]paymentmodels.PaymentEvent
	eventOrder      []string
	customers       map[string]paymentmodels.PaymentCustomer
	addresses       map[string]paymentmodels.PaymentAddress
	subscriptions   map[string]paymentmodels.PaymentSubscription
	transactions    map[string]paymentmodels.PaymentTransaction
	methods         map[string]paymentmodels.PaymentMethod
	upsertTxnErr    error
	custErr         error
	markAppliedErr  error
	upsertSubErr    error
	getSubErr       error
	upsertCustErr   error
	markFailedErr   error
	setStatusErr    error
	listSubsErr     error
	listMethodsErr  error
	listTxnsErr     error
	getTxnErr       error
	getMethodErr    error
	upsertMethodErr error
	getAddrErr      error
	upsertAddrErr   error
	sweepErr        error
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		events:        map[string]paymentmodels.PaymentEvent{},
		customers:     map[string]paymentmodels.PaymentCustomer{},
		addresses:     map[string]paymentmodels.PaymentAddress{},
		subscriptions: map[string]paymentmodels.PaymentSubscription{},
		transactions:  map[string]paymentmodels.PaymentTransaction{},
		methods:       map[string]paymentmodels.PaymentMethod{},
	}
}

func subscriptionKey(environment, id string) string { return environment + "|" + id }

func (f *fakeRepo) repositories() repository.Repositories {
	return repository.Repositories{
		Events:        f,
		Customers:     f,
		Addresses:     f,
		Subscriptions: f,
		Transactions:  f,
		Methods:       f,
	}
}

func (f *fakeRepo) WithTx(_ context.Context, fn func(repository.Repositories) error) error {
	return fn(f.repositories())
}

func (f *fakeRepo) CreatePaymentEvent(_ context.Context, event paymentmodels.PaymentEvent) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.events[event.EventID]; exists {
		return false, nil
	}
	f.events[event.EventID] = event
	f.eventOrder = append(f.eventOrder, event.EventID)
	return true, nil
}

func (f *fakeRepo) GetPaymentEvent(_ context.Context, eventID string) (paymentmodels.PaymentEvent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	event, ok := f.events[eventID]
	if !ok {
		return paymentmodels.PaymentEvent{}, models.ErrNotFound
	}
	return event, nil
}

func (f *fakeRepo) ClaimPaymentEvents(_ context.Context, limit int, _ time.Duration) ([]paymentmodels.PaymentEvent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var claimed []paymentmodels.PaymentEvent
	for _, id := range f.eventOrder {
		if len(claimed) >= limit {
			break
		}
		event := f.events[id]
		switch event.Status {
		case "received", "orphan", "failed":
		default:
			continue
		}
		if !event.NextAttemptAt.IsZero() && event.NextAttemptAt.After(time.Now()) {
			continue
		}
		event.Attempts++
		f.events[id] = event
		claimed = append(claimed, event)
	}
	return claimed, nil
}

func (f *fakeRepo) MarkPaymentEventApplied(_ context.Context, eventID string, _ time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.markAppliedErr != nil {
		return f.markAppliedErr
	}
	event, ok := f.events[eventID]
	if !ok {
		return models.ErrNotFound
	}
	event.Status = "applied"
	f.events[eventID] = event
	return nil
}

func (f *fakeRepo) MarkPaymentEventFailed(_ context.Context, eventID, failure string, nextAttemptAt time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.markFailedErr != nil {
		return f.markFailedErr
	}
	event, ok := f.events[eventID]
	if !ok {
		return models.ErrNotFound
	}
	event.Status = "failed"
	event.LastError = sql.NullString{String: failure, Valid: true}
	event.NextAttemptAt = nextAttemptAt
	f.events[eventID] = event
	return nil
}

func (f *fakeRepo) SetPaymentEventStatus(_ context.Context, eventID, status, reason string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.setStatusErr != nil {
		return f.setStatusErr
	}
	event, ok := f.events[eventID]
	if !ok {
		return models.ErrNotFound
	}
	event.Status = status
	event.LastError = sql.NullString{String: reason, Valid: reason != ""}
	f.events[eventID] = event
	return nil
}

func (f *fakeRepo) ReleasePaymentEvent(_ context.Context, eventID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	event, ok := f.events[eventID]
	if !ok {
		return models.ErrNotFound
	}
	event.Status = "received"
	f.events[eventID] = event
	return nil
}

func (f *fakeRepo) CleanupPaymentEvents(_ context.Context, olderThan time.Duration, limit int) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cutoff := time.Now().Add(-olderThan)
	deleted := 0
	for id, event := range f.events {
		if deleted >= limit {
			break
		}
		if event.OccurredAt.Before(cutoff) {
			delete(f.events, id)
			deleted++
		}
	}
	return deleted, nil
}

func (f *fakeRepo) UpsertPaymentCustomer(_ context.Context, customer paymentmodels.PaymentCustomer) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.upsertCustErr != nil {
		return f.upsertCustErr
	}
	if f.upsertCustErr != nil {
		return f.upsertCustErr
	}
	key := subscriptionKey(customer.Environment, customer.CustomerID)
	if existing, ok := f.customers[key]; ok {
		if !customer.LastOccurredAt.After(existing.LastOccurredAt) && customer.LastEventID != existing.LastEventID {
			return nil
		}
		customer.UserID = existing.UserID
	}
	f.customers[key] = customer
	return nil
}

func (f *fakeRepo) GetPaymentCustomer(_ context.Context, environment, customerID string) (paymentmodels.PaymentCustomer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.custErr != nil {
		return paymentmodels.PaymentCustomer{}, f.custErr
	}
	customer, ok := f.customers[subscriptionKey(environment, customerID)]
	if !ok {
		return paymentmodels.PaymentCustomer{}, models.ErrNotFound
	}
	return customer, nil
}

func (f *fakeRepo) ListPaymentCustomersForUser(_ context.Context, userID uuid.UUID) ([]paymentmodels.PaymentCustomer, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []paymentmodels.PaymentCustomer
	for _, customer := range f.customers {
		if customer.UserID == userID {
			out = append(out, customer)
		}
	}
	return out, nil
}

func (f *fakeRepo) UpsertPaymentAddress(_ context.Context, address paymentmodels.PaymentAddress) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.upsertAddrErr != nil {
		return f.upsertAddrErr
	}
	key := subscriptionKey(address.Environment, address.AddressID)
	if existing, ok := f.addresses[key]; ok && !address.LastOccurredAt.After(existing.LastOccurredAt) && address.LastEventID != existing.LastEventID {
		return nil
	}
	f.addresses[key] = address
	return nil
}

func (f *fakeRepo) GetPaymentAddress(_ context.Context, environment, addressID string) (paymentmodels.PaymentAddress, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getAddrErr != nil {
		return paymentmodels.PaymentAddress{}, f.getAddrErr
	}
	address, ok := f.addresses[subscriptionKey(environment, addressID)]
	if !ok {
		return paymentmodels.PaymentAddress{}, models.ErrNotFound
	}
	return address, nil
}

func (f *fakeRepo) UpsertPaymentSubscription(_ context.Context, subscription paymentmodels.PaymentSubscription) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.upsertSubErr != nil {
		return f.upsertSubErr
	}
	key := subscriptionKey(subscription.Environment, subscription.SubscriptionID)
	if existing, ok := f.subscriptions[key]; ok {
		if !subscription.LastOccurredAt.After(existing.LastOccurredAt) && subscription.LastEventID != existing.LastEventID {
			return nil
		}
		subscription.UserID = existing.UserID
	}
	f.subscriptions[key] = subscription
	return nil
}

func (f *fakeRepo) GetPaymentSubscription(_ context.Context, environment, subscriptionID string) (paymentmodels.PaymentSubscription, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getSubErr != nil {
		return paymentmodels.PaymentSubscription{}, f.getSubErr
	}
	subscription, ok := f.subscriptions[subscriptionKey(environment, subscriptionID)]
	if !ok {
		return paymentmodels.PaymentSubscription{}, models.ErrNotFound
	}
	return subscription, nil
}

func (f *fakeRepo) ListPaymentSubscriptionsForUser(_ context.Context, userID uuid.UUID) ([]paymentmodels.PaymentSubscription, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listSubsErr != nil {
		return nil, f.listSubsErr
	}
	var out []paymentmodels.PaymentSubscription
	for _, subscription := range f.subscriptions {
		if subscription.UserID == userID {
			out = append(out, subscription)
		}
	}
	return out, nil
}

func (f *fakeRepo) ListDuePaymentSubscriptions(_ context.Context, environment string, sweepTime time.Time, limit int) ([]paymentmodels.PaymentSubscription, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []paymentmodels.PaymentSubscription
	for _, subscription := range f.subscriptions {
		if subscription.Environment != environment {
			continue
		}
		switch subscription.Status {
		case "active", "trialing", "past_due":
		default:
			continue
		}
		if subscription.ScheduledAction.Valid && subscription.ScheduledAction.String != "" && subscription.ScheduledAction.String != "cancel" {
			continue
		}
		if subscription.CurrentPeriodEnd.Valid && subscription.CurrentPeriodEnd.Time.Before(sweepTime) {
			out = append(out, subscription)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CurrentPeriodEnd.Time.Before(out[j].CurrentPeriodEnd.Time) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (f *fakeRepo) UpsertPaymentTransaction(_ context.Context, transaction paymentmodels.PaymentTransaction) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.upsertTxnErr != nil {
		return f.upsertTxnErr
	}
	key := subscriptionKey(transaction.Environment, transaction.TransactionID)
	if existing, ok := f.transactions[key]; ok {
		if !transaction.LastOccurredAt.After(existing.LastOccurredAt) && transaction.LastEventID != existing.LastEventID {
			return nil
		}
		if existing.UserID != nil {
			transaction.UserID = existing.UserID
		}
	}
	f.transactions[key] = transaction
	return nil
}

func (f *fakeRepo) GetPaymentTransaction(_ context.Context, environment, transactionID string) (paymentmodels.PaymentTransaction, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getTxnErr != nil {
		return paymentmodels.PaymentTransaction{}, f.getTxnErr
	}
	transaction, ok := f.transactions[subscriptionKey(environment, transactionID)]
	if !ok {
		return paymentmodels.PaymentTransaction{}, models.ErrNotFound
	}
	return transaction, nil
}

func (f *fakeRepo) ListPaymentTransactionsForUser(_ context.Context, userID uuid.UUID, filter paymentmodels.TransactionFilter) ([]paymentmodels.PaymentTransaction, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listTxnsErr != nil {
		return nil, 0, f.listTxnsErr
	}
	var filtered []paymentmodels.PaymentTransaction
	for _, transaction := range f.transactions {
		if transaction.UserID == nil || *transaction.UserID != userID {
			continue
		}
		if filter.Environment != "" && transaction.Environment != filter.Environment {
			continue
		}
		if len(filter.Statuses) > 0 {
			matched := false
			for _, status := range filter.Statuses {
				if transaction.Status == status {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		if filter.BilledFrom.Valid && (!transaction.BilledAt.Valid || transaction.BilledAt.Time.Before(filter.BilledFrom.Time)) {
			continue
		}
		if filter.BilledTo.Valid && (!transaction.BilledAt.Valid || !transaction.BilledAt.Time.Before(filter.BilledTo.Time)) {
			continue
		}
		if filter.InvoiceContains != "" && !strings.Contains(strings.ToLower(transaction.InvoiceNumber.String), strings.ToLower(filter.InvoiceContains)) {
			continue
		}
		filtered = append(filtered, transaction)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		if filtered[i].BilledAt.Valid && filtered[j].BilledAt.Valid && !filtered[i].BilledAt.Time.Equal(filtered[j].BilledAt.Time) {
			return filtered[i].BilledAt.Time.After(filtered[j].BilledAt.Time)
		}
		return filtered[i].TransactionID > filtered[j].TransactionID
	})
	total := int64(len(filtered))
	if filter.Offset > 0 {
		if filter.Offset >= len(filtered) {
			return []paymentmodels.PaymentTransaction{}, total, nil
		}
		filtered = filtered[filter.Offset:]
	}
	if filter.Limit > 0 && len(filtered) > filter.Limit {
		filtered = filtered[:filter.Limit]
	}
	return filtered, total, nil
}

func (f *fakeRepo) UpsertPaymentMethod(_ context.Context, method paymentmodels.PaymentMethod) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.upsertMethodErr != nil {
		return f.upsertMethodErr
	}
	key := subscriptionKey(method.Environment, method.PaymentMethodID)
	if existing, ok := f.methods[key]; ok && !method.LastOccurredAt.After(existing.LastOccurredAt) && method.LastEventID != existing.LastEventID {
		return nil
	}
	f.methods[key] = method
	return nil
}

func (f *fakeRepo) SweepCancelPaymentSubscription(_ context.Context, environment, subscriptionID string, sweepTime time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.sweepErr != nil {
		return false, f.sweepErr
	}
	key := subscriptionKey(environment, subscriptionID)
	sub, ok := f.subscriptions[key]
	if !ok {
		return false, nil
	}
	switch sub.Status {
	case "active", "trialing", "past_due":
	default:
		return false, nil
	}
	if sub.ScheduledAction.Valid && sub.ScheduledAction.String != "" && sub.ScheduledAction.String != "cancel" {
		return false, nil
	}
	if !sub.CurrentPeriodEnd.Valid || !sub.CurrentPeriodEnd.Time.Before(sweepTime) {
		return false, nil
	}
	if sub.LastOccurredAt.After(sweepTime) {
		return false, nil
	}
	sub.Status = "canceled"
	sub.CanceledAt = sql.NullTime{Time: sweepTime, Valid: true}
	sub.ScheduledAction = sql.NullString{}
	sub.ScheduledEffectiveAt = sql.NullTime{}
	sub.ScheduledResumeAt = sql.NullTime{}
	sub.LastOccurredAt = sweepTime
	f.subscriptions[key] = sub
	return true, nil
}

func (f *fakeRepo) GetPaymentMethod(_ context.Context, environment, paymentMethodID string) (paymentmodels.PaymentMethod, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.getMethodErr != nil {
		return paymentmodels.PaymentMethod{}, f.getMethodErr
	}
	method, ok := f.methods[subscriptionKey(environment, paymentMethodID)]
	if !ok {
		return paymentmodels.PaymentMethod{}, models.ErrNotFound
	}
	return method, nil
}

func (f *fakeRepo) ListPaymentMethodsForUser(_ context.Context, userID uuid.UUID, environment string) ([]paymentmodels.PaymentMethod, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.listMethodsErr != nil {
		return nil, f.listMethodsErr
	}
	var out []paymentmodels.PaymentMethod
	for _, method := range f.methods {
		if method.Status == "deleted" {
			continue
		}
		if environment != "" && method.Environment != environment {
			continue
		}
		customer, ok := f.customers[subscriptionKey(method.Environment, method.CustomerID)]
		if !ok || customer.UserID != userID {
			continue
		}
		out = append(out, method)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].SavedAt.Valid && out[j].SavedAt.Valid && !out[i].SavedAt.Time.Equal(out[j].SavedAt.Time) {
			return out[i].SavedAt.Time.After(out[j].SavedAt.Time)
		}
		return out[i].PaymentMethodID > out[j].PaymentMethodID
	})
	return out, nil
}

type fakeInvalidator struct {
	calls int
	err   error
}

func (f *fakeInvalidator) Invalidate(context.Context, uuid.UUID) error { f.calls++; return f.err }

type fakeOutcomeTelemetry struct {
	outcomes map[string]int
}

func (f *fakeOutcomeTelemetry) RecordPaymentEventOutcome(outcome string) {
	if f.outcomes == nil {
		f.outcomes = map[string]int{}
	}
	f.outcomes[outcome]++
}

func newService(repo *fakeRepo, invalidator *fakeInvalidator) *paymentsvc.PaymentService {
	return paymentsvc.NewPaymentService(paymentsvc.Dependencies{Tx: repo, Events: repo, Subscriptions: repo, SubscriptionsWriter: repo, Transactions: repo, Methods: repo, Addresses: repo, Paddle: nil, Cache: invalidator, SubscriptionCache: nil, Telemetry: observability.NullTelemetry{}, Environment: "production"})
}

func newServiceWithTelemetry(repo *fakeRepo, invalidator *fakeInvalidator, telemetry *fakeOutcomeTelemetry) *paymentsvc.PaymentService {
	return paymentsvc.NewPaymentService(paymentsvc.Dependencies{Tx: repo, Events: repo, Subscriptions: repo, SubscriptionsWriter: repo, Transactions: repo, Methods: repo, Addresses: repo, Paddle: nil, Cache: invalidator, SubscriptionCache: nil, Telemetry: telemetry, Environment: "production"})
}

func eventWithPayload(userID *uuid.UUID, eventType, payload string) paymentmodels.PaymentEvent {
	return paymentmodels.PaymentEvent{
		Environment: "production", EventID: "evt-" + uuid.NewString()[:8],
		EventType: eventType, OccurredAt: time.Now().UTC(),
		UserID: userID, Payload: []byte(payload),
	}
}

// seedEvent stores a row directly, bypassing ingest validation, for
// ProcessBatch cases that predate the ingest gate (legacy rows).
func seedEvent(repo *fakeRepo, event paymentmodels.PaymentEvent) {
	event.Status = "received"
	repo.events[event.EventID] = event
	repo.eventOrder = append(repo.eventOrder, event.EventID)
}

func TestIngestEventStatuses(t *testing.T) {
	repo := newFakeRepo()
	svc := newService(repo, &fakeInvalidator{})
	ctx := context.Background()
	userID := uuid.New()

	withUser := eventWithPayload(&userID, "ping", `{}`)
	inserted, err := svc.IngestEvent(ctx, withUser)
	if err != nil || !inserted {
		t.Fatalf("IngestEvent = (%v, %v), want inserted", inserted, err)
	}
	if got := repo.events[withUser.EventID]; got.Status != "received" {
		t.Fatalf("stored status = %q, want received", got.Status)
	}

	again, err := svc.IngestEvent(ctx, withUser)
	if err != nil || again {
		t.Fatalf("duplicate IngestEvent = (%v, %v), want not inserted", again, err)
	}

	orphan := eventWithPayload(nil, "ping", `{}`)
	if _, err := svc.IngestEvent(ctx, orphan); err != nil {
		t.Fatalf("IngestEvent orphan: %v", err)
	}
	if got := repo.events[orphan.EventID]; got.Status != "orphan" {
		t.Fatalf("orphan status = %q, want orphan", got.Status)
	}
}

func TestIngestEventStructuralValidation(t *testing.T) {
	userID := uuid.New()
	occurred := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	validSubscription := `{"data":{"id":"sub_1","status":"active","customer_id":"ctm_1"}}`

	cases := []struct {
		name    string
		payload string
		event   func(paymentmodels.PaymentEvent) paymentmodels.PaymentEvent
		reject  bool
	}{
		{name: "valid subscription accepted", payload: validSubscription},
		{name: "malformed handled payload rejected", payload: `not json`, reject: true},
		{name: "missing subscription id rejected", payload: `{"data":{"status":"active"}}`, reject: true},
		{name: "missing status rejected", payload: `{"data":{"id":"sub_1"}}`, reject: true},
		{name: "canceled without status accepted", payload: `{"data":{"id":"sub_1"}}`, event: func(e paymentmodels.PaymentEvent) paymentmodels.PaymentEvent {
			e.EventType = "subscription.canceled"
			return e
		}},
		{name: "envelope subscription id accepted", payload: `{"data":{"status":"active"}}`, event: func(e paymentmodels.PaymentEvent) paymentmodels.PaymentEvent {
			e.SubscriptionID = sql.NullString{String: "sub_env", Valid: true}
			return e
		}},
		{name: "transaction missing currency rejected", payload: `{"data":{"id":"txn_1","status":"completed"}}`, event: func(e paymentmodels.PaymentEvent) paymentmodels.PaymentEvent {
			e.EventType = "transaction.completed"
			return e
		}, reject: true},
		{name: "transaction valid accepted", payload: `{"data":{"id":"txn_1","status":"completed","currency_code":"usd"}}`, event: func(e paymentmodels.PaymentEvent) paymentmodels.PaymentEvent {
			e.EventType = "transaction.completed"
			return e
		}},
		{name: "customer missing id rejected", payload: `{"data":{"email":"a@example.com"}}`, event: func(e paymentmodels.PaymentEvent) paymentmodels.PaymentEvent {
			e.EventType = "customer.created"
			return e
		}, reject: true},
		{name: "customer valid accepted", payload: `{"data":{"id":"ctm_1","email":"a@example.com"}}`, event: func(e paymentmodels.PaymentEvent) paymentmodels.PaymentEvent {
			e.EventType = "customer.created"
			return e
		}},
		{name: "unknown type incomplete accepted", payload: `{}`, event: func(e paymentmodels.PaymentEvent) paymentmodels.PaymentEvent {
			e.EventType = "ping"
			return e
		}},
		{name: "unknown type malformed rejected", payload: `not json`, event: func(e paymentmodels.PaymentEvent) paymentmodels.PaymentEvent {
			e.EventType = "ping"
			return e
		}, reject: true},
		{name: "envelope id mismatch rejected", payload: `{"event_id":"other","data":{"id":"sub_1","status":"active"}}`, reject: true},
		{name: "envelope type mismatch rejected", payload: `{"event_type":"subscription.updated","data":{"id":"sub_1","status":"active"}}`, reject: true},
		{name: "envelope occurred mismatch rejected", payload: `{"occurred_at":"2026-12-07T11:00:00Z","data":{"id":"sub_1","status":"active"}}`, reject: true},
		{name: "envelope occurred unparseable rejected", payload: `{"occurred_at":"soon","data":{"id":"sub_1","status":"active"}}`, reject: true},
		{name: "envelope matching accepted", payload: "", event: func(e paymentmodels.PaymentEvent) paymentmodels.PaymentEvent {
			e.OccurredAt = occurred
			e.Payload = []byte(fmt.Sprintf(`{"event_id":%q,"event_type":%q,"occurred_at":%q,"data":{"id":"sub_1","status":"active"}}`, e.EventID, e.EventType, occurred.Format(time.RFC3339)))
			return e
		}},
		{name: "future occurred rejected", payload: validSubscription, event: func(e paymentmodels.PaymentEvent) paymentmodels.PaymentEvent {
			e.OccurredAt = time.Now().Add(time.Hour)
			return e
		}, reject: true},
		{name: "zero occurred rejected", payload: validSubscription, event: func(e paymentmodels.PaymentEvent) paymentmodels.PaymentEvent {
			e.OccurredAt = time.Time{}
			return e
		}, reject: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := newFakeRepo()
			svc := newService(repo, &fakeInvalidator{})
			event := eventWithPayload(&userID, "subscription.created", tc.payload)
			if tc.event != nil {
				event = tc.event(event)
			}
			inserted, err := svc.IngestEvent(context.Background(), event)
			if tc.reject {
				if !errors.Is(err, services.ErrInvalidInput) {
					t.Fatalf("IngestEvent error = %v, want ErrInvalidInput", err)
				}
				if len(repo.events) != 0 {
					t.Fatalf("rejected event was stored: %+v", repo.events)
				}
				return
			}
			if err != nil || !inserted {
				t.Fatalf("IngestEvent = (%v, %v), want inserted", inserted, err)
			}
		})
	}
}

func TestProcessBatchRecordsOutcomes(t *testing.T) {
	repo := newFakeRepo()
	recorder := &fakeOutcomeTelemetry{}
	svc := newServiceWithTelemetry(repo, &fakeInvalidator{}, recorder)
	ctx := context.Background()
	userID := uuid.New()

	_, _ = svc.IngestEvent(ctx, eventWithPayload(&userID, "ping", `{}`))
	_, _ = svc.IngestEvent(ctx, eventWithPayload(&userID, "subscription.created", `{"data":{"id":"sub_1","status":"active"}}`))
	result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
	if err != nil || result.Applied != 1 || result.Ignored != 1 {
		t.Fatalf("result = (%+v, %v), want 1 applied 1 ignored", result, err)
	}
	if recorder.outcomes["applied"] != 1 || recorder.outcomes["ignored"] != 1 || len(recorder.outcomes) != 2 {
		t.Fatalf("outcomes = %+v, want applied=1 ignored=1", recorder.outcomes)
	}
}

func TestProcessBatchValidation(t *testing.T) {
	svc := newService(newFakeRepo(), &fakeInvalidator{})
	ctx := context.Background()

	if _, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 0, Lease: time.Minute}); !errors.Is(err, services.ErrInvalidInput) {
		t.Fatalf("zero limit error = %v, want ErrInvalidInput", err)
	}
	if _, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 10, Lease: 0}); !errors.Is(err, services.ErrInvalidInput) {
		t.Fatalf("zero lease error = %v, want ErrInvalidInput", err)
	}
	result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 10, Lease: time.Minute})
	if err != nil || result != (services.PaymentBatchResult{}) {
		t.Fatalf("empty batch = (%+v, %v), want zeros", result, err)
	}
}

func TestProcessBatchSubscriptionLifecycle(t *testing.T) {
	repo := newFakeRepo()
	invalidator := &fakeInvalidator{}
	svc := newService(repo, invalidator)
	ctx := context.Background()
	userID := uuid.New()
	base := time.Now().UTC().Add(-time.Hour)

	created := eventWithPayload(&userID, "subscription.created",
		fmt.Sprintf(`{"data":{"id":"sub_1","status":"active","customer_id":"ctm_1","items":[{"price":{"id":"price_1"}}],"custom_data":{"user_id":%q}}}`, userID.String()))
	created.OccurredAt = base
	if _, err := svc.IngestEvent(ctx, created); err != nil {
		t.Fatalf("Ingest: %v", err)
	}

	result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 10, Lease: time.Minute})
	if err != nil {
		t.Fatalf("ProcessBatch: %v", err)
	}
	if result.Applied != 1 {
		t.Fatalf("result = %+v, want 1 applied", result)
	}
	sub, ok := repo.subscriptions["production|sub_1"]
	if !ok || sub.Status != "active" || sub.PriceID.String != "price_1" {
		t.Fatalf("subscription = (%+v, %v)", sub, ok)
	}
	if got := repo.events[created.EventID]; got.Status != "applied" {
		t.Fatalf("event status = %q, want applied", got.Status)
	}
	if invalidator.calls != 1 {
		t.Fatalf("invalidations = %d, want 1", invalidator.calls)
	}

	canceled := eventWithPayload(&userID, "subscription.canceled",
		`{"data":{"id":"sub_1","status":"active","canceled_at":"2026-12-07T00:00:00Z"}}`)
	canceled.OccurredAt = base.Add(time.Hour)
	if _, err := svc.IngestEvent(ctx, canceled); err != nil {
		t.Fatalf("Ingest canceled: %v", err)
	}
	result, err = svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 10, Lease: time.Minute})
	if err != nil || result.Applied != 1 {
		t.Fatalf("cancel batch = (%+v, %v), want 1 applied", result, err)
	}
	sub = repo.subscriptions["production|sub_1"]
	if sub.Status != "canceled" || !sub.CanceledAt.Valid {
		t.Fatalf("canceled subscription = %+v", sub)
	}
}

func TestProcessBatchOutcomes(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	t.Run("unknown event type ignored", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "ping", `{}`)
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Ignored != 1 {
			t.Fatalf("result = (%+v, %v), want 1 ignored", result, err)
		}
		if got := repo.events[event.EventID]; got.LastError.String != "unknown event type" {
			t.Fatalf("event last_error = %q, want %q", got.LastError.String, "unknown event type")
		}
	})

	t.Run("malformed payload retried", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.created", `not json`)
		seedEvent(repo, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 {
			t.Fatalf("result = (%+v, %v), want 1 retried", result, err)
		}
		if got := repo.events[event.EventID]; got.Status != "failed" {
			t.Fatalf("event status = %q, want failed", got.Status)
		}
	})

	t.Run("attempts exhausted ignored", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.created", `{}`)
		event.Attempts = 5
		event.LastError = sql.NullString{String: "malformed payload", Valid: true}
		seedEvent(repo, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Ignored != 1 {
			t.Fatalf("result = (%+v, %v), want 1 ignored", result, err)
		}
		if got := repo.events[event.EventID]; got.LastError.String != "attempts exhausted: malformed payload" {
			t.Fatalf("event last_error = %q, want %q", got.LastError.String, "attempts exhausted: malformed payload")
		}
	})

	t.Run("stale replay", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		payload := `{"data":{"id":"sub_9","status":"active","customer_id":"ctm_9"}}`
		first := eventWithPayload(&userID, "subscription.created", payload)
		first.OccurredAt = now
		_, _ = svc.IngestEvent(ctx, first)
		if _, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute}); err != nil {
			t.Fatalf("first batch: %v", err)
		}
		replay := eventWithPayload(&userID, "subscription.updated", payload)
		replay.OccurredAt = now
		_, _ = svc.IngestEvent(ctx, replay)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Stale != 1 {
			t.Fatalf("result = (%+v, %v), want 1 stale", result, err)
		}
		if got := repo.events[replay.EventID]; got.LastError.String != "stale occurrence" {
			t.Fatalf("event last_error = %q, want %q", got.LastError.String, "stale occurrence")
		}
	})

	t.Run("invalid transition ignored", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		created := eventWithPayload(&userID, "subscription.created", `{"data":{"id":"sub_7","status":"active","customer_id":"ctm_7"}}`)
		created.OccurredAt = now.Add(-time.Hour)
		_, _ = svc.IngestEvent(ctx, created)
		if _, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute}); err != nil {
			t.Fatalf("create batch: %v", err)
		}
		downgrade := eventWithPayload(&userID, "subscription.updated", `{"data":{"id":"sub_7","status":"trialing","customer_id":"ctm_7"}}`)
		downgrade.OccurredAt = now
		_, _ = svc.IngestEvent(ctx, downgrade)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Ignored != 1 {
			t.Fatalf("result = (%+v, %v), want 1 ignored (active->trialing invalid)", result, err)
		}
		if got := repo.events[downgrade.EventID]; got.LastError.String != "invalid subscription transition: active -> trialing" {
			t.Fatalf("event last_error = %q, want %q", got.LastError.String, "invalid subscription transition: active -> trialing")
		}
	})

	t.Run("cancel without existing subscription orphans", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.canceled", `{"data":{"id":"sub_missing","status":"canceled"}}`)
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Orphaned != 1 {
			t.Fatalf("result = (%+v, %v), want 1 orphaned", result, err)
		}
	})
}

func TestProcessBatchTransactionAndCustomer(t *testing.T) {
	repo := newFakeRepo()
	svc := newService(repo, &fakeInvalidator{})
	ctx := context.Background()
	userID := uuid.New()

	txn := eventWithPayload(&userID, "transaction.completed",
		`{"data":{"id":"txn_1","status":"completed","currency_code":"usd","customer_id":"ctm_1","subscription_id":"sub_1","details":{"totals":{"subtotal":"1000","discount":"100","tax":"180","total":"1180"}}}}`)
	_, _ = svc.IngestEvent(ctx, txn)

	customer := eventWithPayload(&userID, "customer.created",
		`{"data":{"id":"ctm_1","email":"ada@example.com","status":"active"}}`)
	_, _ = svc.IngestEvent(ctx, customer)

	result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 10, Lease: time.Minute})
	if err != nil || result.Applied != 2 {
		t.Fatalf("result = (%+v, %v), want 2 applied", result, err)
	}
	stored := repo.transactions["production|txn_1"]
	if stored.SubtotalMinor != 1000 || stored.DiscountMinor != 100 || stored.TaxMinor != 180 || stored.TotalMinor != 1180 {
		t.Fatalf("transaction amounts = %+v, want 1000/100/180/1180", stored)
	}
	if _, ok := repo.customers["production|ctm_1"]; !ok {
		t.Fatal("customer was not stored")
	}
}

func TestTransactionPaymentMethodExtractionAndSubscriptionCustomerLink(t *testing.T) {
	repo := newFakeRepo()
	svc := newService(repo, &fakeInvalidator{})
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	failed := eventWithPayload(&userID, "transaction.payment_failed",
		`{"data":{"id":"txn_bad","status":"past_due","currency_code":"USD","customer_id":"ctm_1","subscription_id":"sub_1","payments":[{"payment_method_id":"paymtd_bad","status":"error","created_at":"2026-12-16T17:07:00Z","method_details":{"type":"card","card":{"type":"mastercard","last4":"9999","expiry_month":1,"expiry_year":2030}}}]}}`)
	failed.OccurredAt = now
	sub := eventWithPayload(&userID, "subscription.created",
		`{"data":{"id":"sub_1","customer_id":"ctm_1","address_id":"add_1","status":"active","currency_code":"USD"}}`)
	sub.OccurredAt = now.Add(time.Minute)
	txn := eventWithPayload(&userID, "transaction.completed",
		`{"data":{"id":"txn_1","status":"completed","currency_code":"USD","customer_id":"ctm_1","subscription_id":"sub_1","address_id":"add_1","payments":[{"payment_method_id":"paymtd_1","status":"captured","created_at":"2026-12-16T17:08:28Z","method_details":{"type":"card","card":{"type":"visa","last4":"5556","expiry_month":12,"expiry_year":2029}}}]}}`)
	txn.OccurredAt = now.Add(2 * time.Minute)

	for _, event := range []paymentmodels.PaymentEvent{failed, sub, txn} {
		if _, err := svc.IngestEvent(ctx, event); err != nil {
			t.Fatalf("ingest %s: %v", event.EventType, err)
		}
	}
	result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 10, Lease: time.Minute})
	if err != nil || result.Applied != 3 {
		t.Fatalf("result = (%+v, %v), want 3 applied", result, err)
	}

	customer, ok := repo.customers["production|ctm_1"]
	if !ok || customer.UserID != userID {
		t.Fatalf("linked customer = %+v (present=%v), want user %s", customer, ok, userID)
	}
	if _, ok := repo.methods["production|paymtd_bad"]; ok {
		t.Fatal("declined payment method was stored, want skipped")
	}
	method, ok := repo.methods["production|paymtd_1"]
	if !ok {
		t.Fatal("captured payment method was not stored")
	}
	wantSavedAt := time.Date(2026, 12, 16, 17, 8, 28, 0, time.UTC)
	if method.Type != "card" || method.Brand.String != "visa" || method.Last4.String != "5556" ||
		method.ExpiryMonth != 12 || method.ExpiryYear != 2029 || method.Status != "active" ||
		!method.SavedAt.Valid || !method.SavedAt.Time.Equal(wantSavedAt) {
		t.Fatalf("method = %+v, want visa 5556 12/2029 saved %s", method, wantSavedAt)
	}
}

func TestProcessBatchTransactionAmountParsing(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	exact := []struct {
		raw  string
		want int64
	}{
		{"0", 0},
		{"29", 29},
		{"1000", 1000},
		{"1999", 1999},
		{"-250", -250},
		{"9223372036854775807", 9223372036854775807},
	}
	for _, tc := range exact {
		t.Run("exact "+tc.raw, func(t *testing.T) {
			repo := newFakeRepo()
			svc := newService(repo, &fakeInvalidator{})
			payload := fmt.Sprintf(`{"data":{"id":"txn_1","status":"completed","currency_code":"usd","customer_id":"ctm_1","details":{"totals":{"total":%q}}}}`, tc.raw)
			event := eventWithPayload(&userID, "transaction.completed", payload)
			_, _ = svc.IngestEvent(ctx, event)
			result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
			if err != nil || result.Applied != 1 {
				t.Fatalf("result = (%+v, %v), want 1 applied", result, err)
			}
			if stored := repo.transactions["production|txn_1"]; stored.TotalMinor != tc.want {
				t.Fatalf("total %q stored as %d, want %d", tc.raw, stored.TotalMinor, tc.want)
			}
		})
	}

	for _, raw := range []string{"abc", "-5.00", "1e3", "19.999", "1,000.00", ".", "9999999999999999999999", "9223372036854775808"} {
		t.Run("malformed "+raw, func(t *testing.T) {
			repo := newFakeRepo()
			svc := newService(repo, &fakeInvalidator{})
			payload := fmt.Sprintf(`{"data":{"id":"txn_1","status":"completed","currency_code":"usd","customer_id":"ctm_1","details":{"totals":{"total":%q}}}}`, raw)
			event := eventWithPayload(&userID, "transaction.completed", payload)
			if _, err := svc.IngestEvent(ctx, event); !errors.Is(err, services.ErrInvalidInput) {
				t.Fatalf("ingest malformed amount %q err = %v, want ErrInvalidInput", raw, err)
			}
			seedEvent(repo, event)
			result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
			if err != nil || result.Retried != 1 || result.Applied != 0 {
				t.Fatalf("result = (%+v, %v), want 1 retried and none applied", result, err)
			}
			if _, ok := repo.transactions["production|txn_1"]; ok {
				t.Fatalf("malformed amount %q transaction was stored", raw)
			}
		})
	}
}

func TestProcessBatchResolvesUserViaCustomer(t *testing.T) {
	repo := newFakeRepo()
	svc := newService(repo, &fakeInvalidator{})
	ctx := context.Background()
	userID := uuid.New()

	repo.customers["production|ctm_9"] = paymentmodels.PaymentCustomer{
		Environment: "production", CustomerID: "ctm_9", UserID: userID,
	}
	event := eventWithPayload(nil, "subscription.created",
		`{"data":{"id":"sub_9","status":"active","customer_id":"ctm_9"}}`)
	event.CustomerID = sql.NullString{String: "ctm_9", Valid: true}
	_, _ = svc.IngestEvent(ctx, event)

	result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
	if err != nil || result.Applied != 1 {
		t.Fatalf("result = (%+v, %v), want 1 applied via customer resolution", result, err)
	}
}

func TestSweepAndCleanup(t *testing.T) {
	repo := newFakeRepo()
	invalidator := &fakeInvalidator{}
	svc := newService(repo, invalidator)
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	if _, err := svc.Sweep(ctx, services.SweepInput{Environment: "production", BatchLimit: 10, SweepTime: time.Time{}}); !errors.Is(err, services.ErrInvalidInput) {
		t.Fatalf("zero sweep time error = %v, want ErrInvalidInput", err)
	}
	if _, err := svc.Cleanup(ctx, services.CleanupInput{OlderThan: 0, BatchLimit: 10}); !errors.Is(err, services.ErrInvalidInput) {
		t.Fatalf("zero olderThan error = %v, want ErrInvalidInput", err)
	}

	due := paymentmodels.PaymentSubscription{
		Environment: "production", SubscriptionID: "sub-due", UserID: userID, Status: "active",
		CurrentPeriodEnd: sql.NullTime{Time: now.Add(-time.Hour), Valid: true},
		LastOccurredAt:   now.Add(-2 * time.Hour),
	}
	notDue := due
	notDue.SubscriptionID = "sub-live"
	notDue.CurrentPeriodEnd = sql.NullTime{Time: now.Add(time.Hour * 24), Valid: true}
	futureEvent := due
	futureEvent.SubscriptionID = "sub-future-event"
	futureEvent.LastOccurredAt = now.Add(time.Hour)
	for _, sub := range []paymentmodels.PaymentSubscription{due, notDue, futureEvent} {
		repo.subscriptions[subscriptionKey(sub.Environment, sub.SubscriptionID)] = sub
	}

	canceled, err := svc.Sweep(ctx, services.SweepInput{Environment: "production", BatchLimit: 10, SweepTime: now})
	if err != nil || canceled != 1 {
		t.Fatalf("Sweep = (%d, %v), want 1 canceled (future-event row skipped)", canceled, err)
	}
	if got := repo.subscriptions["production|sub-due"]; got.Status != "canceled" || !got.CanceledAt.Valid {
		t.Fatalf("due subscription = %+v, want canceled", got)
	}
	if invalidator.calls == 0 {
		t.Fatal("sweep did not invalidate the affected user cache")
	}

	old := eventWithPayload(&userID, "ping", `{}`)
	old.OccurredAt = now.Add(-48 * time.Hour)
	old.Status = "applied"
	repo.events[old.EventID] = old
	repo.eventOrder = append(repo.eventOrder, old.EventID)
	deleted, err := svc.Cleanup(ctx, services.CleanupInput{OlderThan: time.Hour, BatchLimit: 10})
	if err != nil || deleted != 1 {
		t.Fatalf("Cleanup = (%d, %v), want 1 deleted", deleted, err)
	}
	if _, exists := repo.events[old.EventID]; exists {
		t.Fatal("old event still present after cleanup")
	}
}

func TestProcessBatchResolveAndRetryBranches(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()

	t.Run("resolves user from custom data", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(nil, "subscription.created",
			fmt.Sprintf(`{"data":{"id":"sub_1","status":"active","customer_id":"ctm_1","custom_data":{"user_id":%q}}}`, userID.String()))
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Applied != 1 {
			t.Fatalf("result = (%+v, %v), want 1 applied via custom_data resolution", result, err)
		}
		if got := repo.subscriptions["production|sub_1"]; got.UserID != userID {
			t.Fatalf("subscription user = %v, want %v", got.UserID, userID)
		}
	})

	t.Run("missing subscription id retries", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.created", `{"data":{"status":"active"}}`)
		seedEvent(repo, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 {
			t.Fatalf("result = (%+v, %v), want 1 retried", result, err)
		}
	})

	t.Run("incomplete transaction retries", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "transaction.completed", `{"data":{"id":"txn_1","status":"completed"}}`)
		seedEvent(repo, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 {
			t.Fatalf("result = (%+v, %v), want 1 retried (missing currency)", result, err)
		}
	})

	t.Run("missing customer id retries", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "customer.created", `{"data":{"email":"a@example.com"}}`)
		seedEvent(repo, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 {
			t.Fatalf("result = (%+v, %v), want 1 retried (missing customer id)", result, err)
		}
	})

	t.Run("domain error from savepoint retries", func(t *testing.T) {
		repo := newFakeRepo()
		repo.upsertTxnErr = models.ErrConflict
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "transaction.completed",
			`{"data":{"id":"txn_9","status":"completed","currency_code":"USD","details":{"totals":{"total":"100"}}}}`)
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 {
			t.Fatalf("result = (%+v, %v), want 1 retried (domain error)", result, err)
		}
	})

	t.Run("malformed amount retries", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "transaction.completed",
			`{"data":{"id":"txn_2","status":"completed","currency_code":"usd","details":{"totals":{"subtotal":"abc","total":"500"}}}}`)
		seedEvent(repo, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 || result.Applied != 0 {
			t.Fatalf("result = (%+v, %v), want 1 retried and none applied", result, err)
		}
		if _, ok := repo.transactions["production|txn_2"]; ok {
			t.Fatal("malformed amount transaction was stored")
		}
	})

	t.Run("invalid billed_at falls back to occurred_at", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "transaction.completed",
			`{"data":{"id":"txn_2","status":"completed","currency_code":"usd","details":{"totals":{"subtotal":"500","total":"500"}},"billed_at":"not-a-time"}}`)
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Applied != 1 {
			t.Fatalf("result = (%+v, %v), want 1 applied", result, err)
		}
		stored := repo.transactions["production|txn_2"]
		if stored.SubtotalMinor != 500 || stored.TotalMinor != 500 {
			t.Fatalf("amounts = %+v, want subtotal 500 total 500", stored)
		}
		if !stored.BilledAt.Valid || !stored.BilledAt.Time.Equal(event.OccurredAt) {
			t.Fatalf("billedAt fallback = %+v, want event occurredAt", stored.BilledAt)
		}
	})
}

func TestProcessBatchScheduledChangeAndUserCancel(t *testing.T) {
	repo := newFakeRepo()
	svc := newService(repo, &fakeInvalidator{})
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	created := eventWithPayload(&userID, "subscription.created", `{"data":{"id":"sub_1","status":"active","customer_id":"ctm_1"}}`)
	created.OccurredAt = now.Add(-2 * time.Hour)
	_, _ = svc.IngestEvent(ctx, created)
	if _, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute}); err != nil {
		t.Fatalf("create batch: %v", err)
	}

	scheduled := eventWithPayload(&userID, "subscription.updated",
		`{"data":{"id":"sub_1","status":"active","customer_id":"ctm_1","scheduled_change":{"action":"cancel","effective_at":"2026-12-20T00:00:00Z"}}}`)
	scheduled.OccurredAt = now.Add(-time.Hour)
	_, _ = svc.IngestEvent(ctx, scheduled)
	result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
	if err != nil || result.Applied != 1 {
		t.Fatalf("scheduled batch = (%+v, %v)", result, err)
	}
	sub := repo.subscriptions["production|sub_1"]
	if sub.ScheduledAction.String != "cancel" || !sub.ScheduledEffectiveAt.Valid {
		t.Fatalf("scheduled fields = %+v/%+v", sub.ScheduledAction, sub.ScheduledEffectiveAt)
	}
	if !sub.CurrentPeriodEnd.Valid {
		t.Fatal("current period end should fall back to scheduled effective time")
	}

	cancel := eventWithPayload(&userID, "user.cancel_subscription",
		`{"data":{"id":"sub_1","status":"active","canceled_at":"2026-12-08T00:00:00Z"}}`)
	cancel.OccurredAt = now
	_, _ = svc.IngestEvent(ctx, cancel)
	result, err = svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
	if err != nil || result.Applied != 1 {
		t.Fatalf("user-cancel batch = (%+v, %v)", result, err)
	}
	sub = repo.subscriptions["production|sub_1"]
	if sub.Status != "canceled" || !sub.CancelRequestedAt.Valid || !sub.CanceledAt.Valid {
		t.Fatalf("user-canceled subscription = %+v", sub)
	}
}

func TestProcessBatchRemainingBranches(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	t.Run("customer lookup generic error retried", func(t *testing.T) {
		repo := newFakeRepo()
		repo.custErr = errors.New("db down")
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(nil, "subscription.created", `{"data":{"id":"sub_1","status":"active"}}`)
		event.CustomerID = sql.NullString{String: "ctm_x", Valid: true}
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 {
			t.Fatalf("result = (%+v, %v), want 1 retried", result, err)
		}
		if got := repo.events[event.EventID]; got.Status != "failed" {
			t.Fatalf("event status = %q, want failed", got.Status)
		}
	})

	t.Run("unknown customer orphans", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(nil, "subscription.created", `{"data":{"id":"sub_1","status":"active"}}`)
		event.CustomerID = sql.NullString{String: "ctm_missing", Valid: true}
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Orphaned != 1 {
			t.Fatalf("result = (%+v, %v), want 1 orphaned", result, err)
		}
	})

	t.Run("mark applied failure retried", func(t *testing.T) {
		repo := newFakeRepo()
		repo.markAppliedErr = errors.New("update failed")
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "customer.created", `{"data":{"id":"ctm_1","email":"a@example.com"}}`)
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 {
			t.Fatalf("result = (%+v, %v), want 1 retried", result, err)
		}
		if got := repo.events[event.EventID]; got.Status != "failed" {
			t.Fatalf("event status = %q, want failed", got.Status)
		}
	})

	t.Run("subscription upsert generic error retried", func(t *testing.T) {
		repo := newFakeRepo()
		repo.upsertSubErr = errors.New("write failed")
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.created", `{"data":{"id":"sub_1","status":"active","customer_id":"ctm_1"}}`)
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 {
			t.Fatalf("result = (%+v, %v), want 1 retried", result, err)
		}
		if got := repo.events[event.EventID]; got.Status != "failed" {
			t.Fatalf("event status = %q, want failed", got.Status)
		}
	})

	t.Run("retry backoff grows with attempts", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.created", `not json`)
		event.Attempts = 3
		event.Status = "received"
		repo.events[event.EventID] = event
		repo.eventOrder = append(repo.eventOrder, event.EventID)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 {
			t.Fatalf("result = (%+v, %v), want 1 retried", result, err)
		}
		stored := repo.events[event.EventID]
		if stored.NextAttemptAt.Before(time.Now().Add(10*time.Second)) || stored.NextAttemptAt.After(time.Now().Add(40*time.Second)) {
			t.Fatalf("next attempt = %v, want ~20s backoff for attempt 4", stored.NextAttemptAt)
		}
	})

	t.Run("trialing subscription created", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.created", `{"data":{"id":"sub_t","status":"trialing","customer_id":"ctm_1"}}`)
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Applied != 1 {
			t.Fatalf("result = (%+v, %v), want 1 applied", result, err)
		}
		if got := repo.subscriptions["production|sub_t"]; got.Status != "trialing" {
			t.Fatalf("subscription status = %q, want trialing", got.Status)
		}
	})

	t.Run("zero occurred-at is stale", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		repo.subscriptions["production|sub_z"] = paymentmodels.PaymentSubscription{
			Environment: "production", SubscriptionID: "sub_z", UserID: userID,
			Status: "active", LastOccurredAt: now,
		}
		event := eventWithPayload(&userID, "subscription.updated", `{"data":{"id":"sub_z","status":"past_due","customer_id":"ctm_1"}}`)
		event.OccurredAt = time.Time{}
		event.Status = "received"
		repo.events[event.EventID] = event
		repo.eventOrder = append(repo.eventOrder, event.EventID)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Stale != 1 {
			t.Fatalf("result = (%+v, %v), want 1 stale (zero occurredAt against a stamped row)", result, err)
		}
	})

	t.Run("invalidator failure does not fail batch", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{err: errors.New("cache down")})
		event := eventWithPayload(&userID, "customer.created", `{"data":{"id":"ctm_2","email":"a@example.com"}}`)
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Applied != 1 {
			t.Fatalf("result = (%+v, %v), want 1 applied despite invalidator failure", result, err)
		}
	})
}

func TestProcessBatchErrorBranches(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	boom := errors.New("store down")

	t.Run("subscription get generic error retried", func(t *testing.T) {
		repo := newFakeRepo()
		repo.getSubErr = boom
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.updated", `{"data":{"id":"sub_1","status":"active","customer_id":"ctm_1"}}`)
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 {
			t.Fatalf("result = (%+v, %v), want 1 retried", result, err)
		}
	})

	t.Run("customer upsert error retried", func(t *testing.T) {
		repo := newFakeRepo()
		repo.upsertCustErr = boom
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "customer.created", `{"data":{"id":"ctm_1","email":"a@example.com"}}`)
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 {
			t.Fatalf("result = (%+v, %v), want 1 retried", result, err)
		}
	})

	t.Run("retry mark-failed error propagates", func(t *testing.T) {
		repo := newFakeRepo()
		repo.markFailedErr = boom
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.created", `not json`)
		seedEvent(repo, event)
		if _, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute}); err == nil {
			t.Fatal("ProcessBatch succeeded, want mark-failed error")
		}
	})

	t.Run("stale status write error retried", func(t *testing.T) {
		repo := newFakeRepo()
		repo.setStatusErr = boom
		svc := newService(repo, &fakeInvalidator{})
		payload := `{"data":{"id":"sub_9","status":"active","customer_id":"ctm_9"}}`
		first := eventWithPayload(&userID, "subscription.created", payload)
		first.OccurredAt = time.Now().UTC()
		_, _ = svc.IngestEvent(ctx, first)
		if _, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute}); err != nil {
			t.Fatalf("first batch: %v", err)
		}
		replay := eventWithPayload(&userID, "subscription.updated", payload)
		replay.OccurredAt = first.OccurredAt
		_, _ = svc.IngestEvent(ctx, replay)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 {
			t.Fatalf("result = (%+v, %v), want 1 retried", result, err)
		}
	})

	t.Run("zero last-occurred is not stale", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		repo.subscriptions["production|sub_z"] = paymentmodels.PaymentSubscription{
			Environment: "production", SubscriptionID: "sub_z", UserID: userID, Status: "trialing",
		}
		event := eventWithPayload(&userID, "subscription.updated", `{"data":{"id":"sub_z","status":"active","customer_id":"ctm_1"}}`)
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Applied != 1 {
			t.Fatalf("result = (%+v, %v), want 1 applied (zero last-occurred never stale)", result, err)
		}
	})
}

func TestProcessBatchRemainingErrorBranches(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	boom := errors.New("store down")

	t.Run("customer upsert error retried", func(t *testing.T) {
		repo := newFakeRepo()
		repo.upsertCustErr = boom
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "customer.created", `{"data":{"id":"ctm_1","email":"a@example.com"}}`)
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 {
			t.Fatalf("result = (%+v, %v), want 1 retried", result, err)
		}
	})

	t.Run("retry mark-failed error propagates", func(t *testing.T) {
		repo := newFakeRepo()
		repo.markFailedErr = boom
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.created", `not json`)
		seedEvent(repo, event)
		if _, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute}); err == nil {
			t.Fatal("ProcessBatch succeeded, want mark-failed error")
		}
	})

	t.Run("stale set-status error retried", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		payload := `{"data":{"id":"sub_9","status":"active","customer_id":"ctm_9"}}`
		now := time.Now().UTC()
		first := eventWithPayload(&userID, "subscription.created", payload)
		first.OccurredAt = now
		_, _ = svc.IngestEvent(ctx, first)
		if _, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute}); err != nil {
			t.Fatalf("first batch: %v", err)
		}
		repo.setStatusErr = boom
		replay := eventWithPayload(&userID, "subscription.updated", payload)
		replay.OccurredAt = now
		_, _ = svc.IngestEvent(ctx, replay)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 {
			t.Fatalf("result = (%+v, %v), want 1 retried", result, err)
		}
	})

	t.Run("attempts exhausted set-status error retried", func(t *testing.T) {
		repo := newFakeRepo()
		repo.setStatusErr = boom
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.created", `{"data":{"id":"sub_1","status":"active"}}`)
		event.Attempts = 5
		_, _ = svc.IngestEvent(ctx, event)
		result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
		if err != nil || result.Retried != 1 {
			t.Fatalf("result = (%+v, %v), want 1 retried", result, err)
		}
	})
}

func TestProcessBatchGenericFailureDoesNotStallBatch(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	repo := newFakeRepo()
	repo.upsertTxnErr = errors.New("store down")
	svc := newService(repo, &fakeInvalidator{})

	poison := eventWithPayload(&userID, "transaction.completed",
		`{"data":{"id":"txn_1","status":"completed","currency_code":"usd","total":"1.00"}}`)
	_, _ = svc.IngestEvent(ctx, poison)
	good := eventWithPayload(&userID, "customer.created", `{"data":{"id":"ctm_1","email":"a@example.com"}}`)
	_, _ = svc.IngestEvent(ctx, good)

	result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
	if err != nil {
		t.Fatalf("ProcessBatch: %v", err)
	}
	if result.Retried != 1 || result.Applied != 1 {
		t.Fatalf("result = %+v, want 1 retried (poison) and 1 applied (later event still processed)", result)
	}
	if got := repo.events[poison.EventID]; got.Status != "failed" {
		t.Fatalf("poison event status = %q, want failed", got.Status)
	}
	if _, ok := repo.customers["production|ctm_1"]; !ok {
		t.Fatal("later customer event was not processed")
	}
}

func TestProcessBatchOrphanBudgetExceedsFailedCap(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	svc := newService(repo, &fakeInvalidator{})

	event := eventWithPayload(nil, "subscription.created", `{"data":{"id":"sub_1","status":"active"}}`)
	event.Attempts = 10
	event.LastError = sql.NullString{String: "user not resolved", Valid: true}
	seedEvent(repo, event)

	result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
	if err != nil || result.Orphaned != 1 {
		t.Fatalf("result = (%+v, %v), want 1 orphaned (attempt 11 is within the orphan budget)", result, err)
	}
	if got := repo.events[event.EventID]; got.Status == "ignored" {
		t.Fatal("orphan event was ignored inside the orphan budget")
	}
}

func TestProcessBatchOwnershipMismatchIgnored(t *testing.T) {
	ctx := context.Background()
	owner := uuid.New()
	other := uuid.New()
	now := time.Now().UTC()
	repo := newFakeRepo()
	repo.subscriptions["production|sub_1"] = paymentmodels.PaymentSubscription{
		Environment: "production", SubscriptionID: "sub_1", UserID: owner,
		Status: "active", LastOccurredAt: now.Add(-time.Hour),
	}
	svc := newService(repo, &fakeInvalidator{})

	event := eventWithPayload(&other, "subscription.updated", `{"data":{"id":"sub_1","status":"past_due","customer_id":"ctm_1"}}`)
	event.OccurredAt = now
	_, _ = svc.IngestEvent(ctx, event)
	result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
	if err != nil || result.Ignored != 1 {
		t.Fatalf("result = (%+v, %v), want 1 ignored (owner mismatch)", result, err)
	}
	if gotEvent := repo.events[event.EventID]; gotEvent.LastError.String != "subscription owner mismatch" {
		t.Fatalf("event last_error = %q, want %q", gotEvent.LastError.String, "subscription owner mismatch")
	}
	got := repo.subscriptions["production|sub_1"]
	if got.UserID != owner || got.Status != "active" {
		t.Fatalf("subscription = %+v, want owner and status unchanged", got)
	}
}

func TestProcessBatchTransactionStaleReplay(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()
	repo := newFakeRepo()
	repo.transactions["production|txn_1"] = paymentmodels.PaymentTransaction{
		Environment: "production", TransactionID: "txn_1", UserID: &userID,
		Status: "completed", CurrencyCode: "USD", TotalMinor: 1000,
		LastOccurredAt: now,
	}
	svc := newService(repo, &fakeInvalidator{})

	event := eventWithPayload(&userID, "transaction.completed",
		`{"data":{"id":"txn_1","status":"pending","currency_code":"usd","total":"1.00"}}`)
	event.OccurredAt = now.Add(-time.Hour)
	_, _ = svc.IngestEvent(ctx, event)
	result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
	if err != nil || result.Stale != 1 {
		t.Fatalf("result = (%+v, %v), want 1 stale", result, err)
	}
	if got := repo.transactions["production|txn_1"]; got.Status != "completed" {
		t.Fatalf("stored status = %q, want completed (older replay must not regress)", got.Status)
	}
}

func TestProcessBatchReactivationClearsCanceledAt(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()
	repo := newFakeRepo()
	repo.subscriptions["production|sub_1"] = paymentmodels.PaymentSubscription{
		Environment: "production", SubscriptionID: "sub_1", UserID: userID,
		Status: "canceled", CanceledAt: sql.NullTime{Time: now.Add(-2 * time.Hour), Valid: true},
		LastOccurredAt: now.Add(-2 * time.Hour),
	}
	svc := newService(repo, &fakeInvalidator{})

	event := eventWithPayload(&userID, "subscription.updated", `{"data":{"id":"sub_1","status":"active","customer_id":"ctm_1"}}`)
	event.OccurredAt = now.Add(-time.Hour)
	_, _ = svc.IngestEvent(ctx, event)
	result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
	if err != nil || result.Applied != 1 {
		t.Fatalf("result = (%+v, %v), want 1 applied", result, err)
	}
	if got := repo.subscriptions["production|sub_1"]; got.CanceledAt.Valid {
		t.Fatalf("canceled_at still set after reactivation: %+v", got)
	}
}

func seedAndProcess(t *testing.T, svc *paymentsvc.PaymentService, repo *fakeRepo, event paymentmodels.PaymentEvent) services.PaymentBatchResult {
	t.Helper()
	seedEvent(repo, event)
	result, err := svc.ProcessBatch(context.Background(), services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
	if err != nil {
		t.Fatalf("ProcessBatch: %v", err)
	}
	return result
}

func TestApplyCustomerBranches(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	otherID := uuid.New()
	now := time.Now().UTC()
	payload := `{"data":{"id":"ctm_9","email":"a@example.test","status":"active"}}`

	t.Run("happy path", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "customer.created", payload)
		event.OccurredAt = now
		result := seedAndProcess(t, svc, repo, event)
		if result.Applied != 1 {
			t.Fatalf("result = %+v, want 1 applied", result)
		}
		got := repo.customers["production|ctm_9"]
		if got.UserID != userID || got.Email.String != "a@example.test" {
			t.Fatalf("customer = %+v, want linked with email", got)
		}
	})

	t.Run("stale replay", func(t *testing.T) {
		repo := newFakeRepo()
		repo.customers["production|ctm_9"] = paymentmodels.PaymentCustomer{
			Environment: "production", CustomerID: "ctm_9", UserID: userID, LastOccurredAt: now.Add(time.Hour),
		}
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "customer.created", payload)
		event.OccurredAt = now
		result := seedAndProcess(t, svc, repo, event)
		if result.Stale != 1 {
			t.Fatalf("result = %+v, want 1 stale", result)
		}
	})

	t.Run("owner mismatch", func(t *testing.T) {
		repo := newFakeRepo()
		repo.customers["production|ctm_9"] = paymentmodels.PaymentCustomer{
			Environment: "production", CustomerID: "ctm_9", UserID: otherID, LastOccurredAt: now.Add(-time.Hour),
		}
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "customer.created", payload)
		event.OccurredAt = now
		result := seedAndProcess(t, svc, repo, event)
		if result.Ignored != 1 {
			t.Fatalf("result = %+v, want 1 ignored", result)
		}
	})

	t.Run("missing customer id retries", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "customer.created", `{"data":{}}`)
		event.OccurredAt = now
		result := seedAndProcess(t, svc, repo, event)
		if result.Retried != 1 {
			t.Fatalf("result = %+v, want 1 retried", result)
		}
	})

	t.Run("store errors retry the claim", func(t *testing.T) {
		repo := newFakeRepo()
		repo.custErr = errors.New("store down")
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "customer.created", payload)
		event.OccurredAt = now
		result := seedAndProcess(t, svc, repo, event)
		if result.Retried != 1 {
			t.Fatalf("result = %+v, want 1 retried on store error", result)
		}

		repo2 := newFakeRepo()
		repo2.upsertCustErr = errors.New("store down")
		svc2 := newService(repo2, &fakeInvalidator{})
		event2 := eventWithPayload(&userID, "customer.created", payload)
		event2.OccurredAt = now
		result2 := seedAndProcess(t, svc2, repo2, event2)
		if result2.Retried != 1 {
			t.Fatalf("upsert result = %+v, want 1 retried", result2)
		}
	})
	_ = ctx
}

func TestApplyAddressBranches(t *testing.T) {
	userID := uuid.New()
	now := time.Now().UTC()
	payload := `{"data":{"id":"add_9","customer_id":"ctm_1","country_code":"DE","city":"Berlin"}}`

	t.Run("stale replay", func(t *testing.T) {
		repo := newFakeRepo()
		repo.addresses["production|add_9"] = paymentmodels.PaymentAddress{
			Environment: "production", AddressID: "add_9", CustomerID: "ctm_1", CountryCode: "DE", LastOccurredAt: now.Add(time.Hour),
		}
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "address.created", payload)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Stale != 1 {
			t.Fatalf("result = %+v, want 1 stale", result)
		}
	})

	t.Run("customer mismatch", func(t *testing.T) {
		repo := newFakeRepo()
		repo.addresses["production|add_9"] = paymentmodels.PaymentAddress{
			Environment: "production", AddressID: "add_9", CustomerID: "ctm_other", CountryCode: "DE", LastOccurredAt: now.Add(-time.Hour),
		}
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "address.created", payload)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Ignored != 1 {
			t.Fatalf("result = %+v, want 1 ignored", result)
		}
	})

	t.Run("incomplete retries", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "address.created", `{"data":{"id":"add_9","customer_id":"ctm_1"}}`)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Retried != 1 {
			t.Fatalf("result = %+v, want 1 retried", result)
		}
	})

	t.Run("store errors retry", func(t *testing.T) {
		repo := newFakeRepo()
		repo.getAddrErr = errors.New("store down")
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "address.created", payload)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Retried != 1 {
			t.Fatalf("get result = %+v, want 1 retried", result)
		}

		repo2 := newFakeRepo()
		repo2.upsertAddrErr = errors.New("store down")
		svc2 := newService(repo2, &fakeInvalidator{})
		event2 := eventWithPayload(&userID, "address.created", payload)
		event2.OccurredAt = now
		if result := seedAndProcess(t, svc2, repo2, event2); result.Retried != 1 {
			t.Fatalf("upsert result = %+v, want 1 retried", result)
		}
	})
}

func TestApplyTransactionBranches(t *testing.T) {
	userID := uuid.New()
	otherID := uuid.New()
	now := time.Now().UTC()
	payload := `{"data":{"id":"txn_9","status":"completed","currency_code":"USD","customer_id":"ctm_1","subscription_id":"sub_1"}}`

	t.Run("incomplete retries", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "transaction.completed", `{"data":{"id":"txn_9","status":"completed"}}`)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Retried != 1 {
			t.Fatalf("result = %+v, want 1 retried", result)
		}
	})

	t.Run("stale replay", func(t *testing.T) {
		repo := newFakeRepo()
		repo.transactions["production|txn_9"] = paymentmodels.PaymentTransaction{
			Environment: "production", TransactionID: "txn_9", UserID: &userID, Status: "completed", LastOccurredAt: now.Add(time.Hour),
		}
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "transaction.completed", payload)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Stale != 1 {
			t.Fatalf("result = %+v, want 1 stale", result)
		}
	})

	t.Run("owner mismatch", func(t *testing.T) {
		repo := newFakeRepo()
		repo.transactions["production|txn_9"] = paymentmodels.PaymentTransaction{
			Environment: "production", TransactionID: "txn_9", UserID: &otherID, Status: "completed", LastOccurredAt: now.Add(-time.Hour),
		}
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "transaction.completed", payload)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Ignored != 1 {
			t.Fatalf("result = %+v, want 1 ignored", result)
		}
	})

	t.Run("store errors retry claims", func(t *testing.T) {
		repo := newFakeRepo()
		repo.getTxnErr = errors.New("store down")
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "transaction.completed", payload)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Retried != 1 {
			t.Fatalf("get result = %+v, want 1 retried", result)
		}

		repo2 := newFakeRepo()
		repo2.upsertTxnErr = errors.New("store down")
		svc2 := newService(repo2, &fakeInvalidator{})
		event2 := eventWithPayload(&userID, "transaction.completed", payload)
		event2.OccurredAt = now
		if result := seedAndProcess(t, svc2, repo2, event2); result.Retried != 1 {
			t.Fatalf("upsert result = %+v, want 1 retried", result)
		}
	})
}

func TestTransactionPaymentMethodBranches(t *testing.T) {
	userID := uuid.New()
	now := time.Now().UTC()
	txnPayload := func(payments string) string {
		return `{"data":{"id":"txn_9","status":"completed","currency_code":"USD","customer_id":"ctm_1","subscription_id":"sub_1","payments":[` + payments + `]}}`
	}

	t.Run("declined and incomplete payments are skipped", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "transaction.completed", txnPayload(
			`{"payment_method_id":"","status":"captured","method_details":{"type":"card"}},`+
				`{"payment_method_id":"paymtd_bad","status":"declined","method_details":{"type":"card","card":{"type":"visa","last4":"1111"}}}`))
		event.OccurredAt = now
		result := seedAndProcess(t, svc, repo, event)
		if result.Applied != 1 {
			t.Fatalf("result = %+v, want 1 applied", result)
		}
		if _, ok := repo.methods["production|paymtd_bad"]; ok {
			t.Fatal("declined payment method was stored, want skipped")
		}
	})

	t.Run("other customer's method is not overwritten", func(t *testing.T) {
		repo := newFakeRepo()
		repo.methods["production|paymtd_1"] = paymentmodels.PaymentMethod{
			Environment: "production", PaymentMethodID: "paymtd_1", CustomerID: "ctm_other", Type: "card", LastOccurredAt: now.Add(-time.Hour),
		}
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "transaction.completed", txnPayload(
			`{"payment_method_id":"paymtd_1","status":"captured","method_details":{"type":"card","card":{"type":"visa","last4":"4242"}}}`))
		event.OccurredAt = now
		result := seedAndProcess(t, svc, repo, event)
		if result.Applied != 1 {
			t.Fatalf("result = %+v, want 1 applied", result)
		}
		if got := repo.methods["production|paymtd_1"]; got.CustomerID != "ctm_other" {
			t.Fatalf("method customer = %q, want unchanged ctm_other", got.CustomerID)
		}
	})

	t.Run("stale method is not overwritten", func(t *testing.T) {
		repo := newFakeRepo()
		repo.methods["production|paymtd_1"] = paymentmodels.PaymentMethod{
			Environment: "production", PaymentMethodID: "paymtd_1", CustomerID: "ctm_1", Type: "card", LastOccurredAt: now.Add(time.Hour), LastEventID: "evt_newer",
		}
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "transaction.completed", txnPayload(
			`{"payment_method_id":"paymtd_1","status":"captured","method_details":{"type":"card","card":{"type":"visa","last4":"4242"}}}`))
		event.OccurredAt = now
		result := seedAndProcess(t, svc, repo, event)
		if result.Applied != 1 {
			t.Fatalf("result = %+v, want 1 applied", result)
		}
		if got := repo.methods["production|paymtd_1"]; got.LastEventID != "evt_newer" {
			t.Fatalf("method last event = %q, want unchanged evt_newer", got.LastEventID)
		}
	})

	t.Run("method read and write failures still apply the transaction", func(t *testing.T) {
		repo := newFakeRepo()
		repo.getMethodErr = errors.New("store down")
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "transaction.completed", txnPayload(
			`{"payment_method_id":"paymtd_1","status":"captured","method_details":{"type":"card","card":{"type":"visa","last4":"4242"}}}`))
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Applied != 1 {
			t.Fatalf("get-fail result = %+v, want 1 applied", result)
		}

		repo2 := newFakeRepo()
		repo2.upsertMethodErr = errors.New("store down")
		svc2 := newService(repo2, &fakeInvalidator{})
		event2 := eventWithPayload(&userID, "transaction.completed", txnPayload(
			`{"payment_method_id":"paymtd_1","status":"captured","method_details":{"type":"card","card":{"type":"visa","last4":"4242"}}}`))
		event2.OccurredAt = now
		if result := seedAndProcess(t, svc2, repo2, event2); result.Applied != 1 {
			t.Fatalf("upsert-fail result = %+v, want 1 applied", result)
		}
	})

	t.Run("paypal payment without created_at enriches from paddle", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newReadService(repo, fakePaddle{method: &paddle.PaymentMethod{
			ID: "paymtd_pp", CustomerID: "ctm_1", AddressID: "add_9", Type: "paypal", PaypalEmail: "buyer@example.test",
		}})
		event := eventWithPayload(&userID, "transaction.completed", txnPayload(
			`{"payment_method_id":"paymtd_pp","status":"captured","method_details":{"type":"paypal"}}`))
		event.OccurredAt = now
		result := seedAndProcess(t, svc, repo, event)
		if result.Applied != 1 {
			t.Fatalf("result = %+v, want 1 applied", result)
		}
		got := repo.methods["production|paymtd_pp"]
		if got.PaypalEmail.String != "buyer@example.test" || got.AddressID.String != "add_9" {
			t.Fatalf("method = %+v, want enriched paypal email and address", got)
		}
		if !got.SavedAt.Valid || !got.SavedAt.Time.Equal(now) {
			t.Fatalf("saved_at = %+v, want event occurrence %v", got.SavedAt, now)
		}
	})

	t.Run("paypal payment with email needs no enrichment", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "transaction.completed", txnPayload(
			`{"payment_method_id":"paymtd_pp","status":"captured","created_at":"2026-12-16T17:08:28Z","method_details":{"type":"paypal","paypal":{"email":"payer@example.test"}}}`))
		event.OccurredAt = now
		result := seedAndProcess(t, svc, repo, event)
		if result.Applied != 1 {
			t.Fatalf("result = %+v, want 1 applied", result)
		}
		if got := repo.methods["production|paymtd_pp"]; got.PaypalEmail.String != "payer@example.test" {
			t.Fatalf("method = %+v, want payer email from payload", got)
		}
	})
}

func TestApplyPaymentMethodBranches(t *testing.T) {
	userID := uuid.New()
	now := time.Now().UTC()

	seedMethod := func(repo *fakeRepo, customerID string, lastOccurred time.Time) {
		repo.methods["production|paymtd_1"] = paymentmodels.PaymentMethod{
			Environment: "production", PaymentMethodID: "paymtd_1", CustomerID: customerID,
			Type: "card", LastOccurredAt: lastOccurred, LastEventID: "evt_seed",
		}
	}

	t.Run("stale replay", func(t *testing.T) {
		repo := newFakeRepo()
		seedMethod(repo, "ctm_1", now.Add(time.Hour))
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "payment_method.saved", `{"data":{"id":"paymtd_1","customer_id":"ctm_1","type":"card"}}`)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Stale != 1 {
			t.Fatalf("result = %+v, want 1 stale", result)
		}
	})

	t.Run("customer mismatch", func(t *testing.T) {
		repo := newFakeRepo()
		seedMethod(repo, "ctm_other", now.Add(-time.Hour))
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "payment_method.saved", `{"data":{"id":"paymtd_1","customer_id":"ctm_1","type":"card"}}`)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Ignored != 1 {
			t.Fatalf("result = %+v, want 1 ignored", result)
		}
	})

	t.Run("incomplete retries", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "payment_method.saved", `{"data":{"id":"paymtd_1","customer_id":"ctm_1"}}`)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Retried != 1 {
			t.Fatalf("result = %+v, want 1 retried", result)
		}
	})

	t.Run("store errors retry", func(t *testing.T) {
		repo := newFakeRepo()
		repo.getMethodErr = errors.New("store down")
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "payment_method.saved", `{"data":{"id":"paymtd_1","customer_id":"ctm_1","type":"card"}}`)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Retried != 1 {
			t.Fatalf("get result = %+v, want 1 retried", result)
		}

		repo2 := newFakeRepo()
		repo2.upsertMethodErr = errors.New("store down")
		svc2 := newService(repo2, &fakeInvalidator{})
		event2 := eventWithPayload(&userID, "payment_method.saved", `{"data":{"id":"paymtd_1","customer_id":"ctm_1","type":"card"}}`)
		event2.OccurredAt = now
		if result := seedAndProcess(t, svc2, repo2, event2); result.Retried != 1 {
			t.Fatalf("upsert result = %+v, want 1 retried", result)
		}
	})

	t.Run("card details from payload stored directly", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "payment_method.saved",
			`{"data":{"id":"paymtd_1","customer_id":"ctm_1","address_id":"add_1","type":"card","origin":"subscription_saved_during_purchase","card":{"type":"amex","last4":"0005","expiry_month":3,"expiry_year":2031}}}`)
		event.OccurredAt = now
		result := seedAndProcess(t, svc, repo, event)
		if result.Applied != 1 {
			t.Fatalf("result = %+v, want 1 applied", result)
		}
		got := repo.methods["production|paymtd_1"]
		if got.Brand.String != "amex" || got.Last4.String != "0005" || got.ExpiryMonth != 3 || got.ExpiryYear != 2031 || got.AddressID.String != "add_1" {
			t.Fatalf("method = %+v, want payload card details", got)
		}
		if !got.SavedAt.Valid || !got.SavedAt.Time.Equal(now) {
			t.Fatalf("saved_at = %+v, want event occurrence fallback", got.SavedAt)
		}
	})

	t.Run("enrichment fetch failure and unchanged enrichment", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newReadService(repo, fakePaddle{err: errors.New("paddle down")})
		event := eventWithPayload(&userID, "payment_method.saved", `{"data":{"id":"paymtd_1","customer_id":"ctm_1","type":"card"}}`)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Applied != 1 {
			t.Fatalf("fetch-fail result = %+v, want 1 applied", result)
		}
		if got := repo.methods["production|paymtd_1"]; got.Brand.Valid {
			t.Fatalf("method = %+v, want no brand after fetch failure", got)
		}

		repo2 := newFakeRepo()
		svc2 := newReadService(repo2, fakePaddle{method: &paddle.PaymentMethod{}})
		event2 := eventWithPayload(&userID, "payment_method.saved", `{"data":{"id":"paymtd_2","customer_id":"ctm_1","type":"paypal"}}`)
		event2.OccurredAt = now
		if result := seedAndProcess(t, svc2, repo2, event2); result.Applied != 1 {
			t.Fatalf("unchanged result = %+v, want 1 applied", result)
		}
	})

	t.Run("nil paddle skips enrichment", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "payment_method.saved", `{"data":{"id":"paymtd_1","customer_id":"ctm_1","type":"card"}}`)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Applied != 1 {
			t.Fatalf("result = %+v, want 1 applied", result)
		}
	})
}

func TestSubscriptionLinkCustomerBranches(t *testing.T) {
	userID := uuid.New()
	otherID := uuid.New()
	now := time.Now().UTC()
	payload := `{"data":{"id":"sub_1","status":"active","customer_id":"ctm_1","email":"linked@example.test"}}`

	t.Run("email from subscription event links onto customer", func(t *testing.T) {
		repo := newFakeRepo()
		repo.customers["production|ctm_1"] = paymentmodels.PaymentCustomer{
			Environment: "production", CustomerID: "ctm_1", UserID: userID, LastOccurredAt: now.Add(-time.Hour),
		}
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.updated", payload)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Applied != 1 {
			t.Fatalf("result = %+v, want 1 applied", result)
		}
		if got := repo.customers["production|ctm_1"]; got.Email.String != "linked@example.test" {
			t.Fatalf("customer email = %q, want linked@example.test", got.Email.String)
		}
	})

	t.Run("customer owned by another user is not relinked", func(t *testing.T) {
		repo := newFakeRepo()
		repo.customers["production|ctm_1"] = paymentmodels.PaymentCustomer{
			Environment: "production", CustomerID: "ctm_1", UserID: otherID, LastOccurredAt: now.Add(-time.Hour),
		}
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.updated", payload)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Applied != 1 {
			t.Fatalf("result = %+v, want 1 applied", result)
		}
		if got := repo.customers["production|ctm_1"]; got.UserID != otherID || got.Email.Valid {
			t.Fatalf("customer = %+v, want untouched other-owned row", got)
		}
	})

	t.Run("customer store error retries", func(t *testing.T) {
		repo := newFakeRepo()
		repo.custErr = errors.New("store down")
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.updated", payload)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Retried != 1 {
			t.Fatalf("result = %+v, want 1 retried", result)
		}
	})
}

func TestSweepAndUnknownEventBranches(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	t.Run("sweep cancel store error", func(t *testing.T) {
		repo := newFakeRepo()
		repo.sweepErr = errors.New("store down")
		repo.subscriptions["production|sub_1"] = paymentmodels.PaymentSubscription{
			Environment: "production", SubscriptionID: "sub_1", UserID: userID,
			Status: "active", CurrentPeriodEnd: sql.NullTime{Time: now.Add(-time.Hour), Valid: true}, LastOccurredAt: now.Add(-2 * time.Hour),
		}
		svc := newService(repo, &fakeInvalidator{})
		if _, err := svc.Sweep(ctx, services.SweepInput{Environment: "production", BatchLimit: 5, SweepTime: now}); err == nil {
			t.Fatal("Sweep succeeded, want wrapped store error")
		}
	})

	t.Run("sweep subscription cache invalidation failure is logged only", func(t *testing.T) {
		repo := newFakeRepo()
		repo.subscriptions["production|sub_1"] = paymentmodels.PaymentSubscription{
			Environment: "production", SubscriptionID: "sub_1", UserID: userID,
			Status: "active", CurrentPeriodEnd: sql.NullTime{Time: now.Add(-time.Hour), Valid: true}, LastOccurredAt: now.Add(-2 * time.Hour),
		}
		svc := paymentsvc.NewPaymentService(paymentsvc.Dependencies{
			Tx: repo, Events: repo, Subscriptions: repo, SubscriptionsWriter: repo,
			Transactions: repo, Methods: repo, Addresses: repo,
			SubscriptionCache: &fakeInvalidator{err: errors.New("cache down")},
			Telemetry:         observability.NullTelemetry{}, Environment: "production",
		})
		canceled, err := svc.Sweep(ctx, services.SweepInput{Environment: "production", BatchLimit: 5, SweepTime: now})
		if err != nil || canceled != 1 {
			t.Fatalf("Sweep = (%d, %v), want 1 canceled despite cache failure", canceled, err)
		}
	})

	t.Run("unknown event type ignored and status failure retries", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "ping.unknown", `{}`)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Ignored != 1 {
			t.Fatalf("result = %+v, want 1 ignored", result)
		}

		repo2 := newFakeRepo()
		repo2.setStatusErr = errors.New("store down")
		svc2 := newService(repo2, &fakeInvalidator{})
		event2 := eventWithPayload(&userID, "ping.unknown", `{}`)
		event2.OccurredAt = now
		if result := seedAndProcess(t, svc2, repo2, event2); result.Retried != 1 {
			t.Fatalf("result = %+v, want 1 retried", result)
		}
	})
}

func TestApplySetStatusFailureRetries(t *testing.T) {
	userID := uuid.New()
	otherID := uuid.New()
	now := time.Now().UTC()
	boom := errors.New("store down")

	run := func(t *testing.T, repo *fakeRepo, event paymentmodels.PaymentEvent) {
		t.Helper()
		repo.setStatusErr = boom
		svc := newService(repo, &fakeInvalidator{})
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Retried != 1 {
			t.Fatalf("result = %+v, want 1 retried when SetPaymentEventStatus fails", result)
		}
	}

	t.Run("customer stale and mismatch", func(t *testing.T) {
		payload := `{"data":{"id":"ctm_9","status":"active"}}`
		repo := newFakeRepo()
		repo.customers["production|ctm_9"] = paymentmodels.PaymentCustomer{
			Environment: "production", CustomerID: "ctm_9", UserID: userID, LastOccurredAt: now.Add(time.Hour),
		}
		run(t, repo, eventWithPayload(&userID, "customer.created", payload))

		repo2 := newFakeRepo()
		repo2.customers["production|ctm_9"] = paymentmodels.PaymentCustomer{
			Environment: "production", CustomerID: "ctm_9", UserID: otherID, LastOccurredAt: now.Add(-time.Hour),
		}
		run(t, repo2, eventWithPayload(&userID, "customer.created", payload))
	})

	t.Run("address stale and mismatch", func(t *testing.T) {
		payload := `{"data":{"id":"add_9","customer_id":"ctm_1","country_code":"DE"}}`
		repo := newFakeRepo()
		repo.addresses["production|add_9"] = paymentmodels.PaymentAddress{
			Environment: "production", AddressID: "add_9", CustomerID: "ctm_1", CountryCode: "DE", LastOccurredAt: now.Add(time.Hour),
		}
		run(t, repo, eventWithPayload(&userID, "address.created", payload))

		repo2 := newFakeRepo()
		repo2.addresses["production|add_9"] = paymentmodels.PaymentAddress{
			Environment: "production", AddressID: "add_9", CustomerID: "ctm_other", CountryCode: "DE", LastOccurredAt: now.Add(-time.Hour),
		}
		run(t, repo2, eventWithPayload(&userID, "address.created", payload))
	})

	t.Run("payment method stale and mismatch", func(t *testing.T) {
		payload := `{"data":{"id":"paymtd_1","customer_id":"ctm_1","type":"card"}}`
		repo := newFakeRepo()
		repo.methods["production|paymtd_1"] = paymentmodels.PaymentMethod{
			Environment: "production", PaymentMethodID: "paymtd_1", CustomerID: "ctm_1", Type: "card", LastOccurredAt: now.Add(time.Hour),
		}
		run(t, repo, eventWithPayload(&userID, "payment_method.saved", payload))

		repo2 := newFakeRepo()
		repo2.methods["production|paymtd_1"] = paymentmodels.PaymentMethod{
			Environment: "production", PaymentMethodID: "paymtd_1", CustomerID: "ctm_other", Type: "card", LastOccurredAt: now.Add(-time.Hour),
		}
		run(t, repo2, eventWithPayload(&userID, "payment_method.saved", payload))
	})

	t.Run("transaction stale and owner mismatch", func(t *testing.T) {
		payload := `{"data":{"id":"txn_9","status":"completed","currency_code":"USD","customer_id":"ctm_1"}}`
		repo := newFakeRepo()
		repo.transactions["production|txn_9"] = paymentmodels.PaymentTransaction{
			Environment: "production", TransactionID: "txn_9", UserID: &userID, Status: "completed", LastOccurredAt: now.Add(time.Hour),
		}
		run(t, repo, eventWithPayload(&userID, "transaction.completed", payload))

		repo2 := newFakeRepo()
		repo2.transactions["production|txn_9"] = paymentmodels.PaymentTransaction{
			Environment: "production", TransactionID: "txn_9", UserID: &otherID, Status: "completed", LastOccurredAt: now.Add(-time.Hour),
		}
		run(t, repo2, eventWithPayload(&userID, "transaction.completed", payload))
	})

	t.Run("subscription owner mismatch and invalid transition", func(t *testing.T) {
		repo := newFakeRepo()
		repo.subscriptions["production|sub_1"] = paymentmodels.PaymentSubscription{
			Environment: "production", SubscriptionID: "sub_1", UserID: otherID, Status: "active", LastOccurredAt: now.Add(-time.Hour),
		}
		run(t, repo, eventWithPayload(&userID, "subscription.updated", `{"data":{"id":"sub_1","status":"active","customer_id":"ctm_1"}}`))

		repo2 := newFakeRepo()
		repo2.subscriptions["production|sub_1"] = paymentmodels.PaymentSubscription{
			Environment: "production", SubscriptionID: "sub_1", UserID: userID, Status: "canceled", LastOccurredAt: now.Add(-time.Hour),
		}
		run(t, repo2, eventWithPayload(&userID, "subscription.updated", `{"data":{"id":"sub_1","status":"paused","customer_id":"ctm_1"}}`))
	})
}

func TestApplySubscriptionParsedTimestampsAndPaypalSaved(t *testing.T) {
	userID := uuid.New()
	now := time.Now().UTC()
	pausedAt := now.Add(-2 * time.Hour).Truncate(time.Second)
	canceledAt := now.Add(-3 * time.Hour).Truncate(time.Second)

	t.Run("paused_at and canceled_at come from the payload", func(t *testing.T) {
		repo := newFakeRepo()
		repo.subscriptions["production|sub_1"] = paymentmodels.PaymentSubscription{
			Environment: "production", SubscriptionID: "sub_1", UserID: userID, Status: "active", LastOccurredAt: now.Add(-4 * time.Hour),
		}
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.paused",
			`{"data":{"id":"sub_1","status":"paused","customer_id":"ctm_1","paused_at":"`+pausedAt.Format(time.RFC3339)+`"}}`)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Applied != 1 {
			t.Fatalf("paused result = %+v, want 1 applied", result)
		}
		if got := repo.subscriptions["production|sub_1"]; !got.PausedAt.Valid || !got.PausedAt.Time.Equal(pausedAt) {
			t.Fatalf("paused_at = %+v, want parsed %v", got.PausedAt, pausedAt)
		}

		repo2 := newFakeRepo()
		repo2.subscriptions["production|sub_1"] = paymentmodels.PaymentSubscription{
			Environment: "production", SubscriptionID: "sub_1", UserID: userID, Status: "active", LastOccurredAt: now.Add(-4 * time.Hour),
		}
		svc2 := newService(repo2, &fakeInvalidator{})
		event2 := eventWithPayload(&userID, "subscription.canceled",
			`{"data":{"id":"sub_1","status":"canceled","customer_id":"ctm_1","canceled_at":"`+canceledAt.Format(time.RFC3339)+`"}}`)
		event2.OccurredAt = now
		if result := seedAndProcess(t, svc2, repo2, event2); result.Applied != 1 {
			t.Fatalf("canceled result = %+v, want 1 applied", result)
		}
		if got := repo2.subscriptions["production|sub_1"]; !got.CanceledAt.Valid || !got.CanceledAt.Time.Equal(canceledAt) {
			t.Fatalf("canceled_at = %+v, want parsed %v", got.CanceledAt, canceledAt)
		}
	})

	t.Run("paused and canceled without parsed timestamps use occurrence time", func(t *testing.T) {
		repo := newFakeRepo()
		repo.subscriptions["production|sub_1"] = paymentmodels.PaymentSubscription{
			Environment: "production", SubscriptionID: "sub_1", UserID: userID, Status: "active", LastOccurredAt: now.Add(-4 * time.Hour),
		}
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "subscription.paused", `{"data":{"id":"sub_1","status":"paused","customer_id":"ctm_1"}}`)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Applied != 1 {
			t.Fatalf("paused result = %+v, want 1 applied", result)
		}
		if got := repo.subscriptions["production|sub_1"]; !got.PausedAt.Valid || !got.PausedAt.Time.Equal(now) {
			t.Fatalf("paused_at = %+v, want occurrence %v", got.PausedAt, now)
		}

		repo2 := newFakeRepo()
		repo2.subscriptions["production|sub_1"] = paymentmodels.PaymentSubscription{
			Environment: "production", SubscriptionID: "sub_1", UserID: userID, Status: "active", LastOccurredAt: now.Add(-4 * time.Hour),
		}
		svc2 := newService(repo2, &fakeInvalidator{})
		event2 := eventWithPayload(&userID, "subscription.canceled", `{"data":{"id":"sub_1","status":"canceled","customer_id":"ctm_1"}}`)
		event2.OccurredAt = now
		if result := seedAndProcess(t, svc2, repo2, event2); result.Applied != 1 {
			t.Fatalf("canceled result = %+v, want 1 applied", result)
		}
		if got := repo2.subscriptions["production|sub_1"]; !got.CanceledAt.Valid || !got.CanceledAt.Time.Equal(now) {
			t.Fatalf("canceled_at = %+v, want occurrence %v", got.CanceledAt, now)
		}
	})

	t.Run("saved paypal email stored from payload", func(t *testing.T) {
		repo := newFakeRepo()
		svc := newService(repo, &fakeInvalidator{})
		event := eventWithPayload(&userID, "payment_method.saved",
			`{"data":{"id":"paymtd_pp","customer_id":"ctm_1","type":"paypal","paypal":{"email":"saved@example.test"}}}`)
		event.OccurredAt = now
		if result := seedAndProcess(t, svc, repo, event); result.Applied != 1 {
			t.Fatalf("result = %+v, want 1 applied", result)
		}
		if got := repo.methods["production|paymtd_pp"]; got.PaypalEmail.String != "saved@example.test" {
			t.Fatalf("method = %+v, want saved paypal email", got)
		}
	})
}

func TestIngestValidationReasons(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	svc := newService(newFakeRepo(), &fakeInvalidator{})

	cases := []struct {
		name    string
		event   paymentmodels.PaymentEvent
		payload string
	}{
		{"subscription missing id", eventWithPayload(&userID, "subscription.updated", `{"data":{"status":"active"}}`), ""},
		{"subscription missing status", eventWithPayload(&userID, "subscription.updated", `{"data":{"id":"sub_1"}}`), ""},
		{"transaction missing id", eventWithPayload(&userID, "transaction.completed", `{"data":{"status":"completed","currency_code":"USD"}}`), ""},
		{"transaction missing status", eventWithPayload(&userID, "transaction.completed", `{"data":{"id":"txn_1","currency_code":"USD"}}`), ""},
		{"transaction missing currency", eventWithPayload(&userID, "transaction.completed", `{"data":{"id":"txn_1","status":"completed"}}`), ""},
		{"customer missing id", eventWithPayload(&userID, "customer.created", `{"data":{"status":"active"}}`), ""},
		{"address missing id", eventWithPayload(&userID, "address.created", `{"data":{"customer_id":"ctm_1","country_code":"DE"}}`), ""},
		{"address missing customer", eventWithPayload(&userID, "address.created", `{"data":{"id":"add_1","country_code":"DE"}}`), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.IngestEvent(ctx, tc.event); !errors.Is(err, services.ErrInvalidInput) {
				t.Fatalf("IngestEvent error = %v, want ErrInvalidInput", err)
			}
		})
	}
}
