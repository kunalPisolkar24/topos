package client_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/client"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
)

func headerWith(pairs ...string) http.Header {
	header := http.Header{}
	for i := 0; i+1 < len(pairs); i += 2 {
		header.Set(pairs[i], pairs[i+1])
	}
	return header
}

func TestIPFromBranches(t *testing.T) {
	cases := []struct {
		name   string
		header http.Header
		peer   string
		want   string
	}{
		{"custom header wins", headerWith("X-Client-IP", "9.9.9.9", "X-Forwarded-For", "1.1.1.1"), "10.0.0.1:1234", "9.9.9.9"},
		{"forwarded first hop", headerWith("X-Forwarded-For", "1.1.1.1, 2.2.2.2"), "10.0.0.1:1234", "1.1.1.1"},
		{"real ip", headerWith("X-Real-IP", "3.3.3.3"), "10.0.0.1:1234", "3.3.3.3"},
		{"peer host port", http.Header{}, "5.5.5.5:9999", "5.5.5.5"},
		{"peer bare", http.Header{}, "5.5.5.5", "5.5.5.5"},
		{"empty", http.Header{}, "", ""},
		{"nil header", nil, "5.5.5.5:9999", "5.5.5.5"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := client.IPFrom(tc.header, tc.peer); got != tc.want {
				t.Fatalf("IPFrom = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestClientInfoFromEmptyContext(t *testing.T) {
	if got := client.ClientInfoFrom(context.Background()); got != (sessionsmodels.ClientInfo{}) {
		t.Fatalf("ClientInfoFrom(empty) = %+v, want zero", got)
	}
}

func TestMiddlewareCapturesClientInfo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var captured sessionsmodels.ClientInfo
	engine := gin.New()
	engine.Use(client.Middleware())
	engine.GET("/thing", func(c *gin.Context) {
		captured = client.ClientInfoFrom(c.Request.Context())
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/thing", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/126.0.0.0 Safari/537.36")
	req.Header.Set("X-Client-IP", "8.8.8.8")
	req.RemoteAddr = "10.0.0.1:443"
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if captured.IPAddress.String() != "8.8.8.8" {
		t.Fatalf("client IP = %v, want 8.8.8.8", captured.IPAddress)
	}
	if captured.UserAgent == "" {
		t.Fatal("user agent was not captured")
	}
}
