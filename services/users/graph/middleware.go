package graph

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/kunalPisolkar24/topos/services/users/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/topos/services/users/internal/handlers/middlewares/activity"
	"github.com/kunalPisolkar24/topos/services/users/internal/handlers/middlewares/auth"
	"github.com/kunalPisolkar24/topos/services/users/internal/handlers/middlewares/ratelimit"
	"github.com/kunalPisolkar24/topos/services/users/internal/platform/observability"
)

type MiddlewareDeps struct {
	Sessions    auth.SessionLookup
	Activity    *activity.Toucher
	RateLimiter *ratelimit.RateLimiter
	Telemetry   observability.Telemetry
}

var protectedFields = map[string]bool{
	"Query.me":                  true,
	"Query.sessions":            true,
	"Query.linkedAccounts":      true,
	"Mutation.logout":           true,
	"Mutation.logoutAll":        true,
	"Mutation.revokeSession":    true,
	"Mutation.updateProfile":    true,
	"Mutation.linkOAuthAccount": true,
}

func isTopLevel(object string) bool {
	return object == "Query" || object == "Mutation"
}

func fieldScope(object string) (ratelimit.Scope, bool) {
	switch object {
	case "Query":
		return ratelimit.ScopeRead, true
	case "Mutation":
		return ratelimit.ScopeWrite, true
	}
	return "", false
}

func FieldMiddleware(deps MiddlewareDeps) graphql.FieldMiddleware {
	telemetry := deps.Telemetry
	if telemetry == nil {
		telemetry = observability.NullTelemetry{}
	}
	return func(ctx context.Context, next graphql.Resolver) (any, error) {
		fc := graphql.GetFieldContext(ctx)
		if fc == nil || !isTopLevel(fc.Object) || strings.HasPrefix(fc.Field.Name, "_") {
			return next(ctx)
		}
		operation := fc.Object + "." + fc.Field.Name

		ctx, end := telemetry.TrackRPC(ctx, operation)
		start := time.Now()
		status := observability.RPCStatusOK
		defer func() {
			if recovered := recover(); recovered != nil {
				telemetry.RecordRPC(operation, observability.RPCStatusInternal, time.Since(start))
				end(observability.RPCStatusInternal)
				panic(recovered)
			}
			telemetry.RecordRPC(operation, status, time.Since(start))
			end(status)
		}()

		if protectedFields[operation] {
			authedCtx, err := auth.Authenticate(ctx, auth.HeaderFrom(ctx), deps.Sessions, telemetry)
			if err != nil {
				status = statusFor(err)
				return nil, mapDomainError(err)
			}
			ctx = authedCtx
		}

		if deps.Activity != nil {
			deps.Activity.Touch(ctx)
		}

		if deps.RateLimiter != nil {
			if scope, ok := fieldScope(fc.Object); ok {
				identity := ratelimit.Identity(ctx, auth.HeaderFrom(ctx), auth.RemoteAddrFrom(ctx))
				if err := deps.RateLimiter.Check(ctx, scope, identity); err != nil {
					status = statusFor(err)
					return nil, mapDomainError(err)
				}
			}
		}

		result, err := next(ctx)
		if err != nil {
			status = statusFor(err)
		}
		return result, err
	}
}

func statusFor(err error) observability.RPCStatus {
	var refusal *ratelimit.Refusal
	if errors.As(err, &refusal) {
		return observability.RPCStatus("rate_limited")
	}
	var gqlErr *gqlerror.Error
	if errors.As(err, &gqlErr) {
		if code, ok := gqlErr.Extensions["code"].(string); ok && code != "" {
			return observability.RPCStatus(strings.ToLower(code))
		}
	}
	return observability.RPCStatus(strings.ToLower(apierrors.Classify(err).Code))
}
