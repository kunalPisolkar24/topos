package boot

import (
	"net/http"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/config"
	ratelimit "github.com/kunalPisolkar24/detectAI/services/chats/internal/handlers/interceptors/ratelimit"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/router"
	chatservice "github.com/kunalPisolkar24/detectAI/services/chats/internal/services/chat"
)

func NewRouter(cfg config.Config, deps *Dependencies) http.Handler {
	service := NewChatService(cfg, deps)
	limits := ratelimit.Limits{
		Read:   cfg.RateLimitReadMax,
		Create: cfg.RateLimitCreateMax,
		Write:  cfg.RateLimitWriteMax,
	}
	return router.New(router.Dependencies{
		Database:    deps.DBClient,
		Service:     service,
		APIKey:      cfg.APIKey,
		RateLimiter: deps.Plane.Limiter,
		Limits:      limits,
		Logger:      deps.Logger,
		Telemetry:   deps.Obs,
	})
}

func NewChatService(cfg config.Config, deps *Dependencies) *chatservice.ChatService {
	return chatservice.NewChatService(chatservice.Dependencies{
		Repo:      deps.Repo,
		Cache:     deps.Plane.Entries,
		Locker:    deps.Plane.Locker,
		Flights:   coalescer.NewFlightGroup(),
		Policy:    lock.NewPolicy(cfg.LockTTL),
		Logger:    deps.Logger,
		Telemetry: deps.Obs,
	})
}
