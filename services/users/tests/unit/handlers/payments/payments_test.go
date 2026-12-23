package payments_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/auth"
	paymenthandlers "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/paddle"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository"
	paymentsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/payments"
	paymentsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/payments"
	paymentsv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/users/payments"
	paymentsconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/payments/usersv1connect"
)

type fakeEvents struct {
	paymentsrepo.PaymentEventRepository
	created     []paymentmodels.PaymentEvent
	cleanupHits int
	createErr   error
	claimErr    error
	cleanupErr  error
}

func (f *fakeEvents) CreatePaymentEvent(_ context.Context, event paymentmodels.PaymentEvent) (bool, error) {
	if f.createErr != nil {
		return false, f.createErr
	}
	f.created = append(f.created, event)
	return true, nil
}

func (f *fakeEvents) ClaimPaymentEvents(context.Context, int, time.Duration) ([]paymentmodels.PaymentEvent, error) {
	if f.claimErr != nil {
		return nil, f.claimErr
	}
	return nil, nil
}

func (f *fakeEvents) CleanupPaymentEvents(_ context.Context, _ time.Duration, _ int) (int, error) {
	if f.cleanupErr != nil {
		return 0, f.cleanupErr
	}
	f.cleanupHits++
	return 3, nil
}

type fakeSubscriptions struct {
	paymentsrepo.PaymentSubscriptionRepository
	listErr error
}

func (f fakeSubscriptions) ListDuePaymentSubscriptions(context.Context, string, time.Time, int) ([]paymentmodels.PaymentSubscription, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return nil, nil
}

type fakeTx struct {
	repos repository.Repositories
}

func (f fakeTx) WithTx(_ context.Context, fn func(repository.Repositories) error) error {
	return fn(f.repos)
}

type fakeInvalidator struct{}

func (fakeInvalidator) Invalidate(context.Context, uuid.UUID) error { return nil }

func newWorkerHandler(events *fakeEvents) *paymenthandlers.WorkerHandler {
	return newWorkerHandlerWith(events, fakeSubscriptions{})
}

func newWorkerHandlerWith(events *fakeEvents, subs fakeSubscriptions) *paymenthandlers.WorkerHandler {
	tx := fakeTx{repos: repository.Repositories{Events: events, Subscriptions: subs}}
	return paymenthandlers.NewWorker(paymenthandlers.Dependencies{Payments: paymentsvc.NewPaymentService(paymentsvc.Dependencies{Tx: tx, Events: events, Subscriptions: subs, Transactions: nil, Methods: nil, Addresses: nil, Paddle: nil, Cache: fakeInvalidator{}, SubscriptionCache: nil, Telemetry: observability.NullTelemetry{}, Environment: "production"})})
}

func TestIngestEventMapping(t *testing.T) {
	events := &fakeEvents{}
	handler := newWorkerHandler(events)
	ctx := context.Background()
	userID := uuid.New()
	occurred := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)

	req := connect.NewRequest(&paymentsv1.IngestEventRequest{
		EventId: "evt-1", Environment: "production", EventType: "subscription.created",
		OccurredAt: timestamppb.New(occurred), UserId: userID.String(),
		CustomerId: "ctm_1", SubscriptionId: "sub_1", TransactionId: "txn_1",
		Payload: []byte(`{"data":{"id":"sub_1","status":"active","customer_id":"ctm_1"}}`),
	})
	resp, err := handler.IngestEvent(ctx, req)
	if err != nil || !resp.Msg.GetInserted() {
		t.Fatalf("IngestEvent = (%+v, %v)", resp.Msg, err)
	}
	if len(events.created) != 1 {
		t.Fatalf("created events = %d, want 1", len(events.created))
	}
	stored := events.created[0]
	if stored.CustomerID.String != "ctm_1" || stored.SubscriptionID.String != "sub_1" || stored.TransactionID.String != "txn_1" {
		t.Fatalf("stored event ids = %+v", stored)
	}
	if stored.UserID == nil || *stored.UserID != userID {
		t.Fatalf("stored user id = %+v, want %v", stored.UserID, userID)
	}
}

func TestIngestEventValidation(t *testing.T) {
	handler := newWorkerHandler(&fakeEvents{})
	ctx := context.Background()

	cases := []*paymentsv1.IngestEventRequest{
		{EventType: "ping", Environment: "production", OccurredAt: timestamppb.Now(), Payload: []byte(`{}`)},
		{EventId: "e1", Environment: "production", OccurredAt: timestamppb.Now(), Payload: []byte(`{}`)},
		{EventId: "e1", EventType: "ping", Environment: "moon", OccurredAt: timestamppb.Now(), Payload: []byte(`{}`)},
		{EventId: "e1", EventType: "ping", Environment: "production", Payload: []byte(`{}`)},
		{EventId: "e1", EventType: "ping", Environment: "production", OccurredAt: timestamppb.Now()},
		{EventId: "e1", EventType: "ping", Environment: "production", OccurredAt: timestamppb.Now(), Payload: []byte(`{}`), UserId: "not-uuid"},
		{EventId: "e1", EventType: "subscription.created", Environment: "production", OccurredAt: timestamppb.Now(), Payload: []byte(`not json`)},
		{EventId: "e1", EventType: "subscription.created", Environment: "production", OccurredAt: timestamppb.Now(), Payload: []byte(`{"data":{"status":"active"}}`)},
	}
	for i, msg := range cases {
		if _, err := handler.IngestEvent(ctx, connect.NewRequest(msg)); connect.CodeOf(err) != connect.CodeInvalidArgument {
			t.Fatalf("case %d error = %v, want invalid_argument", i, err)
		}
	}
}

