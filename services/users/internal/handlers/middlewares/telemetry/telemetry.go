// Package telemetry records per-operation outcomes for the REST routes,
// keyed by REST operation instead of procedure.
package telemetry

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

// REST wraps a handler with an operation span and metrics recording.
func REST(telemetry observability.Telemetry, operation string) gin.HandlerFunc {
	if telemetry == nil {
		telemetry = observability.NullTelemetry{}
	}
	return func(c *gin.Context) {
		ctx, end := telemetry.TrackRPC(c.Request.Context(), operation)
		c.Request = c.Request.WithContext(ctx)
		start := time.Now()
		c.Next()
		status := statusForHTTP(c.Writer.Status())
		telemetry.RecordRPC(operation, status, time.Since(start))
		end(status)
	}
}

func statusForHTTP(code int) observability.RPCStatus {
	switch {
	case code >= 200 && code < 300:
		return observability.RPCStatusOK
	case code == http.StatusUnauthorized:
		return observability.RPCStatus("unauthenticated")
	case code == http.StatusBadRequest:
		return observability.RPCStatus("invalid_argument")
	case code == http.StatusNotFound:
		return observability.RPCStatus("not_found")
	case code == http.StatusConflict:
		return observability.RPCStatus("already_exists")
	case code == http.StatusPreconditionFailed:
		return observability.RPCStatus("failed_precondition")
	case code == http.StatusTooManyRequests:
		return observability.RPCStatus("rate_limited")
	case code == http.StatusServiceUnavailable:
		return observability.RPCStatus("unavailable")
	case code == http.StatusNotImplemented:
		return observability.RPCStatus("unimplemented")
	default:
		return observability.RPCStatusInternal
	}
}
