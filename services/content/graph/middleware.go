package graph

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/apierrors"
	auth "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/auth"
	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/ratelimit"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
)

// MiddlewareDeps is everything the field middleware needs beyond the
// resolver: rate limiting, telemetry, and the per-call deadline.
type MiddlewareDeps struct {
	RateLimiter *ratelimit.RateLimiter
	Telemetry   observability.Telemetry
	Timeout     time.Duration
}

// protectedFields need an authenticated owner: every chat field, and
// the post mutations. Post and tag queries are publicly readable and
// stay out of the set, as does the nested User.posts extension field.
// Federation fields (_service, _entities) pass straight through
// unauthenticated.
var protectedFields = map[string]bool{
	"Query.chat":                    true,
	"Query.chats":                   true,
	"Query.chatHistory":             true,
	"Mutation.createChat":           true,
	"Mutation.renameChat":           true,
	"Mutation.deleteChat":           true,
	"Mutation.saveUserMessage":      true,
	"Mutation.saveAssistantMessage": true,
	"Mutation.createPost":           true,
	"Mutation.updatePost":           true,
	"Mutation.deletePost":           true,
}

func isTopLevel(object string) bool {
	return object == "Query" || object == "Mutation"
}

func fieldScope(object, field string) (ratelimit.Scope, bool) {
	switch object {
	case "Query":
		return ratelimit.ScopeRead, true
	case "Mutation":
		if field == "createChat" || field == "createPost" {
			return ratelimit.ScopeCreate, true
		}
		return ratelimit.ScopeWrite, true
	}
	return "", false
}

// FieldMiddleware is the old Connect interceptor chain, per top-level
// field: telemetry span, owner auth (protected fields), rate limit,
// then the RPC deadline, in that order. Federation fields
// (_service, _entities) and nested fields pass straight through.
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

		if deps.Timeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, deps.Timeout)
			defer cancel()
		}

		if protectedFields[operation] {
			authedCtx, err := auth.Authenticate(ctx, auth.HeaderFrom(ctx))
			if err != nil {
				status = statusFor(err)
				return nil, mapDomainError(err)
			}
			ctx = authedCtx
		}

		if deps.RateLimiter != nil {
			if scope, ok := fieldScope(fc.Object, fc.Field.Name); ok {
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
