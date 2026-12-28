package router

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	auth "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/auth"
	outboxhandlers "github.com/kunalPisolkar24/topos/services/content/internal/handlers/outbox"
	posthandlers "github.com/kunalPisolkar24/topos/services/content/internal/handlers/posts"
	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/probes"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
)

func New(deps Dependencies) *gin.Engine {
	logger := deps.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	telemetry := deps.Telemetry
	if telemetry == nil {
		telemetry = observability.NullTelemetry{}
	}
	deps.Logger = logger
	deps.Telemetry = telemetry

	r := newEngine(logger, telemetry)
	r.GET(healthPath, probes.Health)
	r.GET(readyPath, probes.Ready(deps.Database))

	if deps.Events != nil || deps.Posts != nil {
		internal := r.Group(apiPrefix, auth.NewAPIKeyMiddleware(deps.APIKey, telemetry))
		if deps.Events != nil {
			outbox := outboxhandlers.NewREST(deps.Events)
			internal.GET("/outbox/dead", outbox.Dead)
			internal.POST("/outbox/claim", outbox.Claim)
			internal.POST("/outbox/:id/mark-published", outbox.MarkPublished)
			internal.POST("/outbox/:id/mark-failed", outbox.MarkFailed)
			internal.POST("/outbox/:id/replay", outbox.Replay)
		}
		if deps.Posts != nil {
			posts := posthandlers.NewREST(deps.Posts)
			internal.GET("/posts/:id", posts.Get)
			internal.PUT("/posts/:id/summary", posts.SetSummary)
			internal.POST("/posts/:id/summary/mark-failed", posts.MarkSummaryFailed)
		}
	}

	if deps.GraphQL != nil {
		handlers := []gin.HandlerFunc{
			auth.NewAPIKeyMiddleware(deps.APIKey, telemetry),
			auth.HeaderMiddleware(),
			gin.WrapH(deps.GraphQL),
		}
		r.Any(graphqlPath, handlers...)
	}

	return r
}
