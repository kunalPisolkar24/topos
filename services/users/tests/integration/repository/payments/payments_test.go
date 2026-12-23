package payments_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository"
	"github.com/kunalPisolkar24/detectAI/services/users/tests/integration/support"
)

func TestMain(m *testing.M) {
	support.Main(m)
}

func newRepoWithUser(t *testing.T) (*repository.Postgres, uuid.UUID) {
	t.Helper()
	fixture := support.Postgres(t)
	support.ResetPostgres(t, fixture.Pool)
	repo := repository.New(sqlc.New(fixture.Pool), fixture.Pool)

	user := authmodels.User{
		ID:           uuid.New(),
		Email:        "pay@example.com",
		PasswordHash: sql.NullString{String: "hash", Valid: true},
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	session := authmodels.Session{
		ID: uuid.New(), UserID: user.ID,
		ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now(),
		DeviceType: "desktop",
	}
	if err := repo.RegisterUser(context.Background(), user, session, uuid.New()); err != nil {
		t.Fatalf("RegisterUser: %v", err)
	}
	return repo, user.ID
}

func TestCustomersAddressesSubscriptionsTransactions(t *testing.T) {
	repo, userID := newRepoWithUser(t)
	ctx := context.Background()
	now := time.Now()

	customer := paymentmodels.PaymentCustomer{
		Environment: "production", CustomerID: "cus-1", UserID: userID,
		Email:  sql.NullString{String: "pay@example.com", Valid: true},
		Status: sql.NullString{String: "active", Valid: true}, LastOccurredAt: now,
	}
	if err := repo.UpsertPaymentCustomer(ctx, customer); err != nil {
		t.Fatalf("UpsertPaymentCustomer: %v", err)
	}
	gotCustomer, err := repo.GetPaymentCustomer(ctx, "production", "cus-1")
	if err != nil || gotCustomer.UserID != userID {
		t.Fatalf("GetPaymentCustomer = (%+v, %v)", gotCustomer, err)
	}
	method := paymentmodels.PaymentMethod{
		Environment: "production", PaymentMethodID: "paymtd-1", CustomerID: "cus-1",
		Type: "card", Brand: sql.NullString{String: "visa", Valid: true},
		Last4:       sql.NullString{String: "4242", Valid: true},
		ExpiryMonth: 12, ExpiryYear: 2030, Status: "active",
		SavedAt: sql.NullTime{Time: now, Valid: true}, LastOccurredAt: now,
	}
	if err := repo.UpsertPaymentMethod(ctx, method); err != nil {
		t.Fatalf("UpsertPaymentMethod: %v", err)
	}
	gotMethod, err := repo.GetPaymentMethod(ctx, "production", "paymtd-1")
	if err != nil || gotMethod.Brand.String != "visa" {
		t.Fatalf("GetPaymentMethod = (%+v, %v)", gotMethod, err)
	}
	methods, err := repo.ListPaymentMethodsForUser(ctx, userID, "production")
	if err != nil || len(methods) != 1 {
		t.Fatalf("ListPaymentMethodsForUser = (%+v, %v)", methods, err)
	}

	address := paymentmodels.PaymentAddress{
		Environment: "production", AddressID: "addr-1", CustomerID: "cus-1",
		CountryCode: "IN", LastOccurredAt: now,
	}
	if err := repo.UpsertPaymentAddress(ctx, address); err != nil {
		t.Fatalf("UpsertPaymentAddress: %v", err)
	}
	gotAddress, err := repo.GetPaymentAddress(ctx, "production", "addr-1")
	if err != nil || gotAddress.CountryCode != "IN" {
		t.Fatalf("GetPaymentAddress = (%+v, %v)", gotAddress, err)
	}

	nextBilled := now.Add(-time.Hour)
	subscription := paymentmodels.PaymentSubscription{
		Environment: "production", SubscriptionID: "sub-1", UserID: userID,
		CustomerID: sql.NullString{String: "cus-1", Valid: true},
		AddressID:  sql.NullString{String: "addr-1", Valid: true},
		Status:     "active", PriceID: sql.NullString{String: "price-1", Valid: true},
		CurrentPeriodStart: sql.NullTime{Time: now.Add(-time.Hour * 24 * 30), Valid: true},
		CurrentPeriodEnd:   sql.NullTime{Time: now.Add(-time.Hour), Valid: true},
		NextBilledAt:       sql.NullTime{Time: nextBilled, Valid: true},
		LastOccurredAt:     now,
	}
	if err := repo.UpsertPaymentSubscription(ctx, subscription); err != nil {
		t.Fatalf("UpsertPaymentSubscription: %v", err)
	}
	gotSub, err := repo.GetPaymentSubscription(ctx, "production", "sub-1")
	if err != nil || gotSub.Status != "active" {
		t.Fatalf("GetPaymentSubscription = (%+v, %v)", gotSub, err)
	}
	subs, err := repo.ListPaymentSubscriptionsForUser(ctx, userID)
	if err != nil || len(subs) != 1 {
		t.Fatalf("ListPaymentSubscriptionsForUser = (%+v, %v)", subs, err)
	}
	due, err := repo.ListDuePaymentSubscriptions(ctx, "production", now, 10)
	if err != nil || len(due) != 1 || due[0].SubscriptionID != "sub-1" {
		t.Fatalf("ListDuePaymentSubscriptions = (%+v, %v), want sub-1 due", due, err)
	}

	transaction := paymentmodels.PaymentTransaction{
		Environment: "production", TransactionID: "txn-1", UserID: &userID,
		CustomerID:     sql.NullString{String: "cus-1", Valid: true},
		SubscriptionID: sql.NullString{String: "sub-1", Valid: true},
		Status:         "paid", SubtotalMinor: 1000, TaxMinor: 180, TotalMinor: 1180,
		LastOccurredAt: now,
	}
	if err := repo.UpsertPaymentTransaction(ctx, transaction); err != nil {
		t.Fatalf("UpsertPaymentTransaction: %v", err)
	}
	gotTxn, err := repo.GetPaymentTransaction(ctx, "production", "txn-1")
	if err != nil || gotTxn.TotalMinor != 1180 {
		t.Fatalf("GetPaymentTransaction = (%+v, %v)", gotTxn, err)
	}
	txns, total, err := repo.ListPaymentTransactionsForUser(ctx, userID, paymentmodels.TransactionFilter{Limit: 10})
	if err != nil || len(txns) != 1 || total != 1 {
		t.Fatalf("ListPaymentTransactionsForUser = (%+v, %d, %v)", txns, total, err)
	}
}

func TestEventLifecycle(t *testing.T) {
	repo, userID := newRepoWithUser(t)
	ctx := context.Background()
	now := time.Now()

	event := paymentmodels.PaymentEvent{
		Environment: "production", EventID: "evt-1", EventType: "subscription.created",
		OccurredAt: now, UserID: &userID, Payload: []byte(`{}`), Status: "received", Attempts: 0,
	}
	inserted, err := repo.CreatePaymentEvent(ctx, event)
	if err != nil || !inserted {
		t.Fatalf("CreatePaymentEvent = (%v, %v), want inserted", inserted, err)
	}
	inserted, err = repo.CreatePaymentEvent(ctx, event)
	if err != nil || inserted {
		t.Fatalf("duplicate CreatePaymentEvent = (%v, %v), want not inserted", inserted, err)
	}

	got, err := repo.GetPaymentEvent(ctx, "evt-1")
	if err != nil || got.EventType != "subscription.created" {
		t.Fatalf("GetPaymentEvent = (%+v, %v)", got, err)
	}

	claimed, err := repo.ClaimPaymentEvents(ctx, 10, time.Minute)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("ClaimPaymentEvents = (%+v, %v), want 1 claimed", claimed, err)
	}

	if err := repo.MarkPaymentEventFailed(ctx, "evt-1", "boom", now.Add(time.Minute)); err != nil {
		t.Fatalf("MarkPaymentEventFailed: %v", err)
	}
	if err := repo.ReleasePaymentEvent(ctx, "evt-1"); err != nil {
		t.Fatalf("ReleasePaymentEvent: %v", err)
	}
	if err := repo.SetPaymentEventStatus(ctx, "evt-1", "ignored", "invalid subscription transition: active -> trialing"); err != nil {
		t.Fatalf("SetPaymentEventStatus: %v", err)
	}
	got, err = repo.GetPaymentEvent(ctx, "evt-1")
	if err != nil || got.LastError.String != "invalid subscription transition: active -> trialing" {
		t.Fatalf("GetPaymentEvent after SetPaymentEventStatus = (%+v, %v), want last_error recorded", got, err)
	}
	if err := repo.MarkPaymentEventApplied(ctx, "evt-1", now); err != nil {
		t.Fatalf("MarkPaymentEventApplied: %v", err)
	}

	deleted, err := repo.CleanupPaymentEvents(ctx, -time.Hour, 10)
	if err != nil {
		t.Fatalf("CleanupPaymentEvents: %v", err)
	}
	_ = deleted
}

