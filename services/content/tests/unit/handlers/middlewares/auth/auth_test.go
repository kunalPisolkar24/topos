package auth_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/apierrors"
	auth "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/auth"
)

const testAPIKey = "key-0123456789abcdef79"

func TestAPIKeyMiddlewareRejectsMissingAndWrongKeysIdentically(t *testing.T) {
	gin.SetMode(gin.TestMode)
	bodies := map[string]string{}
	for name, key := range map[string]string{
		"a missing key": "",
		"a wrong key":   "wrong-key-0123456789abcd",
	} {
		t.Run(name, func(t *testing.T) {
			reached := false
			engine := gin.New()
			engine.Use(auth.NewAPIKeyMiddleware(testAPIKey, nil))
			engine.GET("/", func(c *gin.Context) { reached = true })

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if key != "" {
				req.Header.Set("x-api-key", key)
			}
			recorder := httptest.NewRecorder()
			engine.ServeHTTP(recorder, req)

			if reached {
				t.Fatal("the handler was reached without a valid key")
			}
			if recorder.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
			}
			var body struct {
				Code string `json:"code"`
			}
			if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.Code != "UNAUTHENTICATED" {
				t.Errorf("code = %q, want UNAUTHENTICATED", body.Code)
			}
			bodies[name] = recorder.Body.String()
		})
	}
	if bodies["a missing key"] != bodies["a wrong key"] {
		t.Errorf("bodies = %q / %q, want the same answer for a missing and a wrong key", bodies["a missing key"], bodies["a wrong key"])
	}
}

func TestAPIKeyMiddlewarePassesAValidKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	reached := false
	engine := gin.New()
	engine.Use(auth.NewAPIKeyMiddleware(testAPIKey, nil))
	engine.GET("/", func(c *gin.Context) { reached = true })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("x-api-key", testAPIKey)
	engine.ServeHTTP(httptest.NewRecorder(), req)
	if !reached {
		t.Fatal("the handler was not reached with a valid key")
	}
}

func TestAuthenticateResolvesAndTrimsTheOwnerHeader(t *testing.T) {
	header := http.Header{}
	header.Set("x-user-id", "  owner-1  ")
	ctx, err := auth.Authenticate(context.Background(), header)
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	ownerID, ok := auth.OwnerFrom(ctx)
	if !ok || ownerID != "owner-1" {
		t.Errorf("owner = %q/%v, want owner-1", ownerID, ok)
	}
}

func TestAuthenticateRejectsAMissingOwner(t *testing.T) {
	for name, value := range map[string]string{
		"absent": "",
		"blank":  "   ",
	} {
		t.Run(name, func(t *testing.T) {
			header := http.Header{}
			if value != "" {
				header.Set("x-user-id", value)
			}
			if _, err := auth.Authenticate(context.Background(), header); !errors.Is(err, apierrors.ErrUnauthenticated) {
				t.Fatalf("err = %v, want ErrUnauthenticated", err)
			}
			if _, ok := auth.OwnerFrom(context.Background()); ok {
				t.Error("OwnerFrom on a bare context answered an owner")
			}
		})
	}
}

func TestHeaderMiddlewareCarriesTheRequestIntoTheContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var gotOwner string
	engine := gin.New()
	engine.Use(auth.HeaderMiddleware())
	engine.GET("/", func(c *gin.Context) {
		ctx, err := auth.Authenticate(c.Request.Context(), auth.HeaderFrom(c.Request.Context()))
		if err != nil {
			t.Errorf("Authenticate: %v", err)
			return
		}
		gotOwner, _ = auth.OwnerFrom(ctx)
		if !strings.Contains(auth.RemoteAddrFrom(c.Request.Context()), "192.0.2.1") {
			t.Errorf("remote addr = %q, want the peer that sent the request", auth.RemoteAddrFrom(c.Request.Context()))
		}
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "192.0.2.1:1234"
	req.Header.Set("x-user-id", "owner-1")
	engine.ServeHTTP(httptest.NewRecorder(), req)
	if gotOwner != "owner-1" {
		t.Errorf("owner = %q, want owner-1", gotOwner)
	}
}
