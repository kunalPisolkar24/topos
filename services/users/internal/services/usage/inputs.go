package usage

import (
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

type Dependencies struct {
	Counter       Counter
	Subscriptions Subscriptions
	DailyLimit    int
	Telemetry     observability.Telemetry
	Environment   string
	Logger        *zap.Logger
}