func TestBatchSweepCleanupHandlers(t *testing.T) {
	events := &fakeEvents{}
	handler := newWorkerHandler(events)
	ctx := context.Background()

	batchResp, err := handler.ProcessBatch(ctx, connect.NewRequest(&paymentsv1.ProcessBatchRequest{BatchLimit: 5, Lease: durationpb.New(time.Minute)}))
	if err != nil || batchResp.Msg.GetApplied() != 0 {
		t.Fatalf("ProcessBatch = (%+v, %v)", batchResp.Msg, err)
	}
	if _, err := handler.ProcessBatch(ctx, connect.NewRequest(&paymentsv1.ProcessBatchRequest{BatchLimit: 5})); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("ProcessBatch without lease error = %v, want invalid_argument", err)
	}

	badEnv := connect.NewRequest(&paymentsv1.PaymentSweepRequest{Environment: "moon", BatchLimit: 5, SweepTime: timestamppb.Now()})
	if _, err := handler.Sweep(ctx, badEnv); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("Sweep bad env error = %v, want invalid_argument", err)
	}
	noTime := connect.NewRequest(&paymentsv1.PaymentSweepRequest{Environment: "production", BatchLimit: 5})
	if _, err := handler.Sweep(ctx, noTime); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("Sweep without time error = %v, want invalid_argument", err)
	}
	sweepResp, err := handler.Sweep(ctx, connect.NewRequest(&paymentsv1.PaymentSweepRequest{Environment: "production", BatchLimit: 5, SweepTime: timestamppb.Now()}))
	if err != nil || sweepResp.Msg.GetCanceled() != 0 {
		t.Fatalf("Sweep = (%+v, %v)", sweepResp.Msg, err)
	}

	cleanupResp, err := handler.Cleanup(ctx, connect.NewRequest(&paymentsv1.PaymentCleanupRequest{BatchLimit: 5, OlderThan: durationpb.New(time.Hour)}))
	if err != nil || cleanupResp.Msg.GetDeleted() != 3 {
		t.Fatalf("Cleanup = (%+v, %v), want 3 deleted", cleanupResp.Msg, err)
	}
}

