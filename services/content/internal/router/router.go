// Package router wires the route surface onto the gin engine: the
// GraphQL endpoint and probes. Construction of the GraphQL handler
// lives with the graph package; this package only orchestrates
// mounting and middleware.
package router

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	auth "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/auth"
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
