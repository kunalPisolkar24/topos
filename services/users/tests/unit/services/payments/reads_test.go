package payments_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/paddle"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	paymentsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/payments"
)

type fakePaddle struct {
	invoiceURL          string
	method              *paddle.PaymentMethod
	err                 error
	subscription        paddle.Subscription
	address             paddle.Address
	updateTransactionID string
}

func (f fakePaddle) GetInvoiceURL(context.Context, string, string) (paddle.InvoiceURL, error) {
	if f.err != nil {
		return paddle.InvoiceURL{}, f.err
	}
	return paddle.InvoiceURL{URL: f.invoiceURL, ExpiresAt: time.Now().UTC().Add(time.Hour)}, nil
}

func (f fakePaddle) GetPaymentMethod(context.Context, string, string, string) (*paddle.PaymentMethod, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.method, nil
}

func (f fakePaddle) UpdateAddress(context.Context, string, string, string, paddle.AddressUpdate) (paddle.Address, error) {
	if f.err != nil {
		return paddle.Address{}, f.err
	}
	return f.address, nil
}

func (f fakePaddle) GetUpdatePaymentMethodTransaction(context.Context, string, string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return f.updateTransactionID, nil
}

func (f fakePaddle) CancelSubscription(context.Context, string, string, string) (paddle.Subscription, error) {
	if f.err != nil {
		return paddle.Subscription{}, f.err
	}
	return f.subscription, nil
}

func (f fakePaddle) PauseSubscription(context.Context, string, string, string, time.Time, string) (paddle.Subscription, error) {
	if f.err != nil {
		return paddle.Subscription{}, f.err
	}
	return f.subscription, nil
}

func (f fakePaddle) ResumeSubscription(context.Context, string, string, string, string) (paddle.Subscription, error) {
	if f.err != nil {
		return paddle.Subscription{}, f.err
	}
	return f.subscription, nil
}

func (f fakePaddle) RemoveScheduledChange(context.Context, string, string) (paddle.Subscription, error) {
	if f.err != nil {
		return paddle.Subscription{}, f.err
	}
	return f.subscription, nil
}

func newReadService(repo *fakeRepo, client paddle.Client) *paymentsvc.PaymentService {
	return paymentsvc.NewPaymentService(paymentsvc.Dependencies{Tx: repo, Events: repo, Subscriptions: repo, SubscriptionsWriter: repo, Transactions: repo, Methods: repo, Addresses: repo, Paddle: client, Cache: &fakeInvalidator{}, SubscriptionCache: nil, Telemetry: observability.NullTelemetry{}, Environment: "production"})
}

func TestApplyAddressAndPaymentMethod(t *testing.T) {
	repo := newFakeRepo()
	userID := uuid.New()
	repo.customers["production|ctm_1"] = paymentmodels.PaymentCustomer{
		Environment: "production", CustomerID: "ctm_1", UserID: userID,
	}
	client := fakePaddle{method: &paddle.PaymentMethod{
		ID: "paymtd_2", CustomerID: "ctm_1", Type: "card",
		Brand: "visa", Last4: "4242", ExpiryMonth: 12, ExpiryYear: 2030,
	}}
	svc := newReadService(repo, client)
	ctx := context.Background()
	now := time.Now().UTC()

	address := eventWithPayload(nil, "address.created",
		`{"data":{"id":"add_1","customer_id":"ctm_1","country_code":"DE","first_line":"Hauptstr 1","city":"Berlin","postal_code":"10115","status":"active"}}`)
	address.CustomerID = sql.NullString{String: "ctm_1", Valid: true}
	address.OccurredAt = now
	if _, err := svc.IngestEvent(ctx, address); err != nil {
		t.Fatalf("ingest address: %v", err)
	}

	saved := eventWithPayload(nil, "payment_method.saved",
		`{"data":{"id":"paymtd_2","customer_id":"ctm_1","address_id":"add_1","type":"card","origin":"subscription_saved_during_purchase","saved_at":"2026-12-01T00:00:00Z"}}`)
	saved.CustomerID = sql.NullString{String: "ctm_1", Valid: true}
	saved.OccurredAt = now.Add(time.Minute)
	if _, err := svc.IngestEvent(ctx, saved); err != nil {
		t.Fatalf("ingest payment method: %v", err)
	}

	result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 10, Lease: time.Minute})
	if err != nil || result.Applied != 2 {
		t.Fatalf("batch = (%+v, %v), want 2 applied", result, err)
	}
	storedAddress := repo.addresses["production|add_1"]
	if storedAddress.CountryCode != "DE" || storedAddress.FirstLine.String != "Hauptstr 1" || storedAddress.City.String != "Berlin" {
		t.Fatalf("address = %+v", storedAddress)
	}
	storedMethod := repo.methods["production|paymtd_2"]
	if storedMethod.Brand.String != "visa" || storedMethod.Last4.String != "4242" || storedMethod.ExpiryMonth != 12 {
		t.Fatalf("enriched method = %+v, want visa/4242/12 from paddle fetch", storedMethod)
	}

	deleted := eventWithPayload(nil, "payment_method.deleted",
		`{"data":{"id":"paymtd_2","customer_id":"ctm_1"}}`)
	deleted.CustomerID = sql.NullString{String: "ctm_1", Valid: true}
	deleted.OccurredAt = now.Add(2 * time.Minute)
	if _, err := svc.IngestEvent(ctx, deleted); err != nil {
		t.Fatalf("ingest delete: %v", err)
	}
	if _, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 10, Lease: time.Minute}); err != nil {
		t.Fatalf("delete batch: %v", err)
	}
	methods, err := svc.ListPaymentMethods(ctx, userID, "production")
	if err != nil || len(methods) != 0 {
		t.Fatalf("methods after delete = (%v, %v), want empty", methods, err)
	}
}

