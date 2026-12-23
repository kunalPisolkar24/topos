package paddle_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/paddle"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

type capturedRequest struct {
	method string
	path   string
	auth   string
	body   []byte
}

func newTestClient(t *testing.T, status int, response string, captured *capturedRequest) paddle.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*captured = capturedRequest{method: r.Method, path: r.URL.Path, auth: r.Header.Get("Authorization"), body: body}
		w.Header().Set("Content-Type", "application/json")
		if status != 0 {
			w.WriteHeader(status)
		}
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(server.Close)
	client, err := paddle.NewWithBaseURL("test-key", time.Second, observability.NullTelemetry{}, server.URL)
	if err != nil {
		t.Fatalf("NewWithBaseURL: %v", err)
	}
	return client
}

func decodeBody(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode body %q: %v", raw, err)
	}
	return body
}

const scheduledCancelResponse = `{"data":{"id":"sub_1","status":"active",` +
	`"current_billing_period":{"starts_at":"2026-12-01T00:00:00Z","ends_at":"2027-01-01T00:00:00Z"},` +
	`"next_billed_at":"2027-01-01T00:00:00Z",` +
	`"scheduled_change":{"action":"cancel","effective_at":"2027-01-01T00:00:00Z","resume_at":null}}}`

func TestCancelSubscriptionRequestAndResponse(t *testing.T) {
	var captured capturedRequest
	client := newTestClient(t, 0, scheduledCancelResponse, &captured)

	sub, err := client.CancelSubscription(context.Background(), "production", "sub_1", paddle.EffectiveNextBillingPeriod)
	if err != nil {
		t.Fatalf("CancelSubscription: %v", err)
	}
	if captured.method != http.MethodPost || captured.path != "/subscriptions/sub_1/cancel" {
		t.Fatalf("request = %s %s, want POST /subscriptions/sub_1/cancel", captured.method, captured.path)
	}
	if captured.auth != "Bearer test-key" {
		t.Fatalf("authorization = %q, want bearer test-key", captured.auth)
	}
	if got := decodeBody(t, captured.body)["effective_from"]; got != paddle.EffectiveNextBillingPeriod {
		t.Fatalf("effective_from = %v, want %q", got, paddle.EffectiveNextBillingPeriod)
	}
	if sub.ID != "sub_1" || sub.Status != "active" || sub.ScheduledChange == nil ||
		sub.ScheduledChange.Action != "cancel" ||
		!sub.ScheduledChange.EffectiveAt.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) ||
		!sub.CurrentPeriodEnd.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("subscription = %+v (scheduled=%+v)", sub, sub.ScheduledChange)
	}
}

func TestPauseSubscriptionRequestBody(t *testing.T) {
	var captured capturedRequest
	client := newTestClient(t, 0, scheduledCancelResponse, &captured)
	resumeAt := time.Date(2027, 2, 1, 12, 30, 0, 0, time.UTC)

	if _, err := client.PauseSubscription(context.Background(), "production", "sub_1",
		paddle.EffectiveNextBillingPeriod, resumeAt, paddle.OnResumeContinueExistingBillingPeriod); err != nil {
		t.Fatalf("PauseSubscription: %v", err)
	}
	body := decodeBody(t, captured.body)
	if captured.method != http.MethodPost || captured.path != "/subscriptions/sub_1/pause" {
		t.Fatalf("request = %s %s, want POST /subscriptions/sub_1/pause", captured.method, captured.path)
	}
	if body["resume_at"] != resumeAt.Format(time.RFC3339) {
		t.Fatalf("resume_at = %v, want %q", body["resume_at"], resumeAt.Format(time.RFC3339))
	}
	if body["on_resume"] != paddle.OnResumeContinueExistingBillingPeriod {
		t.Fatalf("on_resume = %v, want %q", body["on_resume"], paddle.OnResumeContinueExistingBillingPeriod)
	}

	if _, err := client.PauseSubscription(context.Background(), "production", "sub_1",
		paddle.EffectiveImmediately, time.Time{}, paddle.OnResumeStartNewBillingPeriod); err != nil {
		t.Fatalf("PauseSubscription indefinite: %v", err)
	}
	body = decodeBody(t, captured.body)
	if _, present := body["resume_at"]; present {
		t.Fatalf("resume_at present (%v), want omitted for indefinite pause", body["resume_at"])
	}
	if _, present := body["on_resume"]; present {
		t.Fatalf("on_resume present (%v), want omitted without resume_at", body["on_resume"])
	}
}

