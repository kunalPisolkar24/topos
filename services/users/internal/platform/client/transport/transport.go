// Package transport builds the HTTP client for downstream services:
// HTTP/2 over TLS for https URLs, prior-knowledge cleartext HTTP/2 for http.
package transport

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/net/http2"
)

// NewClient returns an HTTP client speaking HTTP/2 for the URL's scheme.
func NewClient(rawURL string) (*http.Client, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("transport: parse url: %w", err)
	}
	switch u.Scheme {
	case "https":
		return &http.Client{}, nil
	case "http":
		return &http.Client{Transport: &http2.Transport{
			AllowHTTP: true,
			DialTLSContext: func(ctx context.Context, network, addr string, _ *tls.Config) (net.Conn, error) {
				dialer := net.Dialer{Timeout: 10 * time.Second}
				return dialer.DialContext(ctx, network, addr)
			},
		}}, nil
	default:
		return nil, fmt.Errorf("transport: unsupported scheme %q in %q", u.Scheme, rawURL)
	}
}

// CloseIdleConnections releases idle connections held by the client transport.
func CloseIdleConnections(client *http.Client) {
	if client == nil {
		return
	}
	if closer, ok := client.Transport.(interface{ CloseIdleConnections() }); ok {
		closer.CloseIdleConnections()
	}
}