func TestPauseResumeMirror(t *testing.T) {
	repo := newFakeRepo()
	svc := newService(repo, &fakeInvalidator{})
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	repo.subscriptions["production|sub_1"] = paymentmodels.PaymentSubscription{
		Environment: "production", SubscriptionID: "sub_1", UserID: userID,
		Status: "active", LastOccurredAt: now.Add(-3 * time.Hour),
	}

	scheduled := eventWithPayload(&userID, "subscription.updated",
		`{"data":{"id":"sub_1","status":"active","customer_id":"ctm_1","current_billing_period":{"ends_at":"2027-01-01T00:00:00Z"},"scheduled_change":{"action":"pause","effective_at":"2027-01-01T00:00:00Z","resume_at":"2027-03-01T00:00:00Z"}}}`)
	scheduled.OccurredAt = now.Add(-2 * time.Hour)
	_, _ = svc.IngestEvent(ctx, scheduled)
	if _, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute}); err != nil {
		t.Fatalf("scheduled pause batch: %v", err)
	}
	sub := repo.subscriptions["production|sub_1"]
	if sub.ScheduledAction.String != "pause" || !sub.ScheduledResumeAt.Valid || sub.ScheduledResumeAt.Time.Year() != 2027 || sub.ScheduledResumeAt.Time.Month() != 3 {
		t.Fatalf("scheduled pause fields = %+v", sub)
	}

	paused := eventWithPayload(&userID, "subscription.paused",
		`{"data":{"id":"sub_1","status":"paused","customer_id":"ctm_1","paused_at":"2027-01-01T00:00:00Z"}}`)
	paused.OccurredAt = now.Add(-time.Hour)
	_, _ = svc.IngestEvent(ctx, paused)
	if _, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute}); err != nil {
		t.Fatalf("paused batch: %v", err)
	}
	sub = repo.subscriptions["production|sub_1"]
	if sub.Status != "paused" || !sub.PausedAt.Valid {
		t.Fatalf("paused subscription = %+v", sub)
	}

	resumed := eventWithPayload(&userID, "subscription.resumed",
		`{"data":{"id":"sub_1","status":"active","customer_id":"ctm_1","current_billing_period":{"starts_at":"2027-03-01T00:00:00Z","ends_at":"2027-04-01T00:00:00Z"},"next_billed_at":"2027-04-01T00:00:00Z"}}`)
	resumed.OccurredAt = now
	_, _ = svc.IngestEvent(ctx, resumed)
	result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
	if err != nil || result.Applied != 1 {
		t.Fatalf("resumed batch = (%+v, %v), want 1 applied", result, err)
	}
	sub = repo.subscriptions["production|sub_1"]
	if sub.Status != "active" || !sub.NextBilledAt.Valid {
		t.Fatalf("resumed subscription = %+v", sub)
	}
}

