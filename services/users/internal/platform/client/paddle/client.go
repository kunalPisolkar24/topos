package paddle

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

const maxResponseBytes = 1 << 20

type client struct {
	apiKey    string
	timeout   time.Duration
	http      *http.Client
	telemetry observability.Telemetry
	// baseURLOverride replaces the per-environment base URL when set (tests).
	baseURLOverride string
}

func New(apiKey string, timeout time.Duration, telemetry observability.Telemetry) (Client, error) {
	return newClient(apiKey, timeout, telemetry, "")
}

func NewWithBaseURL(apiKey string, timeout time.Duration, telemetry observability.Telemetry, baseURL string) (Client, error) {
	return newClient(apiKey, timeout, telemetry, baseURL)
}

func newClient(apiKey string, timeout time.Duration, telemetry observability.Telemetry, baseURLOverride string) (Client, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = 4
	return &client{
		apiKey:          apiKey,
		timeout:         timeout,
		http:            &http.Client{Transport: transport},
		telemetry:       telemetry,
		baseURLOverride: baseURLOverride,
	}, nil
}

func (c *client) resolveBaseURL(environment string) (string, error) {
	if c.baseURLOverride != "" {
		return c.baseURLOverride, nil
	}
	return baseURL(environment)
}

func baseURL(environment string) (string, error) {
	switch environment {
	case "production":
		return "https://api.paddle.com", nil
	case "sandbox":
		return "https://sandbox-api.paddle.com", nil
	default:
		return "", fmt.Errorf("paddle: unknown environment %q", environment)
	}
}

func (c *client) GetInvoiceURL(ctx context.Context, environment, transactionID string) (InvoiceURL, error) {
	path := "/transactions/" + url.PathEscape(transactionID) + "/invoice?disposition=attachment"
	var out invoiceURLResponse
	header, err := c.do(ctx, "get_invoice_url", environment, http.MethodGet, path, nil, 0, &out)
	if err != nil {
		return InvoiceURL{}, err
	}
	if out.Data.URL == "" {
		return InvoiceURL{}, fmt.Errorf("paddle: invoice response missing url")
	}
	expiresAt := time.Now().UTC().Add(time.Hour)
	if raw := header.Get("Expires"); raw != "" {
		if parsed, err := http.ParseTime(raw); err == nil {
			expiresAt = parsed
		}
	}
	return InvoiceURL{URL: out.Data.URL, ExpiresAt: expiresAt}, nil
}

func (c *client) GetPaymentMethod(ctx context.Context, environment, customerID, paymentMethodID string) (*PaymentMethod, error) {
	path := "/customers/" + url.PathEscape(customerID) + "/payment-methods/" + url.PathEscape(paymentMethodID)
	var out paymentMethodResponse
	if _, err := c.do(ctx, "get_payment_method", environment, http.MethodGet, path, nil, 0, &out); err != nil {
		return nil, err
	}
	method := &PaymentMethod{
		ID:         out.Data.ID,
		CustomerID: out.Data.CustomerID,
		AddressID:  out.Data.AddressID,
		Type:       out.Data.Type,
	}
	if out.Data.Card != nil {
		method.Brand = out.Data.Card.Type
		method.Last4 = out.Data.Card.Last4
		method.ExpiryMonth = out.Data.Card.ExpiryMonth
		method.ExpiryYear = out.Data.Card.ExpiryYear
	}
	if out.Data.Paypal != nil {
		method.PaypalEmail = out.Data.Paypal.Email
	}
	return method, nil
}

func (c *client) GetUpdatePaymentMethodTransaction(ctx context.Context, environment, subscriptionID string) (string, error) {
	path := "/subscriptions/" + url.PathEscape(subscriptionID) + "/update-payment-method-transaction"
	var out transactionResponse
	if _, err := c.do(ctx, "get_update_payment_method_transaction", environment, http.MethodGet, path, nil, 0, &out); err != nil {
		return "", err
	}
	if out.Data.ID == "" {
		return "", fmt.Errorf("paddle: update payment method transaction response missing id")
	}
	return out.Data.ID, nil
}

func (c *client) UpdateAddress(ctx context.Context, environment, customerID, addressID string, update AddressUpdate) (Address, error) {
	path := "/customers/" + url.PathEscape(customerID) + "/addresses/" + url.PathEscape(addressID)
	body := map[string]any{
		"first_line":   nullableStringField(update.FirstLine),
		"second_line":  nullableStringField(update.SecondLine),
		"city":         nullableStringField(update.City),
		"postal_code":  nullableStringField(update.PostalCode),
		"region":       nullableStringField(update.Region),
		"country_code": update.CountryCode,
	}
	var out addressResponse
	if _, err := c.do(ctx, "update_address", environment, http.MethodPatch, path, body, 0, &out); err != nil {
		return Address{}, err
	}
	return Address{
		ID:          out.Data.ID,
		CustomerID:  out.Data.CustomerID,
		Description: out.Data.Description,
		FirstLine:   out.Data.FirstLine,
		SecondLine:  out.Data.SecondLine,
		City:        out.Data.City,
		PostalCode:  out.Data.PostalCode,
		Region:      out.Data.Region,
		CountryCode: out.Data.CountryCode,
		Status:      out.Data.Status,
		UpdatedAt:   parsePaddleTime(out.Data.UpdatedAt),
	}, nil
}

