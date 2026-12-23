package auth_test

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

var testUserID = uuid.MustParse("11111111-1111-1111-1111-111111111111")

type modeSessions struct {
	mode string
}

func (m modeSessions) GetSessionByID(_ context.Context, id uuid.UUID) (sessionsmodels.SessionLookup, error) {
	session := sessionsmodels.Session{
		ID: id, UserID: testUserID, ExpiresAt: time.Now().Add(time.Hour),
	}
	switch m.mode {
	case "revoked":
		session.RevokedAt = sql.NullTime{Time: time.Now(), Valid: true}
	case "expired":
		session.ExpiresAt = time.Now().Add(-time.Hour)
	case "internal":
		return sessionsmodels.SessionLookup{}, errors.New("db down")
	case "notfound":
		return sessionsmodels.SessionLookup{}, models.ErrNotFound
	}
	return sessionsmodels.SessionLookup{Session: session}, nil
}

type recordingTelemetry struct {
	observability.NullTelemetry
	authRefusals []string
}

func (r *recordingTelemetry) RecordAuthRefusal(reason string) {
	r.authRefusals = append(r.authRefusals, reason)
}

func sessionHeader(id string) http.Header {
	header := http.Header{}
	if id != "" {
		header.Set("X-Session-Id", id)
	}
	return header
}

func TestAuthenticateModes(t *testing.T) {
	cases := []struct {
		name        string
		mode        string
		headerID    string
		wantErr     error
		wantRefusal bool
	}{
		{"valid", "valid", uuid.NewString(), nil, false},
		{"revoked", "revoked", uuid.NewString(), apierrors.ErrUnauthenticated, true},
		{"expired", "expired", uuid.NewString(), apierrors.ErrUnauthenticated, true},
		{"notfound", "notfound", uuid.NewString(), apierrors.ErrUnauthenticated, true},
		{"missing header", "valid", "", apierrors.ErrUnauthenticated, true},
		{"malformed header", "valid", "not-a-uuid", apierrors.ErrUnauthenticated, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := &recordingTelemetry{}
			ctx, err := auth.Authenticate(context.Background(), sessionHeader(tc.headerID), modeSessions{mode: tc.mode}, recorder)
			if tc.wantErr == nil {
				if err != nil {
					t.Fatalf("Authenticate: %v", err)
				}
				if userID, ok := auth.UserIDFrom(ctx); !ok || userID != testUserID {
					t.Fatalf("UserIDFrom = (%v, %v), want %v", userID, ok, testUserID)
				}
				if _, ok := auth.SessionIDFrom(ctx); !ok {
					t.Fatal("SessionIDFrom missing on authenticated context")
				}
			} else if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Authenticate error = %v, want %v", err, tc.wantErr)
			}
			wantRefusals := 0
			if tc.wantRefusal {
				wantRefusals = 1
			}
			if len(recorder.authRefusals) != wantRefusals {
				t.Fatalf("auth refusals = %v, want %d session refusals", recorder.authRefusals, wantRefusals)
			}
		})
	}

	t.Run("internal lookup error propagates", func(t *testing.T) {
		_, err := auth.Authenticate(context.Background(), sessionHeader(uuid.NewString()), modeSessions{mode: "internal"}, observability.NullTelemetry{})
		if err == nil || errors.Is(err, apierrors.ErrUnauthenticated) {
			t.Fatalf("Authenticate internal error = %v, want the lookup error", err)
		}
	})

	t.Run("nil lookup is unauthenticated", func(t *testing.T) {
		_, err := auth.Authenticate(context.Background(), sessionHeader(uuid.NewString()), nil, observability.NullTelemetry{})
		if !errors.Is(err, apierrors.ErrUnauthenticated) {
			t.Fatalf("Authenticate nil lookup error = %v, want unauthenticated", err)
		}
	})
}

func TestAPIKeyMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := &recordingTelemetry{}
	engine := gin.New()
	engine.Use(auth.NewAPIKeyMiddleware("test-api-key-0123456789", recorder))
	engine.GET("/thing", func(c *gin.Context) { c.Status(http.StatusOK) })

	cases := []struct {
		name   string
		key    string
		status int
	}{
		{"valid", "test-api-key-0123456789", http.StatusOK},
		{"wrong", "nope-nope-nope-nope", http.StatusUnauthorized},
		{"missing", "", http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/thing", nil)
			if tc.key != "" {
				req.Header.Set("x-api-key", tc.key)
			}
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
		})
	}
	if len(recorder.authRefusals) != 2 {
		t.Fatalf("api key refusals = %v, want 2", recorder.authRefusals)
	}
}

func TestSessionMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(auth.SessionMiddleware(modeSessions{mode: "valid"}, observability.NullTelemetry{}))
	engine.GET("/thing", func(c *gin.Context) {
		userID, ok := auth.UserIDFrom(c.Request.Context())
		if !ok || userID != testUserID {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/thing", nil)
	req.Header.Set("X-Session-Id", uuid.NewString())
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid session status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/thing", nil)
	rec = httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing session status = %d, want 401", rec.Code)
	}
}
