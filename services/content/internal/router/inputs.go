package router

import (
	"go.uber.org/zap"

	ratelimit "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/ratelimit"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	chatsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
)

type Dependencies struct {
	Database    db.Database
	Chats       chatsvc.ChatService
	APIKey      string
	RateLimiter limiter.Limiter
	Limits      ratelimit.Limits
	Logger      *zap.Logger
	Telemetry   observability.Telemetry
}
