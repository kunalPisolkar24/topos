package boot

import (
	"net/http"

	"github.com/kunalPisolkar24/topos/services/content/graph"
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
	rateLimiter := ratelimit.NewRateLimiter(deps.plane.Limiter, limits, deps.logger, deps.telemetry)
	gql := graph.NewServer(
		graph.NewResolver(service),
		graph.MiddlewareDeps{RateLimiter: rateLimiter, Telemetry: deps.telemetry, Timeout: rpcTimeout},
	)
	return router.New(router.Dependencies{
		Database:  deps.dbClient,
		GraphQL:   gql,
		APIKey:    cfg.APIKey,
		Telemetry: deps.telemetry,
		Logger:    deps.logger,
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
