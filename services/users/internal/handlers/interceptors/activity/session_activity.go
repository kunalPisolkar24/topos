package activity

import (
	"context"
	auth "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/auth"
	"time"

	connectrpc "connectrpc.com/connect"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	authrepo "github.com/kunalPisolkar24/detectAI/services/users/internal/repository/auth"
)

func NewSessionActivityInterceptor(deps Dependencies) connectrpc.UnaryInterceptorFunc {
	touch, cache, logger := deps.Touch, deps.Cache, deps.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	sessionTTL, sessionMaxLifetime := deps.SessionTTL, deps.SessionMaxLifetime
	return func(next connectrpc.UnaryFunc) connectrpc.UnaryFunc {
		return func(ctx context.Context, req connectrpc.AnyRequest) (connectrpc.AnyResponse, error) {
			if _, ok := auth.UserIDFrom(ctx); !ok || touch == nil {
				return next(ctx, req)
			}
			id, err := auth.SessionID(req.Header())
			if err != nil {
				return next(ctx, req)
			}

			key := keys.DataKey(keys.SessionTouchResource(id.String()))
			var seen int64
			found, err := cache.Get(ctx, key, &seen)
			if err != nil {
				observability.FromContext(ctx, logger).Warn("handlers: session activity cache read failed", zap.Error(err))
			} else if found {
				return next(ctx, req)
			}
			if err := cache.Set(ctx, key, time.Now().Unix(), keys.SessionTouchTTL); err != nil {
				observability.FromContext(ctx, logger).Warn("handlers: session activity cache write failed", zap.Error(err))
			}

			now := time.Now()
			if _, err := touch.TouchSession(ctx, authrepo.TouchSessionInput{ID: id, SeenAt: now, ExpiresAt: now.Add(sessionTTL), MaxAge: sessionMaxLifetime}); err != nil {
				observability.FromContext(ctx, logger).Warn("handlers: session activity update failed", zap.Error(err))
			}
			return next(ctx, req)
		}
	}
}