func TestNilPaymentsServiceUnimplemented(t *testing.T) {
	handler := paymenthandlers.NewWorker(paymenthandlers.Dependencies{Payments: nil})
	ctx := context.Background()
	if _, err := handler.IngestEvent(ctx, connect.NewRequest(&paymentsv1.IngestEventRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("IngestEvent error = %v, want unimplemented", err)
	}
	if _, err := handler.ProcessBatch(ctx, connect.NewRequest(&paymentsv1.ProcessBatchRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("ProcessBatch error = %v, want unimplemented", err)
	}
	if _, err := handler.Sweep(ctx, connect.NewRequest(&paymentsv1.PaymentSweepRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("Sweep error = %v, want unimplemented", err)
	}
	if _, err := handler.Cleanup(ctx, connect.NewRequest(&paymentsv1.PaymentCleanupRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("Cleanup error = %v, want unimplemented", err)
	}
}

func TestHandlerServiceErrorBranches(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("store down")

	events := &fakeEvents{createErr: boom}
	handler := newWorkerHandler(events)
	ingestReq := connect.NewRequest(&paymentsv1.IngestEventRequest{
		EventId: "e1", Environment: "production", EventType: "ping",
		OccurredAt: timestamppb.Now(), Payload: []byte(`{}`),
	})
	if _, err := handler.IngestEvent(ctx, ingestReq); connect.CodeOf(err) != connect.CodeInternal {
		t.Fatalf("IngestEvent error = %v, want internal", err)
	}

	claimEvents := &fakeEvents{claimErr: boom}
	handler = newWorkerHandler(claimEvents)
	batchReq := connect.NewRequest(&paymentsv1.ProcessBatchRequest{BatchLimit: 5, Lease: durationpb.New(time.Minute)})
	if _, err := handler.ProcessBatch(ctx, batchReq); connect.CodeOf(err) != connect.CodeInternal {
		t.Fatalf("ProcessBatch error = %v, want internal", err)
	}

	sweepHandler := newWorkerHandlerWith(&fakeEvents{}, fakeSubscriptions{listErr: boom})
	sweepReq := connect.NewRequest(&paymentsv1.PaymentSweepRequest{Environment: "production", BatchLimit: 5, SweepTime: timestamppb.Now()})
	if _, err := sweepHandler.Sweep(ctx, sweepReq); connect.CodeOf(err) != connect.CodeInternal {
		t.Fatalf("Sweep error = %v, want internal", err)
	}

	cleanupEvents := &fakeEvents{cleanupErr: boom}
	handler = newWorkerHandler(cleanupEvents)
	cleanupReq := connect.NewRequest(&paymentsv1.PaymentCleanupRequest{BatchLimit: 5, OlderThan: durationpb.New(time.Hour)})
	if _, err := handler.Cleanup(ctx, cleanupReq); connect.CodeOf(err) != connect.CodeInternal {
		t.Fatalf("Cleanup error = %v, want internal", err)
	}
}

const mutationAPIKey = "users-inbound-key-16"

var (
	mutationUserID    = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	mutationSessionID = uuid.MustParse("22222222-2222-2222-2222-222222222222")
)

type mutationSessions struct{}

func (mutationSessions) GetSessionByID(_ context.Context, id uuid.UUID) (authmodels.SessionLookup, error) {
	if id != mutationSessionID {
		return authmodels.SessionLookup{}, models.ErrNotFound
	}
	return authmodels.SessionLookup{Session: authmodels.Session{UserID: mutationUserID, ExpiresAt: time.Now().Add(time.Hour)}}, nil
}

type fakeSubscriptionLister struct {
	subs []paymentmodels.PaymentSubscription
	err  error
}

func (f fakeSubscriptionLister) ListPaymentSubscriptionsForUser(context.Context, uuid.UUID) ([]paymentmodels.PaymentSubscription, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.subs, nil
}

type fakeMutationPaddle struct {
	subscription    paddle.Subscription
	address         paddle.Address
	addressUpdate   paddle.AddressUpdate
	invoice         paddle.InvoiceURL
	invoiceErr      error
	err             error
	calls           []string
	cancelEffective string
	pauseEffective  string
	resumeEffective string
}

type fakeAddresses struct {
	addresses map[string]paymentmodels.PaymentAddress
}

func (f fakeAddresses) UpsertPaymentAddress(_ context.Context, address paymentmodels.PaymentAddress) error {
	if f.addresses == nil {
		return nil
	}
	f.addresses[address.Environment+"|"+address.AddressID] = address
	return nil
}

func (f fakeAddresses) GetPaymentAddress(_ context.Context, environment, addressID string) (paymentmodels.PaymentAddress, error) {
	address, ok := f.addresses[environment+"|"+addressID]
	if !ok {
		return paymentmodels.PaymentAddress{}, models.ErrNotFound
	}
	return address, nil
}

func (f *fakeMutationPaddle) GetInvoiceURL(context.Context, string, string) (paddle.InvoiceURL, error) {
	if f.invoiceErr != nil {
		return paddle.InvoiceURL{}, f.invoiceErr
	}
	return f.invoice, nil
}

func (f *fakeMutationPaddle) GetPaymentMethod(context.Context, string, string, string) (*paddle.PaymentMethod, error) {
	return nil, nil
}

func (f *fakeMutationPaddle) CancelSubscription(_ context.Context, _, _, effectiveFrom string) (paddle.Subscription, error) {
	f.calls = append(f.calls, "cancel")
	f.cancelEffective = effectiveFrom
	if f.err != nil {
		return paddle.Subscription{}, f.err
	}
	return f.subscription, nil
}

func (f *fakeMutationPaddle) PauseSubscription(_ context.Context, _, _, effectiveFrom string, _ time.Time, _ string) (paddle.Subscription, error) {
	f.calls = append(f.calls, "pause")
	f.pauseEffective = effectiveFrom
	if f.err != nil {
		return paddle.Subscription{}, f.err
	}
	return f.subscription, nil
}

func (f *fakeMutationPaddle) ResumeSubscription(_ context.Context, _, _, effectiveFrom, _ string) (paddle.Subscription, error) {
	f.calls = append(f.calls, "resume")
	f.resumeEffective = effectiveFrom
	if f.err != nil {
		return paddle.Subscription{}, f.err
	}
	return f.subscription, nil
}

func (f *fakeMutationPaddle) RemoveScheduledChange(context.Context, string, string) (paddle.Subscription, error) {
	f.calls = append(f.calls, "remove")
	if f.err != nil {
		return paddle.Subscription{}, f.err
	}
	return f.subscription, nil
}

func (f *fakeMutationPaddle) UpdateAddress(_ context.Context, _, _, _ string, update paddle.AddressUpdate) (paddle.Address, error) {
	f.calls = append(f.calls, "update_address")
	f.addressUpdate = update
	if f.err != nil {
		return paddle.Address{}, f.err
	}
	return f.address, nil
}

func (f *fakeMutationPaddle) GetUpdatePaymentMethodTransaction(context.Context, string, string) (string, error) {
	f.calls = append(f.calls, "update_payment_method")
	if f.err != nil {
		return "", f.err
	}
	return "txn_update_1", nil
}

func mutationSub(status, scheduledAction string, now time.Time) paymentmodels.PaymentSubscription {
	sub := paymentmodels.PaymentSubscription{
		Environment:        "production",
		SubscriptionID:     "sub_1",
		UserID:             mutationUserID,
		Status:             status,
		CurrentPeriodStart: sql.NullTime{Time: now.Add(-15 * 24 * time.Hour), Valid: true},
		CurrentPeriodEnd:   sql.NullTime{Time: now.Add(15 * 24 * time.Hour), Valid: true},
		NextBilledAt:       sql.NullTime{Time: now.Add(15 * 24 * time.Hour), Valid: true},
		LastOccurredAt:     now,
	}
	if scheduledAction != "" {
		sub.ScheduledAction = sql.NullString{String: scheduledAction, Valid: true}
		sub.ScheduledEffectiveAt = sql.NullTime{Time: now.Add(15 * 24 * time.Hour), Valid: true}
	}
	return sub
}

func newMutationClient(t *testing.T, subs []paymentmodels.PaymentSubscription, paddleFake *fakeMutationPaddle) paymentsconnect.PaymentServiceClient {
	t.Helper()
	svc := paymentsvc.NewPaymentService(paymentsvc.Dependencies{Tx: fakeTx{}, Events: nil, Subscriptions: fakeSubscriptionLister{subs: subs}, Transactions: nil, Methods: nil, Addresses: fakeAddresses{addresses: map[string]paymentmodels.PaymentAddress{
		"production|add_1": {Environment: "production", AddressID: "add_1", CustomerID: "ctm_1", CountryCode: "DE"},
	}}, Paddle: paddleFake, Cache: fakeInvalidator{}, SubscriptionCache: nil, Telemetry: observability.NullTelemetry{}, Environment: "production"})
	handler := paymenthandlers.NewPayment(paymenthandlers.Dependencies{Payments: svc})
	interceptors := connect.WithInterceptors(
		auth.NewAPIKeyInterceptor(mutationAPIKey, observability.NullTelemetry{}),
		auth.NewUserAuthInterceptor(mutationSessions{}, observability.NullTelemetry{}),
	)
	path, h := paymentsconnect.NewPaymentServiceHandler(handler, interceptors)
	mux := http.NewServeMux()
	mux.Handle(path, h)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return paymentsconnect.NewPaymentServiceClient(srv.Client(), srv.URL)
}

func mutationRequest[T any](msg *T, sessionID uuid.UUID) *connect.Request[T] {
	req := connect.NewRequest(msg)
	req.Header().Set("x-api-key", mutationAPIKey)
	if sessionID != uuid.Nil {
		req.Header().Set("X-Session-Id", sessionID.String())
	}
	return req
}

func TestPaymentMutationHandlers(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	effectiveAt := now.Add(15 * 24 * time.Hour)

	fake := &fakeMutationPaddle{subscription: paddle.Subscription{
		Status:          "active",
		ScheduledChange: &paddle.ScheduledChange{Action: "cancel", EffectiveAt: effectiveAt},
	}}
	client := newMutationClient(t, []paymentmodels.PaymentSubscription{mutationSub("active", "", now)}, fake)

	resp, err := client.CancelSubscription(ctx, mutationRequest(&paymentsv1.CancelSubscriptionRequest{}, mutationSessionID))
	if err != nil {
		t.Fatalf("CancelSubscription: %v", err)
	}
	if fake.cancelEffective != paddle.EffectiveNextBillingPeriod {
		t.Fatalf("cancel effective = %q, want default %q", fake.cancelEffective, paddle.EffectiveNextBillingPeriod)
	}
	subscription := resp.Msg.GetSubscription()
	if subscription.GetScheduledAction() != "cancel" || !subscription.GetScheduledEffectiveAt().AsTime().Equal(effectiveAt) {
		t.Fatalf("subscription = %+v, want scheduled cancel at %v", subscription, effectiveAt)
	}

	if _, err := client.CancelSubscription(ctx, mutationRequest(&paymentsv1.CancelSubscriptionRequest{
		EffectiveFrom: paymentsv1.SubscriptionEffectiveFrom(99),
	}, mutationSessionID)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("invalid enum error = %v, want invalid_argument", err)
	}

	if _, err := client.CancelSubscription(ctx, mutationRequest(&paymentsv1.CancelSubscriptionRequest{}, uuid.Nil)); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("missing session error = %v, want unauthenticated", err)
	}

	resumeAt := now.Add(45 * 24 * time.Hour)
	fake.calls = nil
	pauseResp, err := client.PauseSubscription(ctx, mutationRequest(&paymentsv1.PauseSubscriptionRequest{
		ResumeAt: timestamppb.New(resumeAt),
	}, mutationSessionID))
	if err != nil {
		t.Fatalf("PauseSubscription: %v", err)
	}
	if fake.pauseEffective != paddle.EffectiveNextBillingPeriod {
		t.Fatalf("pause effective = %q, want default %q", fake.pauseEffective, paddle.EffectiveNextBillingPeriod)
	}
	if pauseResp.Msg.GetSubscription() == nil {
		t.Fatal("PauseSubscription returned no subscription")
	}

	if _, err := client.ResumeSubscription(ctx, mutationRequest(&paymentsv1.ResumeSubscriptionRequest{}, mutationSessionID)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("empty resume error = %v, want invalid_argument", err)
	}
	fake.subscription = paddle.Subscription{Status: "active"}
	if _, err := client.ResumeSubscription(ctx, mutationRequest(&paymentsv1.ResumeSubscriptionRequest{
		EffectiveFrom: &paymentsv1.ResumeSubscriptionRequest_Immediately{Immediately: &emptypb.Empty{}},
	}, mutationSessionID)); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("resume on active unscheduled sub error = %v, want failed_precondition", err)
	}
	if fake.resumeEffective != "" {
		t.Fatalf("resume effective = %q, want no paddle call for locked subscription", fake.resumeEffective)
	}
}

func TestPaymentMutationLockedAndRemoveHandlers(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	lockedFake := &fakeMutationPaddle{}
	lockedClient := newMutationClient(t, []paymentmodels.PaymentSubscription{mutationSub("active", "cancel", now)}, lockedFake)
	if _, err := lockedClient.CancelSubscription(ctx, mutationRequest(&paymentsv1.CancelSubscriptionRequest{}, mutationSessionID)); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("locked cancel error = %v, want failed_precondition", err)
	}
	if len(lockedFake.calls) != 0 {
		t.Fatalf("paddle calls = %v, want none for locked subscription", lockedFake.calls)
	}

	removeFake := &fakeMutationPaddle{subscription: paddle.Subscription{Status: "active"}}
	removeClient := newMutationClient(t, []paymentmodels.PaymentSubscription{mutationSub("active", "pause", now)}, removeFake)
	resp, err := removeClient.RemoveScheduledChange(ctx, mutationRequest(&paymentsv1.RemoveScheduledChangeRequest{}, mutationSessionID))
	if err != nil {
		t.Fatalf("RemoveScheduledChange: %v", err)
	}
	if resp.Msg.GetSubscription().GetScheduledAction() != "" {
		t.Fatalf("scheduled action = %q, want cleared", resp.Msg.GetSubscription().GetScheduledAction())
	}
	if len(removeFake.calls) != 1 || removeFake.calls[0] != "remove" {
		t.Fatalf("paddle calls = %v, want [remove]", removeFake.calls)
	}
}

func TestGetUpdatePaymentMethodTransactionHandler(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	fake := &fakeMutationPaddle{}
	client := newMutationClient(t, []paymentmodels.PaymentSubscription{mutationSub("active", "", now)}, fake)
	resp, err := client.GetUpdatePaymentMethodTransaction(ctx, mutationRequest(&paymentsv1.GetUpdatePaymentMethodTransactionRequest{}, mutationSessionID))
	if err != nil {
		t.Fatalf("GetUpdatePaymentMethodTransaction: %v", err)
	}
	if resp.Msg.GetTransactionId() != "txn_update_1" {
		t.Fatalf("transaction_id = %q, want txn_update_1", resp.Msg.GetTransactionId())
	}
	if len(fake.calls) != 1 || fake.calls[0] != "update_payment_method" {
		t.Fatalf("paddle calls = %v, want [update_payment_method]", fake.calls)
	}

	if _, err := client.GetUpdatePaymentMethodTransaction(ctx, mutationRequest(&paymentsv1.GetUpdatePaymentMethodTransactionRequest{}, uuid.Nil)); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("missing session error = %v, want unauthenticated", err)
	}

	lockedFake := &fakeMutationPaddle{}
	lockedClient := newMutationClient(t, []paymentmodels.PaymentSubscription{mutationSub("canceled", "", now)}, lockedFake)
	if _, err := lockedClient.GetUpdatePaymentMethodTransaction(ctx, mutationRequest(&paymentsv1.GetUpdatePaymentMethodTransactionRequest{}, mutationSessionID)); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("canceled subscription error = %v, want failed_precondition", err)
	}
	if len(lockedFake.calls) != 0 {
		t.Fatalf("paddle calls = %v, want none for canceled subscription", lockedFake.calls)
	}
}