func TestPastDueToPausedTransition(t *testing.T) {
	repo := newFakeRepo()
	svc := newService(repo, &fakeInvalidator{})
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	repo.subscriptions["production|sub_1"] = paymentmodels.PaymentSubscription{
		Environment: "production", SubscriptionID: "sub_1", UserID: userID,
		Status: "past_due", LastOccurredAt: now.Add(-time.Hour),
	}
	paused := eventWithPayload(&userID, "subscription.paused",
		`{"data":{"id":"sub_1","status":"paused","customer_id":"ctm_1","paused_at":"2027-01-01T00:00:00Z"}}`)
	paused.OccurredAt = now
	_, _ = svc.IngestEvent(ctx, paused)
	result, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute})
	if err != nil || result.Applied != 1 {
		t.Fatalf("batch = (%+v, %v), want 1 applied (past_due->paused)", result, err)
	}
	if got := repo.subscriptions["production|sub_1"]; got.Status != "paused" {
		t.Fatalf("status = %q, want paused", got.Status)
	}
}

func TestGetSubscriptionSelectsCurrentAndAddress(t *testing.T) {
	repo := newFakeRepo()
	svc := newService(repo, &fakeInvalidator{})
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	repo.addresses["production|add_1"] = paymentmodels.PaymentAddress{
		Environment: "production", AddressID: "add_1", CustomerID: "ctm_1",
		CountryCode: "DE", City: sql.NullString{String: "Berlin", Valid: true},
	}
	repo.subscriptions["production|sub_old"] = paymentmodels.PaymentSubscription{
		Environment: "production", SubscriptionID: "sub_old", UserID: userID,
		Status: "canceled", LastOccurredAt: now,
	}
	repo.subscriptions["production|sub_new"] = paymentmodels.PaymentSubscription{
		Environment: "production", SubscriptionID: "sub_new", UserID: userID,
		Status: "active", AddressID: sql.NullString{String: "add_1", Valid: true},
		CurrentPeriodEnd: sql.NullTime{Time: now.Add(time.Hour), Valid: true},
		LastOccurredAt:   now.Add(-time.Hour),
	}

	view, err := svc.GetSubscription(ctx, userID)
	if err != nil {
		t.Fatalf("GetSubscription: %v", err)
	}
	if view.Subscription == nil || view.Subscription.SubscriptionID != "sub_new" {
		t.Fatalf("selected = %+v, want sub_new (live beats newer canceled)", view.Subscription)
	}
	if view.Address == nil || view.Address.City.String != "Berlin" {
		t.Fatalf("address = %+v, want Berlin", view.Address)
	}
}

func TestListTransactionsDefaultsAndValidation(t *testing.T) {
	repo := newFakeRepo()
	svc := newService(repo, &fakeInvalidator{})
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	for _, txn := range []paymentmodels.PaymentTransaction{
		{Environment: "production", TransactionID: "txn_draft", UserID: &userID, Status: "draft", CurrencyCode: "USD", TotalMinor: 1000, BilledAt: sql.NullTime{Time: now, Valid: true}},
		{Environment: "production", TransactionID: "txn_done", UserID: &userID, Status: "completed", CurrencyCode: "USD", TotalMinor: 1000, InvoiceNumber: sql.NullString{String: "INV-1", Valid: true}, BilledAt: sql.NullTime{Time: now, Valid: true}},
	} {
		repo.transactions[subscriptionKey(txn.Environment, txn.TransactionID)] = txn
	}

	rows, total, offset, pageSize, err := svc.ListTransactions(ctx, userID, paymentmodels.TransactionFilter{})
	if err != nil || total != 1 || len(rows) != 1 || rows[0].TransactionID != "txn_done" || offset != 0 || pageSize != 20 {
		t.Fatalf("default list = (%v, %d, %d, %d, %v), want only txn_done total=1", rows, total, offset, pageSize, err)
	}
	if !paymentsvc.InvoiceAvailable(rows[0]) {
		t.Fatal("completed txn with invoice number should be invoice-available")
	}
	if _, _, _, _, err := svc.ListTransactions(ctx, userID, paymentmodels.TransactionFilter{Statuses: []string{"bogus"}}); !errors.Is(err, services.ErrInvalidInput) {
		t.Fatalf("unknown status error = %v, want ErrInvalidInput", err)
	}
	if _, _, _, _, err := svc.ListTransactions(ctx, userID, paymentmodels.TransactionFilter{Offset: -1}); !errors.Is(err, services.ErrInvalidInput) {
		t.Fatalf("negative offset error = %v, want ErrInvalidInput", err)
	}
}

