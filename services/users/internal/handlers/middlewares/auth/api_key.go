package auth

import (
	"crypto/subtle"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

// NewAPIKeyMiddleware authenticates the caller before any user token,
// datastore, or limiter work happens.
func NewAPIKeyMiddleware(apiKey string, telemetry observability.Telemetry) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !credentialMatches(apiKey, c.GetHeader(apiKeyHeader)) {
			recordAuthRefusal(telemetry, observability.AuthRefusalAPIKey)
			apierrors.WriteREST(c.Writer, apierrors.ErrUnauthenticated)
			c.Abort()
			return
		}
		c.Next()
	}
}

func recordAuthRefusal(telemetry observability.Telemetry, reason string) {
	if telemetry != nil {
		telemetry.RecordAuthRefusal(reason)
	}
}

// Compares the presented key in constant time; a missing key is a mismatch.
func credentialMatches(expected, candidate string) bool {
	if candidate == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(candidate)) == 1
}
