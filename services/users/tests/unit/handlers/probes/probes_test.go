package probes_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/probes"
)

type fakeDatabase struct {
	pingErr error
}

func (f fakeDatabase) Ping(context.Context) error       { return f.pingErr }
func (f fakeDatabase) Disconnect(context.Context) error { return nil }

func newServer(t *testing.T, database fakeDatabase) *httptest.Server {
	t.Helper()
	r := gin.New()
	r.GET("/health", probes.Health)
	r.GET("/ready", probes.Ready(database))
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

func TestProbesServe(t *testing.T) {
	srv := newServer(t, fakeDatabase{})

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
	srv := newServer(t, fakeDatabase{pingErr: errors.New("down")})

	resp, err := srv.Client().Get(srv.URL + "/ready")
	if err != nil {
		t.Fatalf("GET ready: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("GET ready status = %d, want 503", resp.StatusCode)
	}
}