func TestResumeAndRemoveScheduledChangeRequests(t *testing.T) {
	var captured capturedRequest
	client := newTestClient(t, 0, scheduledCancelResponse, &captured)

	if _, err := client.ResumeSubscription(context.Background(), "production", "sub_1",
		"2027-02-01T00:00:00Z", paddle.OnResumeStartNewBillingPeriod); err != nil {
		t.Fatalf("ResumeSubscription: %v", err)
	}
	if captured.method != http.MethodPost || captured.path != "/subscriptions/sub_1/resume" {
		t.Fatalf("request = %s %s, want POST /subscriptions/sub_1/resume", captured.method, captured.path)
	}
	body := decodeBody(t, captured.body)
	if body["effective_from"] != "2027-02-01T00:00:00Z" || body["on_resume"] != paddle.OnResumeStartNewBillingPeriod {
		t.Fatalf("body = %v", body)
	}

	if _, err := client.RemoveScheduledChange(context.Background(), "production", "sub_1"); err != nil {
		t.Fatalf("RemoveScheduledChange: %v", err)
	}
	if captured.method != http.MethodPatch || captured.path != "/subscriptions/sub_1" {
		t.Fatalf("request = %s %s, want PATCH /subscriptions/sub_1", captured.method, captured.path)
	}
	body = decodeBody(t, captured.body)
	value, present := body["scheduled_change"]
	if !present || value != nil {
		t.Fatalf("scheduled_change = (%v, present=%v), want explicit null", value, present)
	}
}

func TestGetUpdatePaymentMethodTransactionRequestAndResponse(t *testing.T) {
	var captured capturedRequest
	client := newTestClient(t, 0, `{"data":{"id":"txn_1","status":"ready"}}`, &captured)

	transactionID, err := client.GetUpdatePaymentMethodTransaction(context.Background(), "production", "sub_1")
	if err != nil {
		t.Fatalf("GetUpdatePaymentMethodTransaction: %v", err)
	}
	if transactionID != "txn_1" {
		t.Fatalf("transaction id = %q, want txn_1", transactionID)
	}
	if captured.method != http.MethodGet || captured.path != "/subscriptions/sub_1/update-payment-method-transaction" {
		t.Fatalf("request = %s %s, want GET /subscriptions/sub_1/update-payment-method-transaction", captured.method, captured.path)
	}
	if captured.auth != "Bearer test-key" {
		t.Fatalf("authorization = %q, want bearer test-key", captured.auth)
	}
}

func TestUpdateAddressRequestAndResponse(t *testing.T) {
	var captured capturedRequest
	client := newTestClient(t, 0, `{"data":{"id":"add_1","customer_id":"ctm_1","description":null,"first_line":null,"second_line":null,"city":"Munich","postal_code":"80331","region":"BY","country_code":"DE","status":"active","updated_at":"2026-12-17T13:14:53.098385Z"}}`, &captured)

	address, err := client.UpdateAddress(context.Background(), "production", "ctm_1", "add_1", paddle.AddressUpdate{
		City: "Munich", PostalCode: "80331", Region: "BY", CountryCode: "DE",
	})
	if err != nil {
		t.Fatalf("UpdateAddress: %v", err)
	}
	if address.ID != "add_1" || address.CustomerID != "ctm_1" || address.City != "Munich" || address.CountryCode != "DE" {
		t.Fatalf("address = %+v, want add_1/ctm_1 Munich DE", address)
	}
	if address.UpdatedAt.IsZero() || address.UpdatedAt.Year() != 2026 || address.UpdatedAt.Month() != 12 || address.UpdatedAt.Day() != 17 {
		t.Fatalf("updated_at = %v, want 2026-12-17 from response", address.UpdatedAt)
	}
	if captured.method != http.MethodPatch || captured.path != "/customers/ctm_1/addresses/add_1" {
		t.Fatalf("request = %s %s, want PATCH /customers/ctm_1/addresses/add_1", captured.method, captured.path)
	}
	if captured.auth != "Bearer test-key" {
		t.Fatalf("authorization = %q, want bearer test-key", captured.auth)
	}
	body := decodeBody(t, captured.body)
	if body["city"] != "Munich" || body["country_code"] != "DE" {
		t.Fatalf("body = %v, want city Munich and country_code DE", body)
	}
	if value, present := body["first_line"]; !present || value != nil {
		t.Fatalf("first_line = (%v, present=%v), want explicit null to clear", value, present)
	}
}

