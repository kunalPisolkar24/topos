package router

import (
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

type Dependencies struct {
	Telemetry observability.Telemetry
	Logger    *zap.Logger
}