func TestUpdatePaymentAddressHandler(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	sub := mutationSub("active", "", now)
	sub.CustomerID = sql.NullString{String: "ctm_1", Valid: true}
	sub.AddressID = sql.NullString{String: "add_1", Valid: true}
	fake := &fakeMutationPaddle{address: paddle.Address{
		ID: "add_1", CustomerID: "ctm_1", FirstLine: "New Road 1", City: "Munich",
		PostalCode: "80331", Region: "BY", CountryCode: "DE", Status: "active",
	}}
	client := newMutationClient(t, []paymentmodels.PaymentSubscription{sub}, fake)
	resp, err := client.UpdatePaymentAddress(ctx, mutationRequest(&paymentsv1.UpdatePaymentAddressRequest{
		FirstLine: "New Road 1", City: "Munich", PostalCode: "80331", Region: "BY", CountryCode: "DE",
	}, mutationSessionID))
	if err != nil {
		t.Fatalf("UpdatePaymentAddress: %v", err)
	}
	address := resp.Msg.GetSubscription().GetAddress()
	if address == nil || address.City != "Munich" || address.CountryCode != "DE" || address.FirstLine != "New Road 1" {
		t.Fatalf("address = %+v, want Munich DE New Road 1", address)
	}
	if len(fake.calls) != 1 || fake.calls[0] != "update_address" {
		t.Fatalf("paddle calls = %v, want [update_address]", fake.calls)
	}

	if _, err := client.UpdatePaymentAddress(ctx, mutationRequest(&paymentsv1.UpdatePaymentAddressRequest{CountryCode: "DE"}, uuid.Nil)); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("missing session error = %v, want unauthenticated", err)
	}
}

