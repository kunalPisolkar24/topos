package ratelimit_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	authmw "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/ratelimit"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/limiter"
)

type stubLimiter struct {
	decision limiter.Decision
	err      error
}

func (s stubLimiter) Consume(context.Context, string, string, int) (limiter.Decision, error) {
	return s.decision, s.err
}

func TestRefusalErrorAndUnwrap(t *testing.T) {
	refusal := &ratelimit.Refusal{Scope: ratelimit.ScopeWrite}
	if got := refusal.Error(); got != "rate limit exceeded" {
		t.Fatalf("Error() = %q, want %q", got, "rate limit exceeded")
	}
	if refusal.Unwrap() == nil || !errors.Is(refusal, refusal.Unwrap()) {
		t.Fatalf("Unwrap() = %v, want the sentinel Error() reports", refusal.Unwrap())
	}
}

func TestWriteRefusal(t *testing.T) {
	recorder := httptest.NewRecorder()
	err := &ratelimit.Refusal{
		Scope: ratelimit.ScopeWrite,
		Decision: limiter.Decision{
			Allowed: false, Limit: 20, Remaining: 0,
			RetryAfter: 1500 * time.Millisecond, ResetAfter: time.Minute,
		},
	}
	ratelimit.WriteRefusal(recorder, err)

	if recorder.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusTooManyRequests)
	}
	if got := recorder.Header().Get("Retry-After"); got != "1" {
		t.Fatalf("Retry-After = %q, want 1", got)
	}
	if got := recorder.Header().Get("X-RateLimit-Limit"); got != "20" {
		t.Fatalf("X-RateLimit-Limit = %q, want 20", got)
	}
	if got := recorder.Header().Get("X-RateLimit-Remaining"); got != "0" {
		t.Fatalf("X-RateLimit-Remaining = %q, want 0", got)
	}
	var body struct {
		Code         string `json:"code"`
		RetryAfterMs int64  `json:"retryAfterMs"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != "RATE_LIMITED" || body.RetryAfterMs != 1500 {
		t.Fatalf("body = %+v, want RATE_LIMITED/1500", body)
	}
}

func TestWriteRefusalNonRefusal(t *testing.T) {
	recorder := httptest.NewRecorder()
	ratelimit.WriteRefusal(recorder, errors.New("boom"))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestIdentityIPFallback(t *testing.T) {
	header := http.Header{"X-Forwarded-For": {"203.0.113.7, 10.0.0.1"}}
	got := ratelimit.Identity(context.Background(), header, "")
	digest := sha256.Sum256([]byte("203.0.113.7"))
	want := "ip:" + hex.EncodeToString(digest[:16])
	if got != want {
		t.Fatalf("Identity = %q, want %q", got, want)
	}
}

type stubSessions struct {
	lookup sessionsmodels.SessionLookup
}

func (s stubSessions) GetSessionByID(context.Context, uuid.UUID) (sessionsmodels.SessionLookup, error) {
	return s.lookup, nil
}

func TestIdentityUser(t *testing.T) {
	userID := uuid.New()
	sessionID := uuid.New()
	sessions := stubSessions{lookup: sessionsmodels.SessionLookup{Session: sessionsmodels.Session{
		ID: sessionID, UserID: userID, ExpiresAt: time.Now().Add(time.Hour),
	}}}
	header := http.Header{"X-Session-Id": {sessionID.String()}}
	ctx, err := authmw.Authenticate(context.Background(), header, sessions, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := ratelimit.Identity(ctx, header, "")
	digest := sha256.Sum256([]byte(userID.String()))
	want := "u:" + hex.EncodeToString(digest[:16])
	if got != want {
		t.Fatalf("Identity = %q, want %q", got, want)
	}
}

func TestCheckRefusalLogGateSuppressesDuplicates(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	limiterStub := stubLimiter{decision: limiter.Decision{
		Allowed: false, Limit: 5, Remaining: 0, ResetAfter: time.Hour,
	}}
	limiter := ratelimit.NewRateLimiter(limiterStub, ratelimit.Limits{Read: 5, Write: 5}, zap.New(core), nil)
	ctx := context.Background()

	for range 2 {
		if err := limiter.Check(ctx, ratelimit.ScopeRead, "ip:1"); err == nil {
			t.Fatal("Check = nil error, want refusal")
		}
	}
	if err := limiter.Check(ctx, ratelimit.ScopeRead, "ip:2"); err == nil {
		t.Fatal("Check = nil error, want refusal")
	}

	refusals := 0
	for _, entry := range logs.All() {
		if strings.Contains(entry.Message, "rate limit refused") {
			refusals++
		}
	}
	if refusals != 2 {
		t.Fatalf("refusal log lines = %d, want 2 (duplicate suppressed)", refusals)
	}
}

func TestCheckFailsOpenOnLimiterError(t *testing.T) {
	limiterStub := stubLimiter{err: errors.New("redis down")}
	limiter := ratelimit.NewRateLimiter(limiterStub, ratelimit.Limits{Read: 5, Write: 5}, zap.NewNop(), nil)
	if err := limiter.Check(context.Background(), ratelimit.ScopeRead, "ip:1"); err != nil {
		t.Fatalf("Check = %v, want nil (fail open)", err)
	}
}
