package activity

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	auth "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
)

// Toucher slides the authenticated session's expiry at most once per
// touch window (a cache marker gates the datastore write).
type Toucher struct {
	deps Dependencies
}

func New(deps Dependencies) *Toucher {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Toucher{deps: deps}
}

func (t *Toucher) Touch(ctx context.Context) {
	touch, cache, logger := t.deps.Touch, t.deps.Cache, t.deps.Logger
	if touch == nil || cache == nil {
		return
	}
	id, ok := auth.SessionIDFrom(ctx)
	if !ok {
		return
	}

	key := keys.DataKey(keys.SessionTouchResource(id.String()))
	var seen int64
	found, err := cache.Get(ctx, key, &seen)
	if err != nil {
		observability.FromContext(ctx, logger).Warn("handlers: session activity cache read failed", zap.Error(err))
	} else if found {
		return
	}
	if err := cache.Set(ctx, key, time.Now().Unix(), keys.SessionTouchTTL); err != nil {
		observability.FromContext(ctx, logger).Warn("handlers: session activity cache write failed", zap.Error(err))
	}

	now := time.Now()
	if _, err := touch.TouchSession(ctx, sessionsrepo.TouchSessionInput{ID: id, SeenAt: now, ExpiresAt: now.Add(t.deps.SessionTTL), MaxAge: t.deps.SessionMaxLifetime}); err != nil {
		observability.FromContext(ctx, logger).Warn("handlers: session activity update failed", zap.Error(err))
	}
}

// GinMiddleware touches the session after the session-auth middleware
// has put the user and session ids on the context.
func (t *Toucher) GinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		t.Touch(c.Request.Context())
		c.Next()
	}
}
