package boot

import (
	"net/http"

	"github.com/kunalPisolkar24/detectAI/services/users/graph"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/config"
	activity "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/activity"
	ratelimit "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/ratelimit"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/router"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services/auth"
	authcache "github.com/kunalPisolkar24/detectAI/services/users/internal/services/auth/cache"
)

func newRouter(cfg config.Config, deps *dependencies) http.Handler {
	policy := lock.NewPolicy(cfg.LockTTL)
	flights := coalescer.NewFlightGroup()

	cachedUsers := newCachedUsers(cfg, deps, policy, flights)
	cachedSessions := newCachedSessions(cfg, deps, policy, flights)
	cachedRegistrations := newCachedRegistrations(cfg, deps)
	authService := newAuthService(cfg, deps, cachedUsers, cachedSessions, cachedRegistrations)
	userService := auth.NewUserService(auth.UserDependencies{Users: cachedUsers, Sessions: cachedSessions, Cache: cachedUsers, Logger: deps.logger})
	oauthService := newOAuthService(cfg, deps, cachedUsers, cachedSessions, cachedRegistrations)
	limits := ratelimit.Limits{Read: cfg.RateLimitReadMax, Write: cfg.RateLimitWriteMax}
	rateLimiter := ratelimit.NewRateLimiter(deps.plane.Limiter, limits, deps.logger, deps.telemetry)
	toucher := activity.New(activity.Dependencies{Touch: deps.repo, Cache: deps.plane.Store, Logger: deps.logger, SessionTTL: cfg.SessionTTL, SessionMaxLifetime: cfg.SessionMaxLifetime})
	gql := graph.NewServer(graph.NewResolver(authService, userService, oauthService), graph.MiddlewareDeps{Sessions: cachedSessions, Activity: toucher, RateLimiter: rateLimiter, Telemetry: deps.telemetry})
	return router.New(router.Dependencies{Database: deps.dbClient, GraphQL: gql, Users: userService, APIKey: cfg.APIKey, Sessions: cachedSessions, RateLimiter: rateLimiter, Activity: toucher, Telemetry: deps.telemetry, Logger: deps.logger})
}

func newCachedUsers(cfg config.Config, deps *dependencies, policy lock.Policy, flights coalescer.Coalescer) *authcache.CachedUsers {
	return authcache.NewCachedUsers(authcache.CachedUsersDependencies{Repo: deps.repo, Store: deps.plane.Store, Locker: deps.plane.Locker, Policy: policy, QueryTimeout: cfg.QueryTimeout, Flights: flights, Telemetry: deps.telemetry, Logger: deps.logger})
}

func newCachedSessions(cfg config.Config, deps *dependencies, policy lock.Policy, flights coalescer.Coalescer) *authcache.CachedSessions {
	return authcache.NewCachedSessions(authcache.CachedSessionsDependencies{Repo: deps.repo, Store: deps.plane.Store, Locker: deps.plane.Locker, Policy: policy, QueryTimeout: cfg.QueryTimeout, Flights: flights, Telemetry: deps.telemetry, Logger: deps.logger})
}

func newCachedRegistrations(cfg config.Config, deps *dependencies) *authcache.CachedRegistrations {
	return authcache.NewCachedRegistrations(authcache.CachedRegistrationsDependencies{Repo: deps.repo, Store: deps.plane.Store, QueryTimeout: cfg.QueryTimeout, Logger: deps.logger})
}

func newAuthService(cfg config.Config, deps *dependencies, users *authcache.CachedUsers, sessions *authcache.CachedSessions, registrations *authcache.CachedRegistrations) *auth.AuthService {
	hasher := password.NewWithParams(password.Params{Memory: uint32(cfg.Argon2MemoryKiB), Iterations: uint32(cfg.Argon2Iterations), Parallelism: uint8(cfg.Argon2Parallelism)})
	return auth.NewAuthService(auth.Dependencies{Users: users, Sessions: sessions, Registrations: registrations, Hasher: hasher, SessionTTL: cfg.SessionTTL, Locator: deps.locator, Logger: deps.logger})
}

func newOAuthService(cfg config.Config, deps *dependencies, users *authcache.CachedUsers, sessions *authcache.CachedSessions, registrations *authcache.CachedRegistrations) *auth.OAuthService {
	return auth.NewOAuthService(auth.OAuthDependencies{Users: users, Identities: deps.repo, Sessions: sessions, Registrations: registrations, Verifier: deps.verifier, SessionTTL: cfg.SessionTTL, Locator: deps.locator, Logger: deps.logger})
}
