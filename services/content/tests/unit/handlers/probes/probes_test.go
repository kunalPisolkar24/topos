package probes_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/probes"
	"github.com/kunalPisolkar24/topos/services/content/tests/support"
)

func newServer(t *testing.T, database testsupport.FakeDatabase) *httptest.Server {
	t.Helper()
	r := gin.New()
	r.GET("/health", probes.Health)
	r.GET("/ready", probes.Ready(database))
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

func TestProbesServe(t *testing.T) {
	srv := newServer(t, testsupport.FakeDatabase{})

	for _, path := range []string{"/health", "/ready"} {
		resp, err := srv.Client().Get(srv.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status = %d, want %d", path, resp.StatusCode, http.StatusOK)
		}
	}
}

func TestReadyReflectsDatabaseHealth(t *testing.T) {
	srv := newServer(t, testsupport.FakeDatabase{PingErr: errors.New("down")})

	resp, err := srv.Client().Get(srv.URL + "/ready")
	if err != nil {
		t.Fatalf("GET ready: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("GET ready status = %d, want 503", resp.StatusCode)
	}
}