func nullableStringField(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func (c *client) CancelSubscription(ctx context.Context, environment, subscriptionID, effectiveFrom string) (Subscription, error) {
	path := "/subscriptions/" + url.PathEscape(subscriptionID) + "/cancel"
	body := map[string]any{"effective_from": effectiveFrom}
	return c.subscriptionCall(ctx, "cancel_subscription", environment, http.MethodPost, path, body, 0)
}

func (c *client) PauseSubscription(ctx context.Context, environment, subscriptionID, effectiveFrom string, resumeAt time.Time, onResume string) (Subscription, error) {
	path := "/subscriptions/" + url.PathEscape(subscriptionID) + "/pause"
	body := map[string]any{"effective_from": effectiveFrom}
	if !resumeAt.IsZero() {
		body["resume_at"] = resumeAt.UTC().Format(time.RFC3339)
	}
	if onResume != "" && !resumeAt.IsZero() {
		body["on_resume"] = onResume
	}
	return c.subscriptionCall(ctx, "pause_subscription", environment, http.MethodPost, path, body, 0)
}

func (c *client) ResumeSubscription(ctx context.Context, environment, subscriptionID, effectiveFrom, onResume string) (Subscription, error) {
	path := "/subscriptions/" + url.PathEscape(subscriptionID) + "/resume"
	body := map[string]any{"effective_from": effectiveFrom}
	if onResume != "" {
		body["on_resume"] = onResume
	}
	// Resuming immediately can charge synchronously, so allow longer than the default timeout.
	timeout := c.timeout
	if timeout < 30*time.Second {
		timeout = 30 * time.Second
	}
	return c.subscriptionCall(ctx, "resume_subscription", environment, http.MethodPost, path, body, timeout)
}

func (c *client) RemoveScheduledChange(ctx context.Context, environment, subscriptionID string) (Subscription, error) {
	path := "/subscriptions/" + url.PathEscape(subscriptionID)
	body := map[string]any{"scheduled_change": nil}
	return c.subscriptionCall(ctx, "remove_scheduled_change", environment, http.MethodPatch, path, body, 0)
}

func (c *client) subscriptionCall(ctx context.Context, procedure, environment, method, path string, body any, timeout time.Duration) (Subscription, error) {
	var out subscriptionResponse
	if _, err := c.do(ctx, procedure, environment, method, path, body, timeout, &out); err != nil {
		return Subscription{}, err
	}
	subscription := Subscription{
		ID:                 out.Data.ID,
		Status:             out.Data.Status,
		CurrentPeriodStart: parsePaddleTime(out.Data.CurrentBillingPeriod.StartsAt),
		CurrentPeriodEnd:   parsePaddleTime(out.Data.CurrentBillingPeriod.EndsAt),
		NextBilledAt:       parsePaddleTime(out.Data.NextBilledAt),
		CanceledAt:         parsePaddleTime(out.Data.CanceledAt),
		PausedAt:           parsePaddleTime(out.Data.PausedAt),
	}
	if out.Data.ScheduledChange != nil {
		subscription.ScheduledChange = &ScheduledChange{
			Action:      out.Data.ScheduledChange.Action,
			EffectiveAt: parsePaddleTime(out.Data.ScheduledChange.EffectiveAt),
			ResumeAt:    parsePaddleTime(out.Data.ScheduledChange.ResumeAt),
		}
	}
	return subscription, nil
}

func parsePaddleTime(raw string) time.Time {
	if raw == "" {
		return time.Time{}
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}
	}
	return parsed
}

func (c *client) do(ctx context.Context, procedure, environment, method, path string, body any, timeout time.Duration, out any) (http.Header, error) {
	start := time.Now()
	record := func(code string) {
		if c.telemetry != nil {
			c.telemetry.RecordDownstream(observability.DownstreamPaddle, procedure, code, time.Since(start))
		}
	}
	base, err := c.resolveBaseURL(environment)
	if err != nil {
		record("internal")
		return nil, err
	}
	if timeout <= 0 {
		timeout = c.timeout
	}
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	var requestBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			record("internal")
			return nil, fmt.Errorf("paddle: %s: encode body: %w", procedure, err)
		}
		requestBody = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, requestBody)
	if err != nil {
		record("internal")
		return nil, fmt.Errorf("paddle: %s: %w", procedure, err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		record("unavailable")
		return nil, fmt.Errorf("paddle: %s: %w: %w", procedure, models.ErrUnavailable, err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		record("unavailable")
		return nil, fmt.Errorf("paddle: %s: %w: %w", procedure, models.ErrUnavailable, err)
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		record("ok")
		if out != nil {
			if err := json.Unmarshal(responseBody, out); err != nil {
				return resp.Header, fmt.Errorf("paddle: %s: decode response: %w", procedure, err)
			}
		}
		return resp.Header, nil
	}

	code := paddleErrorCode(responseBody)
	switch {
	case resp.StatusCode == http.StatusBadRequest:
		record("invalid_argument")
		return resp.Header, fmt.Errorf("paddle: %s: %s: %w", procedure, code, models.ErrInvalidArgument)
	case resp.StatusCode == http.StatusNotFound:
		record("not_found")
		return resp.Header, fmt.Errorf("paddle: %s: %s: %w", procedure, code, models.ErrNotFound)
	case resp.StatusCode == http.StatusConflict:
		record("conflict")
		return resp.Header, fmt.Errorf("paddle: %s: %s: %w", procedure, code, models.ErrConflict)
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		record("unavailable")
		return resp.Header, fmt.Errorf("paddle: %s: %s: %w", procedure, code, models.ErrUnavailable)
	default:
		record("internal")
		return resp.Header, fmt.Errorf("paddle: %s: status %d: %s", procedure, resp.StatusCode, code)
	}
}

func paddleErrorCode(body []byte) string {
	var payload struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &payload); err == nil && payload.Error.Code != "" {
		return payload.Error.Code
	}
	return "unknown_error"
}
