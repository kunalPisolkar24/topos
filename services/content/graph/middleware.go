package graph

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/apierrors"
	auth "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/auth"
	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/ratelimit"
	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	interactionsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/interactions"
)

// MiddlewareDeps is everything the field middleware needs beyond the
// resolver: rate limiting, telemetry, and the per-call deadline.
type MiddlewareDeps struct {
	RateLimiter *ratelimit.RateLimiter
	Telemetry   observability.Telemetry
	Timeout     time.Duration
}

// protectedFields need an authenticated owner: every chat field, and
// the post and interaction mutations. Post and tag queries are
// publicly readable and stay out of the set, as do the nested
// User.posts extension field and the Post state fields (likedByMe,
// savedByMe), which personalize opportunistically instead. Federation
// fields (_service, _entities) pass straight through unauthenticated.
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
	"Mutation.recordPostView":       true,
	"Mutation.likePost":             true,
	"Mutation.savePost":             true,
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

// interactionStateMemo folds each post's interaction state at most
// once per request, so a post's likedByMe and savedByMe fields — and
// repeat appearances of one post in a list — share one service call.
// Keyed by post alone: a request carries exactly one viewer.
type interactionStateMemo struct {
	mu     sync.Mutex
	states map[string]interactionmodels.State
}

func (m *interactionStateMemo) state(ctx context.Context, service interactionsvc.InteractionService, userID, postID string) (interactionmodels.State, error) {
	m.mu.Lock()
	if state, ok := m.states[postID]; ok {
		m.mu.Unlock()
		return state, nil
	}
	m.mu.Unlock()

	states, err := service.States(ctx, userID, []string{postID})
	if err != nil {
		return interactionmodels.State{}, err
	}
	state := states[postID]
	m.mu.Lock()
	m.states[postID] = state
	m.mu.Unlock()
	return state, nil
}

type interactionMemoContextKey struct{}

// withInteractionStateMemo installs a fresh memo on every request.
func withInteractionStateMemo(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		memo := &interactionStateMemo{states: make(map[string]interactionmodels.State)}
		ctx := context.WithValue(r.Context(), interactionMemoContextKey{}, memo)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func interactionMemoFrom(ctx context.Context) *interactionStateMemo {
	memo, _ := ctx.Value(interactionMemoContextKey{}).(*interactionStateMemo)
	return memo
}

// interactionState loads one post's like/save state for the viewer,
// sharing the per-request memo when middleware installed one. An
// unidentified viewer reads the neutral zero state.
func (r *postResolver) interactionState(ctx context.Context, postID string) (interactionmodels.State, error) {
	userID, ok := optionalOwnerID(ctx)
	if !ok {
		return interactionmodels.State{}, nil
	}
	if r.InteractionService == nil {
		return interactionmodels.State{}, apierrors.ErrUnimplemented
	}
	if memo := interactionMemoFrom(ctx); memo != nil {
		return memo.state(ctx, r.InteractionService, userID, postID)
	}
	states, err := r.InteractionService.States(ctx, userID, []string{postID})
	if err != nil {
		return interactionmodels.State{}, err
	}
	return states[postID], nil
}
