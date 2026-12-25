package ratelimit_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

	auth "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/auth"
	ratelimit "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/ratelimit"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
)

type fakeLimiter struct {
	decision limiter.Decision
	err      error
	calls    []fakeCall
}

type fakeCall struct {
	identity string
	scope    string
	limit    int
}

func (f *fakeLimiter) Consume(_ context.Context, identity, scope string, limit int) (limiter.Decision, error) {
	f.calls = append(f.calls, fakeCall{identity: identity, scope: scope, limit: limit})
	if f.err != nil {
		return limiter.Decision{}, f.err
	}
	return f.decision, nil
}

func TestCheckAppliesTheScopeLimitAndRefusesOverBudget(t *testing.T) {
	decision := limiter.Decision{Allowed: false, Limit: 10, Remaining: 0, RetryAfter: 42 * time.Second, ResetAfter: time.Minute}
	fake := &fakeLimiter{decision: decision}
	limited := ratelimit.NewRateLimiter(fake, ratelimit.Limits{Read: 600, Create: 10, Write: 60}, zap.NewNop(), observability.NullTelemetry{})

	err := limited.Check(context.Background(), ratelimit.ScopeCreate, "u:abc")
	var refusal *ratelimit.Refusal
	if !errors.As(err, &refusal) {
		t.Fatalf("err = %v, want a *Refusal", err)
	}
	if refusal.Scope != ratelimit.ScopeCreate || refusal.Decision.Limit != 10 {
		t.Errorf("refusal = %+v, want the create refusal carrying its decision", refusal)
	}
	if len(fake.calls) != 1 || fake.calls[0].scope != "create" || fake.calls[0].limit != 10 || fake.calls[0].identity != "u:abc" {
		t.Errorf("limiter calls = %+v, want one create call at limit 10", fake.calls)
	}
}

func TestCheckFailsOpenOnALimiterFault(t *testing.T) {
	fake := &fakeLimiter{err: errors.New("redis: connection refused")}
	limited := ratelimit.NewRateLimiter(fake, ratelimit.Limits{Read: 600, Create: 10, Write: 60}, zap.NewNop(), observability.NullTelemetry{})
	if err := limited.Check(context.Background(), ratelimit.ScopeRead, "u:abc"); err != nil {
		t.Fatalf("Check = %v, want the fail-open pass", err)
	}
}

func TestCheckOnANilLimiterPasses(t *testing.T) {
	var limited *ratelimit.RateLimiter
	if err := limited.Check(context.Background(), ratelimit.ScopeRead, "u:abc"); err != nil {
		t.Fatalf("Check = %v, want nil", err)
	}
}

func TestIdentityPrefersTheOwnerAndHashesIt(t *testing.T) {
	ctx := auth.WithOwner(context.Background(), "owner-1")
	identity := ratelimit.Identity(ctx, http.Header{}, "192.0.2.1:1234")
	if !strings.HasPrefix(identity, "u:") || strings.Contains(identity, "owner-1") {
		t.Errorf("identity = %q, want a hashed owner identity", identity)
	}
	if again := ratelimit.Identity(ctx, http.Header{}, "192.0.2.1:1234"); again != identity {
		t.Errorf("identity is not stable: %q vs %q", identity, again)
	}
}

func TestIdentityFallsBackToTheClientIP(t *testing.T) {
	header := http.Header{}
	header.Set("X-Forwarded-For", "203.0.113.7, 10.0.0.1")
	identity := ratelimit.Identity(context.Background(), header, "192.0.2.1:1234")
	if !strings.HasPrefix(identity, "ip:") || strings.Contains(identity, "203.0.113.7") {
		t.Errorf("identity = %q, want a hashed ip identity", identity)
	}
	other := ratelimit.Identity(context.Background(), http.Header{}, "192.0.2.1:1234")
	if identity == other {
		t.Errorf("forwarded and peer identities collided: %q", identity)
	}
}

func TestRefusalErrorAndUnwrap(t *testing.T) {
	refusal := &ratelimit.Refusal{Scope: ratelimit.ScopeCreate}
	if refusal.Error() != "rate limit exceeded" {
		t.Errorf("Error() = %q, want the rate limit message", refusal.Error())
	}
	if refusal.Unwrap() == nil || refusal.Unwrap().Error() != refusal.Error() {
		t.Errorf("Unwrap() = %v, want the refusal's own message", refusal.Unwrap())
	}
	if !errors.Is(refusal, refusal.Unwrap()) {
		t.Error("errors.Is(refusal, refusal.Unwrap()) = false, want true")
	}
}
