package router

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/activity"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/ratelimit"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	sessionsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/sessions"
	usersvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/users"
)

type Dependencies struct {
	Database       db.Database
	GraphQL        http.Handler
	Users          usersvc.UserService
	SessionService sessionsvc.SessionService
	APIKey         string
	Sessions       auth.SessionLookup
	RateLimiter    *ratelimit.RateLimiter
	Activity       *activity.Toucher
	Telemetry      observability.Telemetry
	Logger         *zap.Logger
}
