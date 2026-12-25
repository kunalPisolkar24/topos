package observability

import (
	"github.com/gin-gonic/gin"
)

func Wire(t Telemetry, engine *gin.Engine) {
	if instrumenter, ok := t.(engineInstrumenter); ok {
		instrumenter.InstrumentEngine(engine)
	}
}
