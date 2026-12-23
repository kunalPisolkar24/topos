package usage

import (
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

type Dependencies struct {
	Counter    Counter
	DailyLimit int
	Telemetry  observability.Telemetry
	Logger     *zap.Logger
}
