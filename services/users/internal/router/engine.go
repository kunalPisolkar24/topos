package router

import (
	"time"

	"github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

func newEngine(logger *zap.Logger, telemetry observability.Telemetry) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	// The trace middleware is registered first so its span brackets the
	// recovery: a panic the recovery absorbs would otherwise leave the span
	// open and the crash untraced.
	r := gin.New()
	observability.Wire(telemetry, r)
	r.Use(ginzap.GinzapWithConfig(logger, &ginzap.Config{
		TimeFormat: time.RFC3339,
		UTC:        true,
		SkipPaths:  []string{healthPath, readyPath},
	}), ginzap.RecoveryWithZap(logger, true))
	return r
}
