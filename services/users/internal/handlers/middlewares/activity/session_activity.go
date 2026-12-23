package activity

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	auth "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	sessionsrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/sessions"
)

// Toucher slides the authenticated session's expiry at most once per
// touch window (a cache marker gates the datastore write).
type Toucher struct {
	deps Dependencies
	decorator.Base
}

func New(deps Dependencies) *Toucher {
	return &Toucher{
		deps: deps,
		Base: decorator.New(
			decorator.Config{Store: deps.Cache, Logger: deps.Logger},
			decorator.Operations{},
		),
	}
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
	if _, found, _ := decorator.TryGet(ctx, &t.Base, "", key, &seen, nil); found {
		return
	}
	t.Put(ctx, key, time.Now().Unix(), keys.SessionTouchTTL)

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
