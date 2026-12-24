package boot

import (
	"net/http"

	"github.com/kunalPisolkar24/topos/services/content/internal/config"
	ratelimit "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/ratelimit"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/router"
	svccache "github.com/kunalPisolkar24/topos/services/content/internal/services/cache"
	chatsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
)

func newRouter(cfg config.Config, deps *dependencies) http.Handler {
	service := newChatService(cfg, deps)
	limits := ratelimit.Limits{
		Read:   cfg.RateLimitReadMax,
		Create: cfg.RateLimitCreateMax,
		Write:  cfg.RateLimitWriteMax,
	}
	return router.New(router.Dependencies{
		Database:    deps.dbClient,
		Chats:       service,
		APIKey:      cfg.APIKey,
		RateLimiter: deps.plane.Limiter,
		Limits:      limits,
		Logger:      deps.logger,
		Telemetry:   deps.telemetry,
	})
}

func newChatService(cfg config.Config, deps *dependencies) chatsvc.ChatService {
	cacheCfg := decorator.Config{
		Store:        deps.plane.Store,
		Locker:       deps.plane.Locker,
		Policy:       lock.NewPolicy(cfg.LockTTL),
		Flights:      deps.plane.Flights,
		QueryTimeout: cfg.QueryTimeout,
		Telemetry:    deps.telemetry,
		Logger:       deps.logger,
	}
	cached := svccache.NewCachedChats(svccache.CachedChatsDependencies{Repo: deps.repo, Config: cacheCfg})
	return chatsvc.NewChatService(chatsvc.ChatDependencies{Chats: cached})
}
