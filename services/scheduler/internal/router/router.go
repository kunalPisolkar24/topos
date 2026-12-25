// Package router wires the dev probe surface onto the gin engine.
package router

import (
	"time"

	"github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/handlers/probes"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

// New builds the dev HTTP engine; scheduled work never enters through it.
func New(obs observability.Telemetry, logger *zap.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	if logger == nil {
		logger = zap.NewNop()
	}
	r := gin.New()
	observability.Wire(obs, r)
	r.Use(ginzap.GinzapWithConfig(logger, &ginzap.Config{
		TimeFormat: time.RFC3339,
		UTC:        true,
		SkipPaths:  []string{"/api/v1/health", "/api/v1/ready"},
	}), ginzap.RecoveryWithZap(logger, true))

	v1 := r.Group("/api/v1")
	v1.GET("/health", probes.Health)
	v1.GET("/ready", probes.Ready)
	return r
}
