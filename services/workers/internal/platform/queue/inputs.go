package queue

import (
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability"
)

type Dependencies struct {
	Queue         Queue
	Consumer      contracts.Consumer
	BatchSize     int
	Wait          time.Duration
	Backoff       time.Duration
	IngestTimeout time.Duration
	Telemetry     observability.Telemetry
	Logger        *zap.Logger
}
