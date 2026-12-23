package boot

import (
	"net/http"

	"github.com/kunalPisolkar24/detectAI/services/users/graph"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/config"
	activity "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/activity"
	ratelimit "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/ratelimit"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/router"
	authsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/auth"
	svccache "github.com/kunalPisolkar24/detectAI/services/users/internal/services/cache"
	sessionsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/sessions"
	usersvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/users"
)

func newRouter(cfg config.Config, deps *dependencies) http.Handler {
	cacheCfg := decorator.Config{
		Store:        deps.plane.Store,
		Locker:       deps.plane.Locker,
		Policy:       lock.NewPolicy(cfg.LockTTL),
		Flights:      deps.plane.Flights,
		QueryTimeout: cfg.QueryTimeout,
		Telemetry:    deps.telemetry,
		Logger:       deps.logger,
	}

	cachedUsers := svccache.NewCachedUsers(svccache.CachedUsersDependencies{Repo: deps.repo, Config: cacheCfg})
	cachedSessions := svccache.NewCachedSessions(svccache.CachedSessionsDependencies{Repo: deps.repo, Config: cacheCfg})
	cachedAuth := svccache.NewCachedAuth(svccache.CachedAuthDependencies{Repo: deps.repo, Config: cacheCfg})
	authService := newAuthService(cfg, deps, cachedUsers, cachedSessions, cachedAuth)
	userService := usersvc.NewUserService(usersvc.UserDependencies{Users: cachedUsers})
	sessionService := sessionsvc.NewSessionService(sessionsvc.SessionDependencies{Sessions: cachedSessions, Cache: cachedUsers, Logger: deps.logger})
	oauthService := newOAuthService(cfg, deps, cachedUsers, cachedSessions, cachedAuth)
	limits := ratelimit.Limits{Read: cfg.RateLimitReadMax, Write: cfg.RateLimitWriteMax}
	rateLimiter := ratelimit.NewRateLimiter(deps.plane.Limiter, limits, deps.logger, deps.telemetry)
	toucher := activity.New(activity.Dependencies{Touch: deps.repo, Cache: deps.plane.Store, Logger: deps.logger, SessionTTL: cfg.SessionTTL, SessionMaxLifetime: cfg.SessionMaxLifetime})
	gql := graph.NewServer(graph.NewResolver(authService, userService, sessionService, oauthService), graph.MiddlewareDeps{Sessions: cachedSessions, Activity: toucher, RateLimiter: rateLimiter, Telemetry: deps.telemetry})
	return router.New(router.Dependencies{Database: deps.dbClient, GraphQL: gql, Users: userService, SessionService: sessionService, APIKey: cfg.APIKey, Sessions: cachedSessions, RateLimiter: rateLimiter, Activity: toucher, Telemetry: deps.telemetry, Logger: deps.logger})
}

func newAuthService(cfg config.Config, deps *dependencies, users *svccache.CachedUsers, sessions *svccache.CachedSessions, registrations *svccache.CachedAuth) authsvc.AuthService {
	hasher := password.NewWithParams(password.Params{Memory: uint32(cfg.Argon2MemoryKiB), Iterations: uint32(cfg.Argon2Iterations), Parallelism: uint8(cfg.Argon2Parallelism)})
	return authsvc.NewAuthService(authsvc.Dependencies{Users: users, Sessions: sessions, Registrations: registrations, Hasher: hasher, SessionTTL: cfg.SessionTTL, Locator: deps.locator, Logger: deps.logger})
}

func newOAuthService(cfg config.Config, deps *dependencies, users *svccache.CachedUsers, sessions *svccache.CachedSessions, registrations *svccache.CachedAuth) authsvc.OAuthService {
	return authsvc.NewOAuthService(authsvc.OAuthDependencies{Users: users, Identities: deps.repo, Sessions: sessions, Registrations: registrations, Verifier: deps.verifier, SessionTTL: cfg.SessionTTL, Locator: deps.locator, Logger: deps.logger})
}
