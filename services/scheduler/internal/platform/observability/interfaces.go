package observability

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
)

// Telemetry is the app-facing seam; no OTel import reaches it.
type Telemetry interface {
	TrackJob(ctx context.Context, job string) (context.Context, func())

	RecordJob(job string, status JobStatus, duration time.Duration)

	RecordFailure(job string, reason FailureReason)

	RecordDownstream(procedure string, code DownstreamCode, duration time.Duration)

	// Flush pushes pending telemetry after a Lambda invocation, where the
	// process stays warm and no Shutdown follows.
	Flush(ctx context.Context) error

	// Shutdown drains spans, metrics, and logs; export leftovers never fail the process.
	Shutdown(ctx context.Context) error
}

type engineInstrumenter interface {
	InstrumentEngine(*gin.Engine)
}