type fakeTransactions struct {
	rows    []paymentmodels.PaymentTransaction
	total   int64
	listErr error
	byID    map[string]paymentmodels.PaymentTransaction
	getErr  error
}

func (f fakeTransactions) UpsertPaymentTransaction(context.Context, paymentmodels.PaymentTransaction) error {
	return nil
}

func (f fakeTransactions) GetPaymentTransaction(_ context.Context, environment, transactionID string) (paymentmodels.PaymentTransaction, error) {
	if f.getErr != nil {
		return paymentmodels.PaymentTransaction{}, f.getErr
	}
	row, ok := f.byID[environment+"|"+transactionID]
	if !ok {
		return paymentmodels.PaymentTransaction{}, models.ErrNotFound
	}
	return row, nil
}

func (f fakeTransactions) ListPaymentTransactionsForUser(context.Context, uuid.UUID, paymentmodels.TransactionFilter) ([]paymentmodels.PaymentTransaction, int64, error) {
	if f.listErr != nil {
		return nil, 0, f.listErr
	}
	return f.rows, f.total, nil
}

type fakeMethods struct {
	methods []paymentmodels.PaymentMethod
	listErr error
}

func (f fakeMethods) UpsertPaymentMethod(context.Context, paymentmodels.PaymentMethod) error {
	return nil
}

func (f fakeMethods) GetPaymentMethod(context.Context, string, string) (paymentmodels.PaymentMethod, error) {
	return paymentmodels.PaymentMethod{}, models.ErrNotFound
}

func (f fakeMethods) ListPaymentMethodsForUser(context.Context, uuid.UUID, string) ([]paymentmodels.PaymentMethod, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.methods, nil
}

func newReadsClient(t *testing.T, lister fakeSubscriptionLister, txns fakeTransactions, methods fakeMethods, paddleFake *fakeMutationPaddle) paymentsconnect.PaymentServiceClient {
	t.Helper()
	svc := paymentsvc.NewPaymentService(paymentsvc.Dependencies{Tx: fakeTx{}, Events: nil, Subscriptions: lister, Transactions: txns, Methods: methods, Addresses: fakeAddresses{addresses: map[string]paymentmodels.PaymentAddress{
		"production|add_1": {Environment: "production", AddressID: "add_1", CustomerID: "ctm_1", CountryCode: "DE", City: sql.NullString{String: "Berlin", Valid: true}},
	}}, Paddle: paddleFake, Cache: fakeInvalidator{}, SubscriptionCache: nil, Telemetry: observability.NullTelemetry{}, Environment: "production"})
	handler := paymenthandlers.NewPayment(paymenthandlers.Dependencies{Payments: svc})
	interceptors := connect.WithInterceptors(
		auth.NewAPIKeyInterceptor(mutationAPIKey, observability.NullTelemetry{}),
		auth.NewUserAuthInterceptor(mutationSessions{}, observability.NullTelemetry{}),
	)
	path, h := paymentsconnect.NewPaymentServiceHandler(handler, interceptors)
	mux := http.NewServeMux()
	mux.Handle(path, h)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return paymentsconnect.NewPaymentServiceClient(srv.Client(), srv.URL)
}

