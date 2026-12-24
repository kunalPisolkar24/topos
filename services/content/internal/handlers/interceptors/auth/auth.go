package auth

import (
	"context"
	"crypto/subtle"
	"strings"

	"connectrpc.com/connect"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
)

type ownerKey struct{}

func OwnerFrom(ctx context.Context) (string, error) {
	ownerID, ok := ctx.Value(ownerKey{}).(string)
	if !ok || ownerID == "" {
		return "", connect.NewError(connect.CodeUnauthenticated, errMissingUserID)
	}
	return ownerID, nil
}

func NewAuthInterceptor(apiKey string, telemetry observability.Telemetry) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if !credentialMatches(apiKey, req.Header().Get(apiKeyHeader)) {
				recordAuthRefusal(telemetry, observability.AuthRefusalAPIKey)
				return nil, connect.NewError(connect.CodeUnauthenticated, errInvalidAPIKey)
			}
			ownerID := strings.TrimSpace(req.Header().Get(userIDHeader))
			if ownerID == "" {
				return nil, connect.NewError(connect.CodeUnauthenticated, errMissingUserID)
			}
			return next(context.WithValue(ctx, ownerKey{}, ownerID), req)
		}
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
