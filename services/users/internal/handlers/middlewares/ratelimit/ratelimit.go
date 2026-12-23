package ratelimit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	auth "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/auth"
	client "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/client"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

type logSlot struct {
	key   string
	until time.Time
}

// logGate suppresses duplicate refusal log lines until an identity's budget has
// recovered. A fixed ring keeps the gate bounded no matter how many identities
// are refused; duplicate lines across replicas are bounded by the replica count.
type logGate struct {
	mu    sync.Mutex
	slots []logSlot
	next  int
}

func newLogGate() *logGate {
	return &logGate{slots: make([]logSlot, refusalLogSlots)}
}

func (g *logGate) allow(key string, hold time.Duration, now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, slot := range g.slots {
		if slot.key == key && slot.until.After(now) {
			return false
		}
	}
	if hold <= 0 {
		hold = time.Second
	}
	g.slots[g.next] = logSlot{key: key, until: now.Add(hold)}
	g.next = (g.next + 1) % len(g.slots)
	return true
}

// RateLimiter carries the shared limiter state. The check fails open: a
// cache fault lets the call through.
type RateLimiter struct {
	limiter   limiter.Limiter
	limits    Limits
	logger    *zap.Logger
	gate      *logGate
	telemetry observability.Telemetry
}

func NewRateLimiter(limiter limiter.Limiter, limits Limits, logger *zap.Logger, telemetry observability.Telemetry) *RateLimiter {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &RateLimiter{limiter: limiter, limits: limits, logger: logger, gate: newLogGate(), telemetry: telemetry}
}

// Check consumes one unit from scope for identity; a refusal comes back
// as *Refusal carrying the limiter Decision.
func (r *RateLimiter) Check(ctx context.Context, scope Scope, identity string) error {
	if r == nil {
		return nil
	}
	decision, err := r.limiter.Consume(ctx, identity, string(scope), r.limits.forScope(scope))
	if err != nil {
		observability.FromContext(ctx, r.logger).Warn("rate limit check failed open",
			zap.String("scope", string(scope)),
			zap.String("identity", identity),
			zap.Error(err))
		return nil
	}
	if !decision.Allowed {
		if r.telemetry != nil {
			r.telemetry.RecordRateLimitRefusal(string(scope))
		}
		if r.gate.allow(identity+":"+string(scope), decision.ResetAfter, time.Now()) {
			logRefusal(ctx, r.logger, identity, scope, decision)
		}
		return &Refusal{Scope: scope, Decision: decision}
	}
	return nil
}

// GinMiddleware consumes one unit from scope per REST request.
func (r *RateLimiter) GinMiddleware(scope Scope) gin.HandlerFunc {
	return func(c *gin.Context) {
		identity := Identity(c.Request.Context(), c.Request.Header, c.Request.RemoteAddr)
		if err := r.Check(c.Request.Context(), scope, identity); err != nil {
			WriteRefusal(c.Writer, err)
			c.Abort()
			return
		}
		c.Next()
	}
}

// Identity prefers the authenticated user id on ctx (set by the session
// middleware); everything else falls back to the client IP.
func Identity(ctx context.Context, header http.Header, peerAddr string) string {
	if userID, ok := auth.UserIDFrom(ctx); ok {
		return "u:" + shortDigest(userID.String())
	}
	return "ip:" + shortDigest(client.IPFrom(header, peerAddr))
}

func shortDigest(value string) string {
	digest := sha256.Sum256([]byte(value))
	return hex.EncodeToString(digest[:16])
}

func logRefusal(ctx context.Context, logger *zap.Logger, identity string, selected Scope, decision limiter.Decision) {
	observability.FromContext(ctx, logger).Info("rate limit refused",
		zap.String("scope", string(selected)),
		zap.String("identity", identity),
		zap.Int("remaining", decision.Remaining),
		zap.Int("limit", decision.Limit),
		zap.Int64("retry_after_ms", decision.RetryAfter.Milliseconds()))
}

type refusalBody struct {
	Code         string `json:"code"`
	Message      string `json:"message"`
	RetryAfterMs int64  `json:"retryAfterMs"`
	Limit        int    `json:"limit"`
	Remaining    int    `json:"remaining"`
}

// WriteRefusal answers a *Refusal with HTTP 429 and the budget headers.
func WriteRefusal(w http.ResponseWriter, err error) {
	refusal, ok := err.(*Refusal)
	if !ok {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	decision := refusal.Decision
	retryAfter := decision.RetryAfter
	if retryAfter < time.Second {
		retryAfter = time.Second
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
	w.Header().Set("X-RateLimit-Limit", strconv.Itoa(decision.Limit))
	w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(decision.Remaining))
	w.WriteHeader(http.StatusTooManyRequests)
	_ = json.NewEncoder(w).Encode(refusalBody{
		Code:         "RATE_LIMITED",
		Message:      errRateLimitExceeded.Error(),
		RetryAfterMs: decision.RetryAfter.Milliseconds(),
		Limit:        decision.Limit,
		Remaining:    decision.Remaining,
	})
}
