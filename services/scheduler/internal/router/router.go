package router

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/handlers/probes"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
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

	r := newEngine(logger, telemetry)
	r.GET(healthPath, probes.Health)
	r.GET(readyPath, probes.Ready)
	return r
}
