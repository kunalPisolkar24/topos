// Package router wires the route surface onto the gin engine: the
// GraphQL endpoint, the two plain-HTTP session routes, and probes.
// Construction of the GraphQL handler lives with the graph package;
// this package only orchestrates mounting and middleware.
package router

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/activity"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/client"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/probes"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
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

	toucher := deps.Activity
	if toucher == nil {
		toucher = activity.New(activity.Dependencies{Logger: logger})
	}

	r := newEngine(logger, telemetry)
	r.GET(healthPath, probes.Health)
	r.GET(readyPath, probes.Ready(deps.Database))

	shared := []gin.HandlerFunc{
		auth.NewAPIKeyMiddleware(deps.APIKey, telemetry),
		client.Middleware(),
		auth.HeaderMiddleware(),
	}

	if deps.GraphQL != nil {
		handlers := append([]gin.HandlerFunc{}, shared...)
		handlers = append(handlers, gin.WrapH(deps.GraphQL))
		r.Any(graphqlPath, handlers...)
	}

	registerREST(r, deps, toucher, shared)

	return r
}
