package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

type Client struct {
	name      string
	baseURL   string
	apiKey    string
	http      *http.Client
	telemetry observability.Telemetry
}

func New(name string, deps Dependencies) *Client {
	httpClient := deps.HTTP
	if httpClient == nil {
		httpClient = newHTTPClient()
	}
	return &Client{
		name:      name,
		baseURL:   strings.TrimSuffix(deps.BaseURL, "/"),
		apiKey:    deps.APIKey,
		http:      httpClient,
		telemetry: deps.Telemetry,
	}
}

func newHTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = maxIdleConns
	return &http.Client{Transport: transport}
}

func (c *Client) Do(ctx context.Context, req Request) ([]byte, error) {
	started := time.Now()
	code := observability.DownstreamOK
	defer func() {
		if c.telemetry != nil {
			c.telemetry.RecordDownstream(req.Procedure, code, time.Since(started))
		}
	}()

	var payload []byte
	if req.Body != nil {
		encoded, err := json.Marshal(req.Body)
		if err != nil {
			code = observability.DownstreamInternal
			return nil, fmt.Errorf("%s: encode %s request: %w", c.name, req.Path, err)
		}
		payload = encoded
	}
	httpReq, err := http.NewRequestWithContext(ctx, req.Method, c.baseURL+req.Path, bytes.NewReader(payload))
	if err != nil {
		code = observability.DownstreamInternal
		return nil, fmt.Errorf("%s: build %s request: %w", c.name, req.Path, err)
	}
	if req.Body != nil {
		httpReq.Header.Set("Content-Type", contentTypeJSON)
	}
	httpReq.Header.Set(apiKeyHeader, c.apiKey)
	for key, value := range req.Headers {
		httpReq.Header.Set(key, value)
	}

	response, err := c.http.Do(httpReq)
	if err != nil {
		code = observability.DownstreamUnavailable
		return nil, fmt.Errorf("%s: %s: %w", c.name, req.Path, err)
	}
	defer func() { _ = response.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		code = observability.DownstreamUnavailable
		return nil, fmt.Errorf("%s: read %s response: %w", c.name, req.Path, err)
	}
	if len(raw) > maxResponseBytes {
		code = observability.DownstreamInternal
		return nil, fmt.Errorf("%s: %s response exceeds %d bytes", c.name, req.Path, maxResponseBytes)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		code = errorCodeOf(raw)
		detail := raw
		if len(detail) > maxErrorBodyBytes {
			detail = detail[:maxErrorBodyBytes]
		}
		return nil, &Error{
			Service:    c.name,
			Procedure:  req.Procedure,
			Path:       req.Path,
			Status:     response.Status,
			StatusCode: response.StatusCode,
			Code:       code,
			Detail:     string(bytes.TrimSpace(detail)),
		}
	}
	return raw, nil
}

func errorCodeOf(raw []byte) observability.DownstreamCode {
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(raw, &payload); err == nil && payload.Code != "" {
		return observability.DownstreamCode(payload.Code)
	}
	return observability.DownstreamError
}
