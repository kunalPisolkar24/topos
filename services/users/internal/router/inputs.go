package router

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/activity"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/ratelimit"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
)

type Dependencies struct {
	Database    db.Database
	GraphQL     http.Handler
	Users       services.UserService
	APIKey      string
	Sessions    auth.SessionLookup
	RateLimiter *ratelimit.RateLimiter
	Activity    *activity.Toucher
	Telemetry   observability.Telemetry
	Logger      *zap.Logger
}