func TestPaymentReadHandlers(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	expiresAt := now.Add(time.Hour)

	sub := mutationSub("active", "", now)
	sub.AddressID = sql.NullString{String: "add_1", Valid: true}
	sub.CustomerID = sql.NullString{String: "ctm_1", Valid: true}

	txn := paymentmodels.PaymentTransaction{
		Environment: "production", TransactionID: "txn_1", UserID: &mutationUserID,
		SubscriptionID: sql.NullString{String: "sub_1", Valid: true},
		Status:         "completed", CurrencyCode: "USD", TotalMinor: 1000,
		InvoiceNumber: sql.NullString{String: "INV-1", Valid: true},
		BilledAt:      sql.NullTime{Time: now, Valid: true},
	}
	draft := paymentmodels.PaymentTransaction{
		Environment: "production", TransactionID: "txn_draft", UserID: &mutationUserID,
		Status: "draft", CurrencyCode: "USD", TotalMinor: 1000,
	}
	method := paymentmodels.PaymentMethod{
		Environment: "production", PaymentMethodID: "paymtd_1", CustomerID: "ctm_1",
		Type: "card", Brand: sql.NullString{String: "visa", Valid: true},
		Last4: sql.NullString{String: "4242", Valid: true}, ExpiryMonth: 12, ExpiryYear: 2030,
	}
	paddleFake := &fakeMutationPaddle{invoice: paddle.InvoiceURL{URL: "https://example.test/invoice.pdf", ExpiresAt: expiresAt}}
	client := newReadsClient(t,
		fakeSubscriptionLister{subs: []paymentmodels.PaymentSubscription{sub}},
		fakeTransactions{rows: []paymentmodels.PaymentTransaction{txn}, total: 1, byID: map[string]paymentmodels.PaymentTransaction{
			"production|txn_1": txn, "production|txn_draft": draft,
		}},
		fakeMethods{methods: []paymentmodels.PaymentMethod{method}},
		paddleFake)

	subResp, err := client.GetSubscription(ctx, mutationRequest(&paymentsv1.GetSubscriptionRequest{}, mutationSessionID))
	if err != nil {
		t.Fatalf("GetSubscription: %v", err)
	}
	gotSub := subResp.Msg.GetSubscription()
	if gotSub.GetId() != "sub_1" || gotSub.GetStatus() != "active" || gotSub.GetAddress().GetCountryCode() != "DE" || gotSub.GetAddress().GetCity() != "Berlin" {
		t.Fatalf("subscription = %+v, want sub_1 active with Berlin address", gotSub)
	}

	listResp, err := client.ListTransactions(ctx, mutationRequest(&paymentsv1.ListTransactionsRequest{
		Environment: "production", Statuses: []string{"completed"}, InvoiceContains: "INV",
		BilledFrom: timestamppb.New(now.Add(-time.Hour)), BilledTo: timestamppb.New(now.Add(time.Hour)),
		Offset: 0, PageSize: 10,
	}, mutationSessionID))
	if err != nil {
		t.Fatalf("ListTransactions: %v", err)
	}
	if listResp.Msg.GetTotalCount() != 1 || len(listResp.Msg.GetTransactions()) != 1 ||
		listResp.Msg.GetTransactions()[0].GetId() != "txn_1" || !listResp.Msg.GetTransactions()[0].GetInvoiceAvailable() ||
		listResp.Msg.GetPageSize() != 10 {
		t.Fatalf("transactions = %+v, want one available txn_1", listResp.Msg)
	}

	methodsResp, err := client.ListPaymentMethods(ctx, mutationRequest(&paymentsv1.ListPaymentMethodsRequest{Environment: "production"}, mutationSessionID))
	if err != nil {
		t.Fatalf("ListPaymentMethods: %v", err)
	}
	if len(methodsResp.Msg.GetPaymentMethods()) != 1 || methodsResp.Msg.GetPaymentMethods()[0].GetBrand() != "visa" || methodsResp.Msg.GetPaymentMethods()[0].GetLast4() != "4242" {
		t.Fatalf("methods = %+v, want visa paymtd_1", methodsResp.Msg.GetPaymentMethods())
	}

	invoiceResp, err := client.GetTransactionInvoiceURL(ctx, mutationRequest(&paymentsv1.GetTransactionInvoiceURLRequest{TransactionId: "txn_1", Environment: "production"}, mutationSessionID))
	if err != nil {
		t.Fatalf("GetTransactionInvoiceURL: %v", err)
	}
	if invoiceResp.Msg.GetUrl() != "https://example.test/invoice.pdf" || !invoiceResp.Msg.GetExpiresAt().AsTime().Equal(expiresAt) {
		t.Fatalf("invoice = %+v, want example url expiring %v", invoiceResp.Msg, expiresAt)
	}

	if _, err := client.GetTransactionInvoiceURL(ctx, mutationRequest(&paymentsv1.GetTransactionInvoiceURLRequest{TransactionId: "txn_draft", Environment: "production"}, mutationSessionID)); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("draft invoice error = %v, want failed_precondition", err)
	}
	if _, err := client.GetTransactionInvoiceURL(ctx, mutationRequest(&paymentsv1.GetTransactionInvoiceURLRequest{TransactionId: "txn_missing", Environment: "production"}, mutationSessionID)); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("missing invoice error = %v, want not_found", err)
	}
	if _, err := client.ListTransactions(ctx, mutationRequest(&paymentsv1.ListTransactionsRequest{Environment: "moon"}, mutationSessionID)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("bad env list error = %v, want invalid_argument", err)
	}
	if _, err := client.ListPaymentMethods(ctx, mutationRequest(&paymentsv1.ListPaymentMethodsRequest{Environment: "moon"}, mutationSessionID)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("bad env methods error = %v, want invalid_argument", err)
	}
	if _, err := client.GetSubscription(ctx, mutationRequest(&paymentsv1.GetSubscriptionRequest{}, uuid.Nil)); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("missing session error = %v, want unauthenticated", err)
	}
}

func TestPaymentReadHandlerErrorBranches(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	boom := errors.New("store down")

	errClient := newReadsClient(t,
		fakeSubscriptionLister{err: boom},
		fakeTransactions{listErr: boom},
		fakeMethods{listErr: boom},
		&fakeMutationPaddle{})
	if _, err := errClient.GetSubscription(ctx, mutationRequest(&paymentsv1.GetSubscriptionRequest{}, mutationSessionID)); connect.CodeOf(err) != connect.CodeInternal {
		t.Fatalf("GetSubscription error = %v, want internal", err)
	}
	if _, err := errClient.ListTransactions(ctx, mutationRequest(&paymentsv1.ListTransactionsRequest{}, mutationSessionID)); connect.CodeOf(err) != connect.CodeInternal {
		t.Fatalf("ListTransactions error = %v, want internal", err)
	}
	if _, err := errClient.ListPaymentMethods(ctx, mutationRequest(&paymentsv1.ListPaymentMethodsRequest{}, mutationSessionID)); connect.CodeOf(err) != connect.CodeInternal {
		t.Fatalf("ListPaymentMethods error = %v, want internal", err)
	}

	emptyClient := newReadsClient(t,
		fakeSubscriptionLister{},
		fakeTransactions{},
		fakeMethods{},
		&fakeMutationPaddle{})
	resp, err := emptyClient.GetSubscription(ctx, mutationRequest(&paymentsv1.GetSubscriptionRequest{}, mutationSessionID))
	if err != nil {
		t.Fatalf("GetSubscription empty: %v", err)
	}
	if resp.Msg.GetSubscription() != nil {
		t.Fatalf("subscription = %+v, want nil for no subscriptions", resp.Msg.GetSubscription())
	}

	failingPaddle := &fakeMutationPaddle{invoiceErr: models.ErrUnavailable}
	txn := paymentmodels.PaymentTransaction{
		Environment: "production", TransactionID: "txn_1", UserID: &mutationUserID,
		Status: "completed", CurrencyCode: "USD", TotalMinor: 1000,
		InvoiceNumber: sql.NullString{String: "INV-1", Valid: true},
	}
	invoiceClient := newReadsClient(t,
		fakeSubscriptionLister{subs: []paymentmodels.PaymentSubscription{mutationSub("active", "", now)}},
		fakeTransactions{byID: map[string]paymentmodels.PaymentTransaction{"production|txn_1": txn}},
		fakeMethods{},
		failingPaddle)
	if _, err := invoiceClient.GetTransactionInvoiceURL(ctx, mutationRequest(&paymentsv1.GetTransactionInvoiceURLRequest{TransactionId: "txn_1", Environment: "production"}, mutationSessionID)); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("paddle-down invoice error = %v, want unavailable", err)
	}
}