func TestGetInvoiceURLOwnership(t *testing.T) {
	repo := newFakeRepo()
	userID := uuid.New()
	otherID := uuid.New()
	now := time.Now().UTC()
	repo.transactions["production|txn_1"] = paymentmodels.PaymentTransaction{
		Environment: "production", TransactionID: "txn_1", UserID: &userID,
		Status: "completed", CurrencyCode: "USD", TotalMinor: 1000,
		InvoiceNumber: sql.NullString{String: "INV-1", Valid: true},
		BilledAt:      sql.NullTime{Time: now, Valid: true},
	}
	repo.transactions["production|txn_draft"] = paymentmodels.PaymentTransaction{
		Environment: "production", TransactionID: "txn_draft", UserID: &userID,
		Status: "draft", CurrencyCode: "USD", TotalMinor: 1000,
		BilledAt: sql.NullTime{Time: now, Valid: true},
	}
	svc := newReadService(repo, fakePaddle{invoiceURL: "https://example.test/invoice.pdf"})
	ctx := context.Background()

	invoice, err := svc.GetInvoiceURL(ctx, userID, "txn_1", "production")
	if err != nil || invoice.URL == "" {
		t.Fatalf("invoice = (%+v, %v), want url", invoice, err)
	}
	if _, err := svc.GetInvoiceURL(ctx, otherID, "txn_1", "production"); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("other user error = %v, want ErrNotFound", err)
	}
	if _, err := svc.GetInvoiceURL(ctx, userID, "txn_draft", "production"); !errors.Is(err, paymentsvc.ErrInvoiceUnavailable) {
		t.Fatalf("draft invoice error = %v, want ErrInvoiceUnavailable", err)
	}
}

