package router

import (
	"go.uber.org/zap"

	ratelimit "github.com/kunalPisolkar24/detectAI/services/chats/internal/handlers/interceptors/ratelimit"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/db"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/services"
)

type Dependencies struct {
	Database    db.Database
	Service     services.Service
	APIKey      string
	RateLimiter limiter.Limiter
	Limits      ratelimit.Limits
	Logger      *zap.Logger
	Telemetry   observability.Telemetry
}
