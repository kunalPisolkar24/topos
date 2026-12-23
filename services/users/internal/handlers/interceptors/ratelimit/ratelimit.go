package ratelimit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	auth "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/auth"
	client "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/client"
	"go.uber.org/zap"
	"strconv"
	"sync"
	"time"

	connectrpc "connectrpc.com/connect"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	authconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/auth/usersv1connect"
	chatsconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/chats/usersv1connect"
	inferenceconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/inference/usersv1connect"
	userconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user/usersv1connect"
)

// A procedure that is not listed is not limited.
var scopeByProcedure = map[string]scope{
	userconnect.UserServiceGetMeProcedure:                     scopeRead,
	authconnect.AuthServiceRegisterProcedure:                  scopeWrite,
	authconnect.AuthServiceLoginProcedure:                     scopeWrite,
	authconnect.AuthServiceOAuthSignInProcedure:               scopeWrite,
	userconnect.UserServiceLogoutProcedure:                    scopeWrite,
	userconnect.UserServiceLogoutAllProcedure:                 scopeWrite,
	userconnect.UserServiceListSessionsProcedure:              scopeRead,
	userconnect.UserServiceRevokeSessionProcedure:             scopeWrite,
	userconnect.UserServiceGetUsageProcedure:                  scopeRead,
	userconnect.UserServiceUpdateProfileProcedure:             scopeWrite,
	userconnect.UserServiceListLinkedAccountsProcedure:        scopeRead,
	userconnect.UserServiceLinkOAuthAccountProcedure:          scopeWrite,
	chatsconnect.ChatServiceCreateChatProcedure:               scopeWrite,
	chatsconnect.ChatServiceGetChatProcedure:                  scopeRead,
	chatsconnect.ChatServiceListChatsProcedure:                scopeRead,
	chatsconnect.ChatServiceRenameChatProcedure:               scopeWrite,
	chatsconnect.ChatServiceDeleteChatProcedure:               scopeWrite,
	chatsconnect.ChatServiceSaveUserMessageProcedure:          scopeWrite,
	chatsconnect.ChatServiceSaveAnalysisMessageProcedure:      scopeWrite,
	chatsconnect.ChatServiceGetChatHistoryProcedure:           scopeRead,
	inferenceconnect.InferenceServiceDetectProcedure:          scopeWrite,
	inferenceconnect.InferenceServiceAnalyzeDocumentProcedure: scopeWrite,
}

type logSlot struct {
	key   string
	until time.Time
}

// logGate suppresses duplicate refusal log lines until an identity's budget has
// recovered. A fixed ring keeps the gate bounded no matter how many identities
// are refused; duplicate lines across replicas are bounded by the replica count.
type logGate struct {
	mu    sync.Mutex
	slots []logSlot
	next  int
}

func newLogGate() *logGate {
	return &logGate{slots: make([]logSlot, refusalLogSlots)}
}

func (g *logGate) allow(key string, hold time.Duration, now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, slot := range g.slots {
		if slot.key == key && now.Before(slot.until) {
			return false
		}
	}
	if hold <= 0 {
		hold = time.Second
	}
	g.slots[g.next] = logSlot{key: key, until: now.Add(hold)}
	g.next = (g.next + 1) % len(g.slots)
	return true
}

// RateLimiter carries the shared limiter state behind the unary and
// streaming interceptors. The check fails open: a cache fault lets the
// call through.
type RateLimiter struct {
	limiter   limiter.Limiter
	limits    Limits
	logger    *zap.Logger
	gate      *logGate
	telemetry observability.Telemetry
}

func NewRateLimiter(limiter limiter.Limiter, limits Limits, logger *zap.Logger, telemetry observability.Telemetry) *RateLimiter {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &RateLimiter{limiter: limiter, limits: limits, logger: logger, gate: newLogGate(), telemetry: telemetry}
}

