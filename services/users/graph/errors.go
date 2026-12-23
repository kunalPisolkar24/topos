package graph

import (
	"context"
	"errors"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/ratelimit"
)

// mapDomainError converts a middleware or service error into a
// client-safe GraphQL error carrying the shared wire code.
func mapDomainError(err error) *gqlerror.Error {
	var refusal *ratelimit.Refusal
	if errors.As(err, &refusal) {
		return &gqlerror.Error{
			Message: "rate limit exceeded",
			Extensions: map[string]any{
				"code":         "RATE_LIMITED",
				"retryAfterMs": refusal.Decision.RetryAfter.Milliseconds(),
				"limit":        refusal.Decision.Limit,
				"remaining":    refusal.Decision.Remaining,
				"scope":        string(refusal.Scope),
			},
		}
	}
	info := apierrors.Classify(err)
	extensions := map[string]any{"code": info.Code}
	if info.OAuthCode != "" {
		extensions["oauthCode"] = info.OAuthCode
	}
	return &gqlerror.Error{Message: info.Message, Extensions: extensions}
}

// PresentError is the gqlgen error presenter: errors resolvers already
// mapped keep their extensions, protocol/validation errors are marked
// BAD_REQUEST, and anything else is classified without leaking detail.
func PresentError(_ context.Context, err error) *gqlerror.Error {
	var gqlErr *gqlerror.Error
	if errors.As(err, &gqlErr) {
		if _, ok := gqlErr.Extensions["code"]; ok {
			return gqlErr
		}
		// Resolver errors carry a Path but no Locations; validation and
		// protocol errors carry Locations. Only the latter are BAD_REQUEST.
		if len(gqlErr.Locations) > 0 {
			return &gqlerror.Error{
				Message:    gqlErr.Message,
				Path:       gqlErr.Path,
				Locations:  gqlErr.Locations,
				Extensions: map[string]any{"code": "BAD_REQUEST"},
			}
		}
		mapped := mapDomainError(err)
		mapped.Path = gqlErr.Path
		return mapped
	}
	return mapDomainError(err)
}

// RecoverError converts a resolver panic into a generic error; the
// panic detail stays in the server log.
func RecoverError(_ context.Context, recovered any) error {
	zap.L().Error("graphql resolver panic", zap.Any("panic", recovered))
	return errors.New("internal error")
}
