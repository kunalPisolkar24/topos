package runner

import (
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

type Dependencies struct {
	Client       jobs.Poster
	Registry     *jobs.Registry
	Params       jobs.Parameters
	Telemetry    observability.Telemetry
	Logger       *zap.Logger
	JobTimeout   time.Duration
	BatchTimeout time.Duration
}