func (r *RateLimiter) check(ctx context.Context, procedure, identity string) error {
	selected, limited := scopeByProcedure[procedure]
	if !limited {
		return nil
	}
	decision, err := r.limiter.Consume(ctx, identity, string(selected), r.limits.forScope(selected))
	if err != nil {
		observability.FromContext(ctx, r.logger).Warn("rate limit check failed open",
			zap.String("scope", string(selected)),
			zap.String("identity", identity),
			zap.Error(err))
		return nil
	}
	if !decision.Allowed {
		if r.telemetry != nil {
			r.telemetry.RecordRateLimitRefusal(string(selected))
		}
		if r.gate.allow(identity+":"+string(selected), decision.ResetAfter, time.Now()) {
			logRefusal(ctx, r.logger, identity, selected, decision)
		}
		return rateLimitError(decision)
	}
	return nil
}

func (r *RateLimiter) Unary() connectrpc.UnaryInterceptorFunc {
	return func(next connectrpc.UnaryFunc) connectrpc.UnaryFunc {
		return func(ctx context.Context, req connectrpc.AnyRequest) (connectrpc.AnyResponse, error) {
			if err := r.check(ctx, req.Spec().Procedure, rateLimitIdentity(ctx, req)); err != nil {
				return nil, err
			}
			return next(ctx, req)
		}
	}
}

type streamingInterceptorFunc func(next connectrpc.StreamingHandlerFunc) connectrpc.StreamingHandlerFunc

func (f streamingInterceptorFunc) WrapUnary(next connectrpc.UnaryFunc) connectrpc.UnaryFunc {
	return next
}

func (f streamingInterceptorFunc) WrapStreamingClient(next connectrpc.StreamingClientFunc) connectrpc.StreamingClientFunc {
	return next
}

func (f streamingInterceptorFunc) WrapStreamingHandler(next connectrpc.StreamingHandlerFunc) connectrpc.StreamingHandlerFunc {
	return f(next)
}

// Streaming is the streaming counterpart of Unary; unary interceptors do
// not see streaming calls.
func (r *RateLimiter) Streaming() connectrpc.Interceptor {
	return streamingInterceptorFunc(func(next connectrpc.StreamingHandlerFunc) connectrpc.StreamingHandlerFunc {
		return func(ctx context.Context, conn connectrpc.StreamingHandlerConn) error {
			if err := r.check(ctx, conn.Spec().Procedure, rateLimitIdentityStreaming(ctx, conn)); err != nil {
				return err
			}
			return next(ctx, conn)
		}
	})
}

// Authenticated calls carry a verified user id from the auth interceptor;
// everything else falls back to the client IP.
func rateLimitIdentity(ctx context.Context, req connectrpc.AnyRequest) string {
	if userID, ok := auth.UserIDFrom(ctx); ok {
		return "u:" + shortDigest(userID.String())
	}
	return "ip:" + shortDigest(client.ClientIP(req))
}

func rateLimitIdentityStreaming(ctx context.Context, conn connectrpc.StreamingHandlerConn) string {
	if userID, ok := auth.UserIDFrom(ctx); ok {
		return "u:" + shortDigest(userID.String())
	}
	return "ip:" + shortDigest(client.IPFrom(conn.RequestHeader(), conn.Peer().Addr))
}

func shortDigest(value string) string {
	digest := sha256.Sum256([]byte(value))
	return hex.EncodeToString(digest[:])[:16]
}

func logRefusal(ctx context.Context, logger *zap.Logger, identity string, selected scope, decision limiter.Decision) {
	observability.FromContext(ctx, logger).Info("rate limit refused",
		zap.String("scope", string(selected)),
		zap.String("identity", identity),
		zap.Int("remaining", decision.Remaining),
		zap.Int("limit", decision.Limit),
		zap.Int64("retry_after_ms", decision.RetryAfter.Milliseconds()))
}

func rateLimitError(decision limiter.Decision) error {
	err := connectrpc.NewError(connectrpc.CodeResourceExhausted, errRateLimitExceeded)
	err.Meta().Set("retry-after-ms", strconv.FormatInt(decision.RetryAfter.Milliseconds(), 10))
	err.Meta().Set("x-ratelimit-limit", strconv.Itoa(decision.Limit))
	err.Meta().Set("x-ratelimit-remaining", strconv.Itoa(decision.Remaining))
	return err
}
