package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/clients/utils"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

type Client struct {
	name      string
	baseURL   string
	apiKey    string
	http      *http.Client
	telemetry observability.Telemetry
}

func New(name string, deps Dependencies) *Client {
	return &Client{
		name:      name,
		baseURL:   deps.BaseURL,
		apiKey:    deps.APIKey,
		http:      utils.NewHTTPClient(),
		telemetry: deps.Telemetry,
	}
}

func (c *Client) Post(ctx context.Context, path string, body any) ([]byte, error) {
	started := time.Now()
	code := observability.DownstreamOK
	defer func() {
		if c.telemetry != nil {
			c.telemetry.RecordDownstream(utils.ProcedureOf(path), code, time.Since(started))
		}
	}()

	payload, err := json.Marshal(body)
	if err != nil {
		code = observability.DownstreamInternal
		return nil, fmt.Errorf("%s: encode %s request: %w", c.name, path, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(payload))
	if err != nil {
		code = observability.DownstreamInternal
		return nil, fmt.Errorf("%s: build %s request: %w", c.name, path, err)
	}
	req.Header.Set("Content-Type", contentTypeJSON)
	req.Header.Set(apiKeyHeader, c.apiKey)

	response, err := c.http.Do(req)
	if err != nil {
		code = observability.DownstreamUnavailable
		return nil, fmt.Errorf("%s: %s: %w", c.name, path, err)
	}
	defer func() { _ = response.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		code = observability.DownstreamUnavailable
		return nil, fmt.Errorf("%s: read %s response: %w", c.name, path, err)
	}
	if len(raw) > maxResponseBytes {
		code = observability.DownstreamInternal
		return nil, fmt.Errorf("%s: %s response exceeds %d bytes", c.name, path, maxResponseBytes)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		code = utils.ErrorCodeOf(raw)
		detail := raw
		if len(detail) > maxErrorBodyBytes {
			detail = detail[:maxErrorBodyBytes]
		}
		return nil, &Error{
			Service:    c.name,
			Path:       path,
			Status:     response.Status,
			StatusCode: response.StatusCode,
			Code:       code,
			Detail:     string(bytes.TrimSpace(detail)),
		}
	}
	return raw, nil
}