func TestCleanupRetentionKeepsYoungIgnoredRows(t *testing.T) {
	fixture := support.Postgres(t)
	support.ResetPostgres(t, fixture.Pool)
	repo := repository.New(sqlc.New(fixture.Pool), fixture.Pool)
	ctx := context.Background()

	seed := func(eventID, status string, ageDays int) {
		t.Helper()
		event := paymentmodels.PaymentEvent{
			Environment: "production", EventID: eventID, EventType: "ping",
			OccurredAt: time.Now(), Payload: []byte(`{}`), Status: status,
		}
		if _, err := repo.CreatePaymentEvent(ctx, event); err != nil {
			t.Fatalf("CreatePaymentEvent %s: %v", eventID, err)
		}
		age := fmt.Sprintf("interval '%d days'", ageDays)
		if _, err := fixture.Pool.Exec(ctx, "UPDATE payment_events SET created_at = now() - "+age+" WHERE event_id = $1", eventID); err != nil {
			t.Fatalf("age %s: %v", eventID, err)
		}
	}
	seed("evt-applied-8", "applied", 8)
	seed("evt-ignored-8", "ignored", 8)
	seed("evt-ignored-15", "ignored", 15)

	deleted, err := repo.CleanupPaymentEvents(ctx, 7*24*time.Hour, 10)
	if err != nil {
		t.Fatalf("CleanupPaymentEvents: %v", err)
	}
	if deleted != 2 {
		t.Fatalf("deleted = %d, want 2 (8d applied + 15d ignored)", deleted)
	}
	if _, err := repo.GetPaymentEvent(ctx, "evt-applied-8"); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("8d applied error = %v, want ErrNotFound", err)
	}
	if _, err := repo.GetPaymentEvent(ctx, "evt-ignored-8"); err != nil {
		t.Fatalf("8d ignored should be retained: %v", err)
	}
	if _, err := repo.GetPaymentEvent(ctx, "evt-ignored-15"); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("15d ignored error = %v, want ErrNotFound", err)
	}
}

