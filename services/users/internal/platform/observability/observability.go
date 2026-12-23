// Package observability is the telemetry seam for the users service; no
// OTel import reaches its callers.
package observability

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// Wire attaches the HTTP-level instrumentation (route spans) to the engine
// when the telemetry implementation provides it.
func Wire(t Telemetry, engine *gin.Engine) {
	if instrumenter, ok := t.(engineInstrumenter); ok {
		instrumenter.InstrumentEngine(engine)
	}
}

func methodOf(procedure string) string {
	if index := strings.LastIndex(procedure, "/"); index >= 0 {
		return procedure[index+1:]
	}
	return procedure
}
