package observability

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
)

type Telemetry interface {
	TrackJob(ctx context.Context, job string) (context.Context, func())

	RecordJob(job string, status JobStatus, duration time.Duration)

	RecordFailure(job string, reason FailureReason)

	RecordDownstream(procedure string, code DownstreamCode, duration time.Duration)

	Flush(ctx context.Context) error

	Shutdown(ctx context.Context) error
}

type engineInstrumenter interface {
	InstrumentEngine(*gin.Engine)
}