func TestUpsertStaleGuardOwnerImmutabilityAndSweepCancel(t *testing.T) {
	repo, userID := newRepoWithUser(t)
	ctx := context.Background()
	now := time.Now().UTC()

	other := authmodels.User{
		ID:           uuid.New(),
		Email:        "other@example.com",
		PasswordHash: sql.NullString{String: "hash", Valid: true},
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	otherSession := authmodels.Session{
		ID: uuid.New(), UserID: other.ID,
		ExpiresAt: now.Add(time.Hour), CreatedAt: now, DeviceType: "desktop",
	}
	if err := repo.RegisterUser(ctx, other, otherSession, uuid.New()); err != nil {
		t.Fatalf("RegisterUser other: %v", err)
	}

	sub := paymentmodels.PaymentSubscription{
		Environment: "production", SubscriptionID: "sub-guard", UserID: userID,
		Status:           "active",
		PriceID:          sql.NullString{String: "price-1", Valid: true},
		CurrentPeriodEnd: sql.NullTime{Time: now.Add(24 * time.Hour), Valid: true},
		LastEventID:      "evt-new",
		LastOccurredAt:   now,
	}
	if err := repo.UpsertPaymentSubscription(ctx, sub); err != nil {
		t.Fatalf("UpsertPaymentSubscription: %v", err)
	}

	stale := sub
	stale.Status = "canceled"
	stale.LastEventID = "evt-old"
	stale.LastOccurredAt = now.Add(-time.Hour)
	if err := repo.UpsertPaymentSubscription(ctx, stale); err != nil {
		t.Fatalf("UpsertPaymentSubscription stale: %v", err)
	}
	got, err := repo.GetPaymentSubscription(ctx, "production", "sub-guard")
	if err != nil || got.Status != "active" {
		t.Fatalf("stale upsert overwrote newer row: %+v, %v", got, err)
	}

	sameEvent := sub
	sameEvent.PriceID = sql.NullString{String: "price-2", Valid: true}
	if err := repo.UpsertPaymentSubscription(ctx, sameEvent); err != nil {
		t.Fatalf("UpsertPaymentSubscription same-event: %v", err)
	}
	got, err = repo.GetPaymentSubscription(ctx, "production", "sub-guard")
	if err != nil || got.PriceID.String != "price-2" {
		t.Fatalf("same-event upsert blocked (enrichment path): %+v, %v", got, err)
	}

	reassign := sub
	reassign.UserID = other.ID
	reassign.LastEventID = "evt-reassign"
	reassign.LastOccurredAt = now.Add(time.Hour)
	if err := repo.UpsertPaymentSubscription(ctx, reassign); err != nil {
		t.Fatalf("UpsertPaymentSubscription reassign: %v", err)
	}
	got, err = repo.GetPaymentSubscription(ctx, "production", "sub-guard")
	if err != nil || got.UserID != userID {
		t.Fatalf("owner reassigned by upsert: %+v, %v", got, err)
	}

	due := paymentmodels.PaymentSubscription{
		Environment: "production", SubscriptionID: "sub-due", UserID: userID,
		Status:           "active",
		CurrentPeriodEnd: sql.NullTime{Time: now.Add(-time.Hour), Valid: true},
		LastEventID:      "evt-due",
		LastOccurredAt:   now.Add(-2 * time.Hour),
	}
	if err := repo.UpsertPaymentSubscription(ctx, due); err != nil {
		t.Fatalf("UpsertPaymentSubscription due: %v", err)
	}
	canceled, err := repo.SweepCancelPaymentSubscription(ctx, "production", "sub-due", now)
	if err != nil || !canceled {
		t.Fatalf("SweepCancelPaymentSubscription = (%v, %v), want true", canceled, err)
	}

	renewed := due
	renewed.Status = "active"
	renewed.CurrentPeriodEnd = sql.NullTime{Time: now.Add(24 * time.Hour), Valid: true}
	renewed.LastEventID = "evt-renew"
	renewed.LastOccurredAt = now.Add(time.Hour)
	if err := repo.UpsertPaymentSubscription(ctx, renewed); err != nil {
		t.Fatalf("UpsertPaymentSubscription renewed: %v", err)
	}
	canceled, err = repo.SweepCancelPaymentSubscription(ctx, "production", "sub-due", now.Add(2*time.Hour))
	if err != nil || canceled {
		t.Fatalf("SweepCancelPaymentSubscription after renewal = (%v, %v), want false", canceled, err)
	}
	got, err = repo.GetPaymentSubscription(ctx, "production", "sub-due")
	if err != nil || got.Status != "active" {
		t.Fatalf("renewed subscription canceled by sweep: %+v, %v", got, err)
	}
}
