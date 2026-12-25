// Package usersclient posts Connect JSON requests to the users service.
package usersclient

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

// Client is the single outbound seam; it carries the shared credential and
// reuses connections across invocations.
type Client struct {
	baseURL   string
	apiKey    string
	http      *http.Client
	telemetry observability.Telemetry
}

func New(deps Dependencies) *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = maxIdleConnsPerHost
	return &Client{
		baseURL:   deps.BaseURL,
		apiKey:    deps.APIKey,
		http:      &http.Client{Transport: transport},
		telemetry: deps.Telemetry,
	}
}

func procedureOf(path string) string {
	if index := strings.LastIndex(path, "/"); index >= 0 {
		return path[index+1:]
	}
	return path
}

// IngestEvent stores one payment event in users; inserted is false for a duplicate.
func (c *Client) IngestEvent(ctx context.Context, request IngestRequest) (bool, error) {
	raw, err := c.Post(ctx, ingestEventPath, request)
	if err != nil {
		return false, err
	}
	var response ingestResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		return false, fmt.Errorf("users: decode %s response: %w", ingestEventPath, err)
	}
	return response.Inserted, nil
}

// Post sends one Connect-protocol JSON request and returns the response body.
func (c *Client) Post(ctx context.Context, path string, body any) ([]byte, error) {
	started := time.Now()
	code := observability.DownstreamOK
	defer func() {
		if c.telemetry != nil {
			c.telemetry.RecordDownstream(procedureOf(path), code, time.Since(started))
		}
	}()

	payload, err := json.Marshal(body)
	if err != nil {
		code = observability.DownstreamInternal
		return nil, fmt.Errorf("users: encode %s request: %w", path, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(payload))
	if err != nil {
		code = observability.DownstreamInternal
		return nil, fmt.Errorf("users: build %s request: %w", path, err)
	}
	req.Header.Set("Content-Type", contentTypeJSON)
	req.Header.Set(protocolHeader, protocolVersion)
	req.Header.Set(apiKeyHeader, c.apiKey)

	response, err := c.http.Do(req)
	if err != nil {
		code = observability.DownstreamUnavailable
		return nil, fmt.Errorf("users: %s: %w", path, err)
	}
	defer response.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		code = observability.DownstreamUnavailable
		return nil, fmt.Errorf("users: read %s response: %w", path, err)
	}
	if len(raw) > maxResponseBytes {
		code = observability.DownstreamInternal
		return nil, fmt.Errorf("users: %s response exceeds %d bytes", path, maxResponseBytes)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		code = errorCodeOf(raw)
		detail := raw
		if len(detail) > maxErrorBodyBytes {
			detail = detail[:maxErrorBodyBytes]
		}
		return nil, &Error{
			Path:       path,
			Status:     response.Status,
			StatusCode: response.StatusCode,
			Code:       code,
			Detail:     string(bytes.TrimSpace(detail)),
		}
	}
	return raw, nil
}
