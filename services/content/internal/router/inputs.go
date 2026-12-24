package router

import (
	"go.uber.org/zap"

	ratelimit "github.com/kunalPisolkar24/topos/services/content/internal/handlers/interceptors/ratelimit"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/services"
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
