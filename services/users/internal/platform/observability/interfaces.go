package observability

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
)

// Telemetry is the app-facing seam; no OTel import reaches it.
type Telemetry interface {
	TrackRPC(ctx context.Context, procedure string) (context.Context, func(RPCStatus))

	RecordRPC(procedure string, code RPCStatus, duration time.Duration)

	RecordCacheOp(operation string, result CacheResult, duration time.Duration)

	RecordDatastoreOp(operation string, result DatastoreResult, duration time.Duration)

	RecordRateLimitRefusal(scope string)

	RecordAuthRefusal(reason string)

	RecordDownstream(service, procedure, code string, duration time.Duration)

	RecordUsageRefusal()

	RecordUsageCharge(premium bool)

	RecordPaymentEventOutcome(outcome string)

	Shutdown(ctx context.Context) error
}

type engineInstrumenter interface {
	InstrumentEngine(*gin.Engine)
}
