package ratelimit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	auth "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/auth"
	client "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/client"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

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