func TestSubscriptionErrorMapping(t *testing.T) {
	cases := []struct {
		name   string
		status int
		want   error
	}{
		{"bad request", http.StatusBadRequest, models.ErrInvalidArgument},
		{"not found", http.StatusNotFound, models.ErrNotFound},
		{"conflict", http.StatusConflict, models.ErrConflict},
		{"rate limited", http.StatusTooManyRequests, models.ErrUnavailable},
		{"server error", http.StatusInternalServerError, models.ErrUnavailable},
	}
	for _, tc := range cases {
		var captured capturedRequest
		client := newTestClient(t, tc.status, `{"error":{"code":"some_error"}}`, &captured)
		_, err := client.CancelSubscription(context.Background(), "production", "sub_1", paddle.EffectiveNextBillingPeriod)
		if !errors.Is(err, tc.want) {
			t.Fatalf("%s: error = %v, want %v", tc.name, err, tc.want)
		}
	}
}

func TestNullClientMutationsUnavailable(t *testing.T) {
	var client paddle.Client = paddle.Null{}
	ctx := context.Background()
	if _, err := client.CancelSubscription(ctx, "production", "sub_1", paddle.EffectiveImmediately); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("CancelSubscription error = %v, want unavailable", err)
	}
	if _, err := client.PauseSubscription(ctx, "production", "sub_1", paddle.EffectiveImmediately, time.Time{}, ""); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("PauseSubscription error = %v, want unavailable", err)
	}
	if _, err := client.ResumeSubscription(ctx, "production", "sub_1", paddle.EffectiveImmediately, ""); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("ResumeSubscription error = %v, want unavailable", err)
	}
	if _, err := client.RemoveScheduledChange(ctx, "production", "sub_1"); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("RemoveScheduledChange error = %v, want unavailable", err)
	}
	if _, err := client.GetUpdatePaymentMethodTransaction(ctx, "production", "sub_1"); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("GetUpdatePaymentMethodTransaction error = %v, want unavailable", err)
	}
	if _, err := client.UpdateAddress(ctx, "production", "ctm_1", "add_1", paddle.AddressUpdate{CountryCode: "DE"}); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("UpdateAddress error = %v, want unavailable", err)
	}
	if _, err := client.GetInvoiceURL(ctx, "production", "txn_1"); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("GetInvoiceURL error = %v, want unavailable", err)
	}
	if _, err := client.GetPaymentMethod(ctx, "production", "ctm_1", "paymtd_1"); connect.CodeOf(err) != connect.CodeUnavailable {
		t.Fatalf("GetPaymentMethod error = %v, want unavailable", err)
	}
}

func TestNewClientAndUnknownEnvironment(t *testing.T) {
	client, err := paddle.New("test-key", time.Second, observability.NullTelemetry{})
	if err != nil || client == nil {
		t.Fatalf("New = (%v, %v), want client", client, err)
	}
	if _, err := client.GetInvoiceURL(context.Background(), "moon", "txn_1"); err == nil {
		t.Fatal("GetInvoiceURL with unknown environment succeeded, want error")
	}
	if _, err := client.GetPaymentMethod(context.Background(), "moon", "ctm_1", "paymtd_1"); err == nil {
		t.Fatal("GetPaymentMethod with unknown environment succeeded, want error")
	}
}

func TestGetInvoiceURLRequestAndResponse(t *testing.T) {
	var captured capturedRequest
	client := newTestClient(t, 0, `{"data":{"url":"https://example.test/invoice.pdf"}}`, &captured)

	invoice, err := client.GetInvoiceURL(context.Background(), "production", "txn_1")
	if err != nil {
		t.Fatalf("GetInvoiceURL: %v", err)
	}
	if invoice.URL != "https://example.test/invoice.pdf" || invoice.ExpiresAt.IsZero() {
		t.Fatalf("invoice = %+v, want url with default expiry", invoice)
	}
	if captured.method != http.MethodGet || captured.path != "/transactions/txn_1/invoice" {
		t.Fatalf("request = %s %s, want GET /transactions/txn_1/invoice", captured.method, captured.path)
	}
	if captured.auth != "Bearer test-key" {
		t.Fatalf("authorization = %q, want bearer test-key", captured.auth)
	}
}