func TestEntitledPredicate(t *testing.T) {
	now := time.Now().UTC()
	base := paymentmodels.PaymentSubscription{
		Environment:      "production",
		Status:           "active",
		CurrentPeriodEnd: sql.NullTime{Time: now.Add(time.Hour), Valid: true},
	}
	cases := []struct {
		name string
		sub  paymentmodels.PaymentSubscription
		want bool
	}{
		{name: "active with future period", sub: base, want: true},
		{name: "trialing with future period", sub: func() paymentmodels.PaymentSubscription { s := base; s.Status = "trialing"; return s }(), want: true},
		{name: "wrong environment", sub: func() paymentmodels.PaymentSubscription { s := base; s.Environment = "sandbox"; return s }(), want: false},
		{name: "null period end", sub: func() paymentmodels.PaymentSubscription { s := base; s.CurrentPeriodEnd = sql.NullTime{}; return s }(), want: false},
		{name: "period ended", sub: func() paymentmodels.PaymentSubscription {
			s := base
			s.CurrentPeriodEnd = sql.NullTime{Time: now.Add(-time.Minute), Valid: true}
			return s
		}(), want: false},
		{name: "past due", sub: func() paymentmodels.PaymentSubscription { s := base; s.Status = "past_due"; return s }(), want: false},
		{name: "scheduled cancel already effective", sub: func() paymentmodels.PaymentSubscription {
			s := base
			s.ScheduledAction = sql.NullString{String: "cancel", Valid: true}
			s.ScheduledEffectiveAt = sql.NullTime{Time: now.Add(-time.Minute), Valid: true}
			return s
		}(), want: false},
		{name: "scheduled cancel not yet effective", sub: func() paymentmodels.PaymentSubscription {
			s := base
			s.ScheduledAction = sql.NullString{String: "cancel", Valid: true}
			s.ScheduledEffectiveAt = sql.NullTime{Time: now.Add(time.Hour), Valid: true}
			return s
		}(), want: true},
		{name: "scheduled pause already effective", sub: func() paymentmodels.PaymentSubscription {
			s := base
			s.ScheduledAction = sql.NullString{String: "pause", Valid: true}
			s.ScheduledEffectiveAt = sql.NullTime{Time: now.Add(-time.Minute), Valid: true}
			return s
		}(), want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.sub.Entitled("production", now); got != tc.want {
				t.Fatalf("Entitled = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestNormalizeTransactionFilterBranches(t *testing.T) {
	repo := newFakeRepo()
	svc := newService(repo, &fakeInvalidator{})
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	repo.transactions["production|txn_done"] = paymentmodels.PaymentTransaction{
		Environment: "production", TransactionID: "txn_done", UserID: &userID,
		Status: "completed", CurrencyCode: "USD", TotalMinor: 1000,
		InvoiceNumber: sql.NullString{String: "INV-1", Valid: true},
		BilledAt:      sql.NullTime{Time: now, Valid: true},
	}

	if _, _, _, _, err := svc.ListTransactions(ctx, userID, paymentmodels.TransactionFilter{
		BilledFrom: sql.NullTime{Time: now, Valid: true},
		BilledTo:   sql.NullTime{Time: now, Valid: true},
	}); !errors.Is(err, services.ErrInvalidInput) {
		t.Fatalf("equal billed range error = %v, want ErrInvalidInput", err)
	}
	if _, _, _, _, err := svc.ListTransactions(ctx, userID, paymentmodels.TransactionFilter{
		InvoiceContains: strings.Repeat("a", 101),
	}); !errors.Is(err, services.ErrInvalidInput) {
		t.Fatalf("long invoice filter error = %v, want ErrInvalidInput", err)
	}
	if _, _, _, _, err := svc.ListTransactions(ctx, userID, paymentmodels.TransactionFilter{
		Environment: "moon",
	}); !errors.Is(err, services.ErrInvalidInput) {
		t.Fatalf("bad environment error = %v, want ErrInvalidInput", err)
	}

	rows, total, _, pageSize, err := svc.ListTransactions(ctx, userID, paymentmodels.TransactionFilter{
		Statuses: []string{" COMPLETED ", "completed", "billed"},
		Limit:    500,
	})
	if err != nil || total != 1 || len(rows) != 1 || pageSize != 100 {
		t.Fatalf("normalized list = (%v, %d, page=%d, %v), want 1 row clamped to 100", rows, total, pageSize, err)
	}
}

func TestReadRepoErrorBranches(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	boom := errors.New("store down")

	repo := newFakeRepo()
	repo.listTxnsErr = boom
	svc := newService(repo, &fakeInvalidator{})
	if _, _, _, _, err := svc.ListTransactions(ctx, userID, paymentmodels.TransactionFilter{}); !errors.Is(err, boom) {
		t.Fatalf("list transactions error = %v, want wrapped boom", err)
	}

	repo = newFakeRepo()
	repo.listMethodsErr = boom
	svc = newService(repo, &fakeInvalidator{})
	if _, err := svc.ListPaymentMethods(ctx, userID, "production"); !errors.Is(err, boom) {
		t.Fatalf("list methods error = %v, want wrapped boom", err)
	}
	if _, err := svc.ListPaymentMethods(ctx, userID, "moon"); !errors.Is(err, services.ErrInvalidInput) {
		t.Fatalf("list methods bad env error = %v, want ErrInvalidInput", err)
	}

	repo = newFakeRepo()
	repo.listSubsErr = boom
	svc = newService(repo, &fakeInvalidator{})
	if _, err := svc.GetSubscription(ctx, userID); !errors.Is(err, boom) {
		t.Fatalf("get subscription error = %v, want wrapped boom", err)
	}
}

func TestGetSubscriptionMissingAddress(t *testing.T) {
	repo := newFakeRepo()
	userID := uuid.New()
	now := time.Now().UTC()
	repo.subscriptions["production|sub_1"] = paymentmodels.PaymentSubscription{
		Environment: "production", SubscriptionID: "sub_1", UserID: userID,
		Status: "active", AddressID: sql.NullString{String: "add_missing", Valid: true},
		LastOccurredAt: now,
	}
	svc := newService(repo, &fakeInvalidator{})
	view, err := svc.GetSubscription(context.Background(), userID)
	if err != nil {
		t.Fatalf("GetSubscription: %v", err)
	}
	if view.Subscription == nil || view.Address != nil {
		t.Fatalf("view = %+v, want subscription without address", view)
	}
}

func TestGetInvoiceURLBranches(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	repo := newFakeRepo()
	svc := newReadService(repo, fakePaddle{invoiceURL: "https://example.test/invoice.pdf"})
	if _, err := svc.GetInvoiceURL(ctx, userID, "  ", "production"); !errors.Is(err, services.ErrInvalidInput) {
		t.Fatalf("blank transaction error = %v, want ErrInvalidInput", err)
	}
	if _, err := svc.GetInvoiceURL(ctx, userID, "txn_1", "moon"); !errors.Is(err, services.ErrInvalidInput) {
		t.Fatalf("bad environment error = %v, want ErrInvalidInput", err)
	}

	repo.transactions["sandbox|txn_sb"] = paymentmodels.PaymentTransaction{
		Environment: "sandbox", TransactionID: "txn_sb", UserID: &userID,
		Status: "billed", CurrencyCode: "USD", TotalMinor: 500,
		InvoiceNumber: sql.NullString{String: "INV-SB", Valid: true},
		BilledAt:      sql.NullTime{Time: now, Valid: true},
	}
	invoice, err := svc.GetInvoiceURL(ctx, userID, "txn_sb", "")
	if err != nil || invoice.URL == "" {
		t.Fatalf("sandbox fallback invoice = (%+v, %v), want url", invoice, err)
	}

	repo.getTxnErr = errors.New("store down")
	if _, err := svc.GetInvoiceURL(ctx, userID, "txn_sb", "sandbox"); err == nil {
		t.Fatal("GetInvoiceURL with failing store succeeded, want error")
	}
	repo.getTxnErr = nil

	nilPaddleSvc := newService(repo, &fakeInvalidator{})
	if _, err := nilPaddleSvc.GetInvoiceURL(ctx, userID, "txn_sb", "sandbox"); !errors.Is(err, models.ErrUnavailable) {
		t.Fatalf("nil paddle invoice error = %v, want ErrUnavailable", err)
	}
}

func TestGetInvoiceURLPaddleErrorMapping(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	newSvc := func(paddleErr error) *paymentsvc.PaymentService {
		repo := newFakeRepo()
		repo.transactions["production|txn_1"] = paymentmodels.PaymentTransaction{
			Environment: "production", TransactionID: "txn_1", UserID: &userID,
			Status: "completed", CurrencyCode: "USD", TotalMinor: 1000,
			InvoiceNumber: sql.NullString{String: "INV-1", Valid: true},
			BilledAt:      sql.NullTime{Time: now, Valid: true},
		}
		return newReadService(repo, fakePaddle{err: paddleErr})
	}

	if _, err := newSvc(models.ErrConflict).GetInvoiceURL(ctx, userID, "txn_1", "production"); !errors.Is(err, paymentsvc.ErrInvoiceUnavailable) {
		t.Fatalf("conflict invoice error = %v, want ErrInvoiceUnavailable", err)
	}
	if _, err := newSvc(models.ErrNotFound).GetInvoiceURL(ctx, userID, "txn_1", "production"); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("not-found invoice error = %v, want ErrNotFound", err)
	}
	if _, err := newSvc(connect.NewError(connect.CodeUnavailable, errors.New("down"))).GetInvoiceURL(ctx, userID, "txn_1", "production"); !errors.Is(err, models.ErrUnavailable) {
		t.Fatalf("connect-unavailable invoice error = %v, want ErrUnavailable", err)
	}
	if _, err := newSvc(errors.New("boom")).GetInvoiceURL(ctx, userID, "txn_1", "production"); !errors.Is(err, models.ErrUnavailable) {
		t.Fatalf("generic invoice error = %v, want ErrUnavailable", err)
	}
}

func TestInvoiceAvailableBranches(t *testing.T) {
	cases := []struct {
		name string
		txn  paymentmodels.PaymentTransaction
		want bool
	}{
		{"billed with number", paymentmodels.PaymentTransaction{Status: "billed", TotalMinor: 1, InvoiceNumber: sql.NullString{String: "INV-1", Valid: true}}, true},
		{"zero total", paymentmodels.PaymentTransaction{Status: "completed", TotalMinor: 0, InvoiceNumber: sql.NullString{String: "INV-1", Valid: true}}, false},
		{"empty number", paymentmodels.PaymentTransaction{Status: "completed", TotalMinor: 1, InvoiceNumber: sql.NullString{String: "", Valid: true}}, false},
		{"null number", paymentmodels.PaymentTransaction{Status: "completed", TotalMinor: 1}, false},
		{"draft", paymentmodels.PaymentTransaction{Status: "draft", TotalMinor: 1, InvoiceNumber: sql.NullString{String: "INV-1", Valid: true}}, false},
	}
	for _, tc := range cases {
		if got := paymentsvc.InvoiceAvailable(tc.txn); got != tc.want {
			t.Fatalf("%s: InvoiceAvailable = %v, want %v", tc.name, got, tc.want)
		}
	}
}
