package boot

import (
	"net/http"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/config"
	authhandlers "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/auth"
	chathandlers "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/chats"
	inferencehandlers "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/inference"
	activity "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/activity"
	client "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/client"
	ratelimit "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/ratelimit"
	paymenthandlers "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/router"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services/auth"
	authcache "github.com/kunalPisolkar24/detectAI/services/users/internal/services/auth/cache"
	chatsservice "github.com/kunalPisolkar24/detectAI/services/users/internal/services/chats"
	inferenceservice "github.com/kunalPisolkar24/detectAI/services/users/internal/services/inference"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services/payments"
	paymentscache "github.com/kunalPisolkar24/detectAI/services/users/internal/services/payments/cache"
	usageservice "github.com/kunalPisolkar24/detectAI/services/users/internal/services/usage"
)

func newRouter(cfg config.Config, deps *dependencies) http.Handler {
	policy := lock.NewPolicy(cfg.LockTTL)
	flights := coalescer.NewFlightGroup()

	cachedUsers := newCachedUsers(cfg, deps, policy, flights)
	cachedSessions := newCachedSessions(cfg, deps, policy, flights)
	authService := newAuthService(cfg, deps, cachedUsers, cachedSessions)
	userService := auth.NewUserService(auth.UserDependencies{Users: cachedUsers, Sessions: cachedSessions, Cache: cachedUsers, Logger: deps.logger})
	oauthService := newOAuthService(cfg, deps, cachedUsers, cachedSessions)
	cachedSubscriptions := paymentscache.NewCachedSubscriptions(paymentscache.Dependencies{Repo: deps.repo, Store: deps.plane.Store, Locker: deps.plane.Locker, Policy: policy, QueryTimeout: cfg.QueryTimeout, Flights: flights, Telemetry: deps.telemetry, Logger: deps.logger})
	paymentService := payments.NewPaymentService(payments.Dependencies{Tx: deps.repo, Events: deps.repo, Subscriptions: cachedSubscriptions, SubscriptionsWriter: deps.repo, Transactions: deps.repo, Methods: deps.repo, Addresses: deps.repo, Paddle: deps.paddleClient, Cache: cachedUsers, SubscriptionCache: cachedSubscriptions, Telemetry: deps.telemetry, Environment: cfg.PaddleEnvironment, Logger: deps.logger})
	chatsService := chatsservice.NewService(chatsservice.Dependencies{Client: deps.chatsClient})
	usageService := usageservice.NewService(usageservice.Dependencies{Counter: deps.repo, Subscriptions: cachedSubscriptions, DailyLimit: cfg.UsageDailyLimit, Telemetry: deps.telemetry, Environment: cfg.PaddleEnvironment, Logger: deps.logger})
	inferenceService := inferenceservice.NewService(inferenceservice.Dependencies{Client: deps.inferenceClient, Gate: usageService})

	limits := ratelimit.Limits{Read: cfg.RateLimitReadMax, Write: cfg.RateLimitWriteMax}
	rateLimiter := ratelimit.NewRateLimiter(deps.plane.Limiter, limits, deps.logger, deps.telemetry)
	clientInfo := client.NewClientInfoInterceptor()
	clientInfoStreaming := client.NewClientInfoStreamingInterceptor()
	activityInterceptor := activity.NewSessionActivityInterceptor(activity.Dependencies{Touch: deps.repo, Cache: deps.plane.Store, Logger: deps.logger, SessionTTL: cfg.SessionTTL, SessionMaxLifetime: cfg.SessionMaxLifetime})
	return router.New(router.Dependencies{Database: deps.dbClient, Auth: authhandlers.NewAuth(authhandlers.Dependencies{Auth: authService, OAuth: oauthService}), User: authhandlers.NewUser(authhandlers.UserDependencies{Users: userService, Usage: usageService, OAuth: oauthService}), Payment: paymenthandlers.NewPayment(paymenthandlers.Dependencies{Payments: paymentService}), PaymentWorker: paymenthandlers.NewWorker(paymenthandlers.Dependencies{Payments: paymentService}), Chat: chathandlers.NewChat(chathandlers.Dependencies{Chats: chatsService}), Inference: inferencehandlers.NewInference(inferencehandlers.Dependencies{Inference: inferenceService}), APIKey: cfg.APIKey, Sessions: cachedSessions, RateLimiter: rateLimiter, ClientInfo: clientInfo, ClientInfoStreaming: clientInfoStreaming, Activity: activityInterceptor, Telemetry: deps.telemetry, Logger: deps.logger})
}

func newCachedUsers(cfg config.Config, deps *dependencies, policy lock.Policy, flights coalescer.Coalescer) *authcache.CachedUsers {
	return authcache.NewCachedUsers(authcache.CachedUsersDependencies{Repo: deps.repo, Store: deps.plane.Store, Locker: deps.plane.Locker, Policy: policy, QueryTimeout: cfg.QueryTimeout, Flights: flights, Telemetry: deps.telemetry, Logger: deps.logger})
}

func newCachedSessions(cfg config.Config, deps *dependencies, policy lock.Policy, flights coalescer.Coalescer) *authcache.CachedSessions {
	return authcache.NewCachedSessions(authcache.CachedSessionsDependencies{Repo: deps.repo, Store: deps.plane.Store, Locker: deps.plane.Locker, Policy: policy, QueryTimeout: cfg.QueryTimeout, Flights: flights, Telemetry: deps.telemetry, Logger: deps.logger})
}

func newAuthService(cfg config.Config, deps *dependencies, users *authcache.CachedUsers, sessions *authcache.CachedSessions) *auth.AuthService {
	return auth.NewAuthService(auth.Dependencies{Users: users, Sessions: sessions, Hasher: password.New(), SessionTTL: cfg.SessionTTL, Locator: deps.locator, Logger: deps.logger})
}

func newOAuthService(cfg config.Config, deps *dependencies, users *authcache.CachedUsers, sessions *authcache.CachedSessions) *auth.OAuthService {
	return auth.NewOAuthService(auth.OAuthDependencies{Users: users, Identities: deps.repo, Sessions: sessions, Verifier: deps.verifier, SessionTTL: cfg.SessionTTL, Locator: deps.locator, Logger: deps.logger})
}
