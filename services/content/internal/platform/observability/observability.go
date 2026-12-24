package observability

import "github.com/gin-gonic/gin"

type RPCStatus string

type CacheResult string

type DatastoreResult string

// Wire attaches the HTTP-level instrumentation (route spans) to the engine
// when the telemetry implementation provides it.
func Wire(t Telemetry, engine *gin.Engine) {
	if instrumenter, ok := t.(engineInstrumenter); ok {
		instrumenter.InstrumentEngine(engine)
	}
}
