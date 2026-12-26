package router

import (
	"time"

	"github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

func newEngine(logger *zap.Logger, telemetry observability.Telemetry) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	observability.Wire(telemetry, r)
	r.Use(ginzap.GinzapWithConfig(logger, &ginzap.Config{
		TimeFormat: time.RFC3339,
		UTC:        true,
		SkipPaths:  []string{healthPath, readyPath},
	}), ginzap.RecoveryWithZap(logger, true))
	return r
}
