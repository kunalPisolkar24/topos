package auth

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
)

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

func Authenticate(ctx context.Context, header http.Header) (context.Context, error) {
	ownerID := strings.TrimSpace(header.Get(userIDHeader))
	if ownerID == "" {
		return nil, apierrors.ErrUnauthenticated
	}
	return WithOwner(ctx, ownerID), nil
}

func recordAuthRefusal(telemetry observability.Telemetry, reason string) {
	if telemetry != nil {
		telemetry.RecordAuthRefusal(reason)
	}
}

func credentialMatches(expected, candidate string) bool {
	if candidate == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(candidate)) == 1
}
