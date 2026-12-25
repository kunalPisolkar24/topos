// Package observability instruments queue consumption.
package observability

import "github.com/gin-gonic/gin"

type JobStatus string

type FailureReason string

type DownstreamCode string

// Wire installs the route-span middleware on a wired boot; the null boot installs nothing.
func Wire(t Telemetry, engine *gin.Engine) {
	if instrumenter, ok := t.(engineInstrumenter); ok {
		instrumenter.InstrumentEngine(engine)
	}
}