func TestGetInvoiceURLExpiresHeaderAndErrors(t *testing.T) {
	expires := time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Expires", expires.Format(http.TimeFormat))
		_, _ = w.Write([]byte(`{"data":{"url":"https://example.test/invoice.pdf"}}`))
	}))
	t.Cleanup(server.Close)
	client, err := paddle.NewWithBaseURL("test-key", time.Second, observability.NullTelemetry{}, server.URL)
	if err != nil {
		t.Fatalf("NewWithBaseURL: %v", err)
	}
	invoice, err := client.GetInvoiceURL(context.Background(), "production", "txn_1")
	if err != nil {
		t.Fatalf("GetInvoiceURL: %v", err)
	}
	if !invoice.ExpiresAt.Equal(expires) {
		t.Fatalf("expires = %v, want %v from Expires header", invoice.ExpiresAt, expires)
	}

	var captured capturedRequest
	missing := newTestClient(t, 0, `{"data":{}}`, &captured)
	if _, err := missing.GetInvoiceURL(context.Background(), "production", "txn_1"); err == nil {
		t.Fatal("GetInvoiceURL with empty url succeeded, want error")
	}

	notFound := newTestClient(t, http.StatusNotFound, `{"error":{"code":"not_found"}}`, &captured)
	if _, err := notFound.GetInvoiceURL(context.Background(), "production", "txn_1"); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("GetInvoiceURL 404 error = %v, want ErrNotFound", err)
	}
}

func TestGetPaymentMethodCardAndPaypal(t *testing.T) {
	var captured capturedRequest
	card := newTestClient(t, 0, `{"data":{"id":"paymtd_1","customer_id":"ctm_1","address_id":"add_1","type":"card","card":{"type":"visa","last4":"4242","expiry_month":12,"expiry_year":2030}}}`, &captured)
	method, err := card.GetPaymentMethod(context.Background(), "production", "ctm_1", "paymtd_1")
	if err != nil {
		t.Fatalf("GetPaymentMethod card: %v", err)
	}
	if method.ID != "paymtd_1" || method.CustomerID != "ctm_1" || method.AddressID != "add_1" ||
		method.Type != "card" || method.Brand != "visa" || method.Last4 != "4242" ||
		method.ExpiryMonth != 12 || method.ExpiryYear != 2030 {
		t.Fatalf("method = %+v, want visa paymtd_1", method)
	}
	if captured.method != http.MethodGet || captured.path != "/customers/ctm_1/payment-methods/paymtd_1" {
		t.Fatalf("request = %s %s, want GET payment method path", captured.method, captured.path)
	}

	paypal := newTestClient(t, 0, `{"data":{"id":"paymtd_2","customer_id":"ctm_1","type":"paypal","paypal":{"email":"buyer@example.test"}}}`, &captured)
	method, err = paypal.GetPaymentMethod(context.Background(), "production", "ctm_1", "paymtd_2")
	if err != nil {
		t.Fatalf("GetPaymentMethod paypal: %v", err)
	}
	if method.PaypalEmail != "buyer@example.test" || method.Type != "paypal" {
		t.Fatalf("method = %+v, want paypal buyer", method)
	}

	failing := newTestClient(t, http.StatusBadRequest, `{"error":{"code":"bad_request"}}`, &captured)
	if _, err := failing.GetPaymentMethod(context.Background(), "production", "ctm_1", "paymtd_1"); !errors.Is(err, models.ErrInvalidArgument) {
		t.Fatalf("GetPaymentMethod 400 error = %v, want ErrInvalidArgument", err)
	}
}

