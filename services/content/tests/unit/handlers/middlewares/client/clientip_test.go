package client_test

import (
	"net/http"
	"testing"

	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/client"
)

func TestIPFromPrefersClientIPHeader(t *testing.T) {
	header := http.Header{}
	header.Set("X-Client-IP", " 203.0.113.9 ")
	if got := client.IPFrom(header, "192.0.2.1:1234"); got != "203.0.113.9" {
		t.Errorf("IPFrom = %q, want the trimmed X-Client-IP value", got)
	}
}

func TestIPFromSkipsBlankClientIPHeader(t *testing.T) {
	header := http.Header{}
	header.Set("X-Client-IP", "   ")
	header.Set("X-Forwarded-For", "203.0.113.7, 10.0.0.1")
	if got := client.IPFrom(header, "192.0.2.1:1234"); got != "203.0.113.7" {
		t.Errorf("IPFrom = %q, want the first forwarded address", got)
	}
}

func TestIPFromFallsBackToRealIPHeader(t *testing.T) {
	header := http.Header{}
	header.Set("X-Real-IP", " 198.51.100.4 ")
	if got := client.IPFrom(header, "192.0.2.1:1234"); got != "198.51.100.4" {
		t.Errorf("IPFrom = %q, want the trimmed X-Real-IP value", got)
	}
}

func TestIPFromUsesPeerHostAndPort(t *testing.T) {
	if got := client.IPFrom(http.Header{}, "192.0.2.1:1234"); got != "192.0.2.1" {
		t.Errorf("IPFrom = %q, want the peer host", got)
	}
	if got := client.IPFrom(nil, "192.0.2.1"); got != "192.0.2.1" {
		t.Errorf("IPFrom(nil, portless peer) = %q, want the peer value unchanged", got)
	}
}