func TestPaymentHandlerNilService(t *testing.T) {
	handler := paymenthandlers.NewPayment(paymenthandlers.Dependencies{Payments: nil})
	ctx := context.Background()

	calls := []struct {
		name string
		call func() error
	}{
		{"GetSubscription", func() error {
			_, err := handler.GetSubscription(ctx, connect.NewRequest(&paymentsv1.GetSubscriptionRequest{}))
			return err
		}},
		{"ListTransactions", func() error {
			_, err := handler.ListTransactions(ctx, connect.NewRequest(&paymentsv1.ListTransactionsRequest{}))
			return err
		}},
		{"ListPaymentMethods", func() error {
			_, err := handler.ListPaymentMethods(ctx, connect.NewRequest(&paymentsv1.ListPaymentMethodsRequest{}))
			return err
		}},
		{"GetTransactionInvoiceURL", func() error {
			_, err := handler.GetTransactionInvoiceURL(ctx, connect.NewRequest(&paymentsv1.GetTransactionInvoiceURLRequest{}))
			return err
		}},
		{"GetUpdatePaymentMethodTransaction", func() error {
			_, err := handler.GetUpdatePaymentMethodTransaction(ctx, connect.NewRequest(&paymentsv1.GetUpdatePaymentMethodTransactionRequest{}))
			return err
		}},
		{"CancelSubscription", func() error {
			_, err := handler.CancelSubscription(ctx, connect.NewRequest(&paymentsv1.CancelSubscriptionRequest{}))
			return err
		}},
		{"PauseSubscription", func() error {
			_, err := handler.PauseSubscription(ctx, connect.NewRequest(&paymentsv1.PauseSubscriptionRequest{}))
			return err
		}},
		{"ResumeSubscription", func() error {
			_, err := handler.ResumeSubscription(ctx, connect.NewRequest(&paymentsv1.ResumeSubscriptionRequest{}))
			return err
		}},
		{"RemoveScheduledChange", func() error {
			_, err := handler.RemoveScheduledChange(ctx, connect.NewRequest(&paymentsv1.RemoveScheduledChangeRequest{}))
			return err
		}},
		{"UpdatePaymentAddress", func() error {
			_, err := handler.UpdatePaymentAddress(ctx, connect.NewRequest(&paymentsv1.UpdatePaymentAddressRequest{}))
			return err
		}},
	}
	for _, tc := range calls {
		if err := tc.call(); connect.CodeOf(err) != connect.CodeUnimplemented {
			t.Fatalf("%s error = %v, want unimplemented", tc.name, err)
		}
	}
}

