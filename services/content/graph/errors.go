package graph

import (
	"context"
	"errors"

	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/ratelimit"
)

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
	return &gqlerror.Error{
		Message:    info.Message,
		Extensions: map[string]any{"code": info.Code},
	}
}

func PresentError(_ context.Context, err error) *gqlerror.Error {
	var gqlErr *gqlerror.Error
	if errors.As(err, &gqlErr) {
		if _, ok := gqlErr.Extensions["code"]; ok {
			return gqlErr
		}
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

func RecoverError(_ context.Context, recovered any) error {
	zap.L().Error("graphql resolver panic", zap.Any("panic", recovered))
	return errors.New("internal error")
}
