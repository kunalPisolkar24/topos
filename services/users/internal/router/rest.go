package router

import (
	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/activity"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/ratelimit"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/telemetry"
	sessionshandlers "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/sessions"
	usershandlers "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/users"
)

func registerREST(r *gin.Engine, deps Dependencies, toucher *activity.Toucher, shared []gin.HandlerFunc) {
	users := usershandlers.NewREST(deps.Users)
	sessions := sessionshandlers.NewREST(deps.SessionService)

	protected := r.Group(apiPrefix)
	protected.Use(shared...)
	protected.GET("/me",
		telemetry.REST(deps.Telemetry, "REST.GET./api/v1/me"),
		auth.SessionMiddleware(deps.Sessions, deps.Telemetry),
		toucher.GinMiddleware(),
		deps.RateLimiter.GinMiddleware(ratelimit.ScopeRead),
		users.Me,
	)
	protected.POST("/sessions/cleanup",
		telemetry.REST(deps.Telemetry, "REST.POST./api/v1/sessions/cleanup"),
		sessions.Cleanup,
	)
}