func TestPaymentHandlerMissingUserContext(t *testing.T) {
	svc := paymentsvc.NewPaymentService(paymentsvc.Dependencies{Subscriptions: fakeSubscriptionLister{}, Telemetry: observability.NullTelemetry{}, Environment: "production"})
	handler := paymenthandlers.NewPayment(paymenthandlers.Dependencies{Payments: svc})
	ctx := context.Background()

	if _, err := handler.GetSubscription(ctx, connect.NewRequest(&paymentsv1.GetSubscriptionRequest{})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("GetSubscription error = %v, want unauthenticated", err)
	}
	if _, err := handler.ListTransactions(ctx, connect.NewRequest(&paymentsv1.ListTransactionsRequest{})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("ListTransactions error = %v, want unauthenticated", err)
	}
	if _, err := handler.ListPaymentMethods(ctx, connect.NewRequest(&paymentsv1.ListPaymentMethodsRequest{})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("ListPaymentMethods error = %v, want unauthenticated", err)
	}
	if _, err := handler.GetTransactionInvoiceURL(ctx, connect.NewRequest(&paymentsv1.GetTransactionInvoiceURLRequest{TransactionId: "txn_1"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("GetTransactionInvoiceURL error = %v, want unauthenticated", err)
	}
	if _, err := handler.GetUpdatePaymentMethodTransaction(ctx, connect.NewRequest(&paymentsv1.GetUpdatePaymentMethodTransactionRequest{})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("GetUpdatePaymentMethodTransaction error = %v, want unauthenticated", err)
	}
	if _, err := handler.CancelSubscription(ctx, connect.NewRequest(&paymentsv1.CancelSubscriptionRequest{})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("CancelSubscription error = %v, want unauthenticated", err)
	}
	if _, err := handler.PauseSubscription(ctx, connect.NewRequest(&paymentsv1.PauseSubscriptionRequest{})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("PauseSubscription error = %v, want unauthenticated", err)
	}
	if _, err := handler.ResumeSubscription(ctx, connect.NewRequest(&paymentsv1.ResumeSubscriptionRequest{
		EffectiveFrom: &paymentsv1.ResumeSubscriptionRequest_Immediately{Immediately: &emptypb.Empty{}},
	})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("ResumeSubscription error = %v, want unauthenticated", err)
	}
	if _, err := handler.RemoveScheduledChange(ctx, connect.NewRequest(&paymentsv1.RemoveScheduledChangeRequest{})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("RemoveScheduledChange error = %v, want unauthenticated", err)
	}
	if _, err := handler.UpdatePaymentAddress(ctx, connect.NewRequest(&paymentsv1.UpdatePaymentAddressRequest{CountryCode: "DE"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("UpdatePaymentAddress error = %v, want unauthenticated", err)
	}
}

func TestPaymentMutationHandlerBranches(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	pausedFake := &fakeMutationPaddle{subscription: paddle.Subscription{Status: "active"}}
	pausedClient := newMutationClient(t, []paymentmodels.PaymentSubscription{mutationSub("paused", "", now)}, pausedFake)
	resp, err := pausedClient.ResumeSubscription(ctx, mutationRequest(&paymentsv1.ResumeSubscriptionRequest{
		EffectiveFrom: &paymentsv1.ResumeSubscriptionRequest_Immediately{Immediately: &emptypb.Empty{}},
	}, mutationSessionID))
	if err != nil {
		t.Fatalf("ResumeSubscription immediate: %v", err)
	}
	if resp.Msg.GetSubscription().GetStatus() != "active" || pausedFake.resumeEffective != paddle.EffectiveImmediately {
		t.Fatalf("resume = %+v effective %q, want active immediately", resp.Msg.GetSubscription(), pausedFake.resumeEffective)
	}

	at := now.Add(24 * time.Hour)
	atFake := &fakeMutationPaddle{subscription: paddle.Subscription{Status: "active"}}
	atClient := newMutationClient(t, []paymentmodels.PaymentSubscription{mutationSub("paused", "", now)}, atFake)
	if _, err := atClient.ResumeSubscription(ctx, mutationRequest(&paymentsv1.ResumeSubscriptionRequest{
		EffectiveFrom: &paymentsv1.ResumeSubscriptionRequest_At{At: timestamppb.New(at)},
	}, mutationSessionID)); err != nil {
		t.Fatalf("ResumeSubscription at: %v", err)
	}
	if atFake.resumeEffective != at.Format(time.RFC3339) {
		t.Fatalf("resume effective = %q, want %q", atFake.resumeEffective, at.Format(time.RFC3339))
	}

	if _, err := atClient.ResumeSubscription(ctx, mutationRequest(&paymentsv1.ResumeSubscriptionRequest{
		EffectiveFrom: &paymentsv1.ResumeSubscriptionRequest_At{},
	}, mutationSessionID)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("resume nil-at error = %v, want invalid_argument", err)
	}
	if _, err := atClient.ResumeSubscription(ctx, mutationRequest(&paymentsv1.ResumeSubscriptionRequest{
		OnResume:      paymentsv1.OnResume(99),
		EffectiveFrom: &paymentsv1.ResumeSubscriptionRequest_Immediately{Immediately: &emptypb.Empty{}},
	}, mutationSessionID)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("resume bad on-resume error = %v, want invalid_argument", err)
	}
	if _, err := atClient.ResumeSubscription(ctx, mutationRequest(&paymentsv1.ResumeSubscriptionRequest{
		OnResume:      paymentsv1.OnResume_ON_RESUME_CONTINUE_EXISTING_BILLING_PERIOD,
		EffectiveFrom: &paymentsv1.ResumeSubscriptionRequest_At{At: timestamppb.New(now.Add(30 * 24 * time.Hour))},
	}, mutationSessionID)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("resume past period end error = %v, want invalid_argument", err)
	}
	if _, err := atClient.PauseSubscription(ctx, mutationRequest(&paymentsv1.PauseSubscriptionRequest{
		EffectiveFrom: paymentsv1.SubscriptionEffectiveFrom(99),
	}, mutationSessionID)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("pause bad effective-from error = %v, want invalid_argument", err)
	}
	if _, err := atClient.PauseSubscription(ctx, mutationRequest(&paymentsv1.PauseSubscriptionRequest{
		ResumeAt: timestamppb.New(now.Add(-time.Hour)),
	}, mutationSessionID)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("pause past resume-at error = %v, want invalid_argument", err)
	}

	downFake := &fakeMutationPaddle{err: models.ErrUnavailable}
	downClient := newMutationClient(t, []paymentmodels.PaymentSubscription{mutationSub("active", "", now)}, downFake)
	if _, err := downClient.CancelSubscription(ctx, mutationRequest(&paymentsv1.CancelSubscriptionRequest{}, mutationSessionID)); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("cancel paddle-down error = %v, want unavailable", err)
	}

	conflictFake := &fakeMutationPaddle{err: models.ErrConflict}
	conflictClient := newMutationClient(t, []paymentmodels.PaymentSubscription{mutationSub("active", "", now)}, conflictFake)
	if _, err := conflictClient.CancelSubscription(ctx, mutationRequest(&paymentsv1.CancelSubscriptionRequest{}, mutationSessionID)); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("cancel paddle-conflict error = %v, want failed_precondition", err)
	}

	plainFake := &fakeMutationPaddle{subscription: paddle.Subscription{Status: "active"}}
	plainClient := newMutationClient(t, []paymentmodels.PaymentSubscription{mutationSub("active", "", now)}, plainFake)
	if _, err := plainClient.RemoveScheduledChange(ctx, mutationRequest(&paymentsv1.RemoveScheduledChangeRequest{}, mutationSessionID)); err != nil {
		t.Fatalf("RemoveScheduledChange without scheduled: %v", err)
	}
	if len(plainFake.calls) != 0 {
		t.Fatalf("paddle calls = %v, want none when nothing scheduled", plainFake.calls)
	}
	if _, err := plainClient.UpdatePaymentAddress(ctx, mutationRequest(&paymentsv1.UpdatePaymentAddressRequest{CountryCode: "DEU"}, mutationSessionID)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("bad country error = %v, want invalid_argument", err)
	}
	if _, err := plainClient.UpdatePaymentAddress(ctx, mutationRequest(&paymentsv1.UpdatePaymentAddressRequest{CountryCode: "DE"}, mutationSessionID)); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("missing address error = %v, want not_found", err)
	}

	if _, err := plainClient.PauseSubscription(ctx, mutationRequest(&paymentsv1.PauseSubscriptionRequest{
		OnResume: paymentsv1.OnResume(99),
	}, mutationSessionID)); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("pause bad on-resume error = %v, want invalid_argument", err)
	}

	if _, err := plainClient.CancelSubscription(ctx, mutationRequest(&paymentsv1.CancelSubscriptionRequest{
		EffectiveFrom: paymentsv1.SubscriptionEffectiveFrom_SUBSCRIPTION_EFFECTIVE_FROM_IMMEDIATELY,
	}, mutationSessionID)); err != nil {
		t.Fatalf("CancelSubscription immediately: %v", err)
	}
	if plainFake.cancelEffective != paddle.EffectiveImmediately {
		t.Fatalf("cancel effective = %q, want %q", plainFake.cancelEffective, paddle.EffectiveImmediately)
	}

	removeErrFake := &fakeMutationPaddle{err: models.ErrUnavailable}
	removeErrClient := newMutationClient(t, []paymentmodels.PaymentSubscription{mutationSub("active", "pause", now)}, removeErrFake)
	if _, err := removeErrClient.RemoveScheduledChange(ctx, mutationRequest(&paymentsv1.RemoveScheduledChangeRequest{}, mutationSessionID)); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("remove paddle-down error = %v, want unavailable", err)
	}
}
