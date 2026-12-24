package boot

import (
	"net/http"

	"github.com/kunalPisolkar24/topos/services/content/internal/config"
	ratelimit "github.com/kunalPisolkar24/topos/services/content/internal/handlers/interceptors/ratelimit"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/router"
	svccache "github.com/kunalPisolkar24/topos/services/content/internal/services/cache"
	chatservice "github.com/kunalPisolkar24/topos/services/content/internal/services/chat"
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
		Service:     service,
		APIKey:      cfg.APIKey,
		RateLimiter: deps.plane.Limiter,
		Limits:      limits,
		Logger:      deps.logger,
		Telemetry:   deps.telemetry,
	})
}

func newChatService(cfg config.Config, deps *dependencies) *chatservice.ChatService {
	cached := svccache.NewCachedChat(svccache.CachedChatDependencies{
		Repo:      deps.repo,
		Cache:     deps.plane.Entries,
		Locker:    deps.plane.Locker,
		Flights:   coalescer.NewFlightGroup(),
		Policy:    lock.NewPolicy(cfg.LockTTL),
		Logger:    deps.logger,
		Telemetry: deps.telemetry,
	})
	return chatservice.NewChatService(chatservice.Dependencies{Repo: cached})
}