func TestDecodeErrorAndUnexpectedStatus(t *testing.T) {
	var captured capturedRequest
	broken := newTestClient(t, 0, `not json`, &captured)
	if _, err := broken.GetInvoiceURL(context.Background(), "production", "txn_1"); err == nil {
		t.Fatal("GetInvoiceURL with malformed body succeeded, want decode error")
	}

	unexpected := newTestClient(t, http.StatusPaymentRequired, `{"error":{"code":"payment_required"}}`, &captured)
	if _, err := unexpected.GetInvoiceURL(context.Background(), "production", "txn_1"); err == nil {
		t.Fatal("GetInvoiceURL with 402 succeeded, want error")
	}

	codeless := newTestClient(t, http.StatusBadRequest, `oops`, &captured)
	if _, err := codeless.GetInvoiceURL(context.Background(), "production", "txn_1"); !errors.Is(err, models.ErrInvalidArgument) {
		t.Fatalf("GetInvoiceURL 400 codeless error = %v, want ErrInvalidArgument", err)
	}
}

func TestMissingTransactionIDInvalidTimestampAndBadBaseURL(t *testing.T) {
	var captured capturedRequest
	missing := newTestClient(t, 0, `{"data":{}}`, &captured)
	if _, err := missing.GetUpdatePaymentMethodTransaction(context.Background(), "production", "sub_1"); err == nil {
		t.Fatal("GetUpdatePaymentMethodTransaction with empty id succeeded, want error")
	}

	badTime := newTestClient(t, 0, `{"data":{"id":"add_1","customer_id":"ctm_1","country_code":"DE","status":"active","updated_at":"not-a-time"}}`, &captured)
	address, err := badTime.UpdateAddress(context.Background(), "production", "ctm_1", "add_1", paddle.AddressUpdate{CountryCode: "DE"})
	if err != nil {
		t.Fatalf("UpdateAddress: %v", err)
	}
	if !address.UpdatedAt.IsZero() {
		t.Fatalf("updated_at = %v, want zero for unparseable timestamp", address.UpdatedAt)
	}

	badBase, err := paddle.NewWithBaseURL("test-key", time.Second, observability.NullTelemetry{}, "://bad")
	if err != nil {
		t.Fatalf("NewWithBaseURL: %v", err)
	}
	if _, err := badBase.GetInvoiceURL(context.Background(), "production", "txn_1"); err == nil {
		t.Fatal("GetInvoiceURL with malformed base URL succeeded, want error")
	}
}

func TestDownstreamErrorReturns(t *testing.T) {
	var captured capturedRequest

	txnDown := newTestClient(t, http.StatusInternalServerError, `{"error":{"code":"server_error"}}`, &captured)
	if _, err := txnDown.GetUpdatePaymentMethodTransaction(context.Background(), "production", "sub_1"); !errors.Is(err, models.ErrUnavailable) {
		t.Fatalf("GetUpdatePaymentMethodTransaction 500 error = %v, want ErrUnavailable", err)
	}

	addrDown := newTestClient(t, http.StatusNotFound, `{"error":{"code":"not_found"}}`, &captured)
	if _, err := addrDown.UpdateAddress(context.Background(), "production", "ctm_1", "add_1", paddle.AddressUpdate{CountryCode: "DE"}); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("UpdateAddress 404 error = %v, want ErrNotFound", err)
	}
}

func TestTransportFailures(t *testing.T) {
	closed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	closedURL := closed.URL
	closed.Close()
	client, err := paddle.NewWithBaseURL("test-key", time.Second, observability.NullTelemetry{}, closedURL)
	if err != nil {
		t.Fatalf("NewWithBaseURL: %v", err)
	}
	if _, err := client.GetInvoiceURL(context.Background(), "production", "txn_1"); !errors.Is(err, models.ErrUnavailable) {
		t.Fatalf("closed-server error = %v, want ErrUnavailable", err)
	}

	truncated := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			return
		}
		conn, bufrw, err := hijacker.Hijack()
		if err != nil {
			return
		}
		_, _ = bufrw.WriteString("HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: 100\r\n\r\nshort")
		_ = bufrw.Flush()
		_ = conn.Close()
	}))
	t.Cleanup(truncated.Close)
	client, err = paddle.NewWithBaseURL("test-key", time.Second, observability.NullTelemetry{}, truncated.URL)
	if err != nil {
		t.Fatalf("NewWithBaseURL: %v", err)
	}
	if _, err := client.GetInvoiceURL(context.Background(), "production", "txn_1"); !errors.Is(err, models.ErrUnavailable) {
		t.Fatalf("truncated-body error = %v, want ErrUnavailable", err)
	}
}
