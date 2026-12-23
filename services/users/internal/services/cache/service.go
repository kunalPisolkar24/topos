package cache

import (
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

func NewCachedUsers(deps CachedUsersDependencies) *CachedUsers {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &CachedUsers{
		repo: deps.Repo,
		base: base{
			store:             deps.Store,
			locker:            deps.Locker,
			policy:            deps.Policy,
			telemetry:         deps.Telemetry,
			logger:            deps.Logger,
			queryTimeout:      deps.QueryTimeout,
			negativeOp:        observability.CacheOperationUserNegative,
			putOp:             observability.CacheOperationUserPut,
			invalidateOp:      observability.CacheOperationUserInvalidate,
			invalidateWarning: "cache: invalidation failed",
		},
		flights: deps.Flights,
	}
}

func NewCachedSessions(deps CachedSessionsDependencies) *CachedSessions {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &CachedSessions{
		repo: deps.Repo,
		base: base{
			store:             deps.Store,
			locker:            deps.Locker,
			policy:            deps.Policy,
			telemetry:         deps.Telemetry,
			logger:            deps.Logger,
			queryTimeout:      deps.QueryTimeout,
			negativeOp:        observability.CacheOperationSessionNegative,
			putOp:             observability.CacheOperationSessionPut,
			invalidateOp:      observability.CacheOperationSessionInvalidate,
			invalidateWarning: "cache: session invalidation failed",
		},
		flights: deps.Flights,
	}
}

func NewCachedRegistrations(deps CachedRegistrationsDependencies) *CachedRegistrations {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &CachedRegistrations{
		repo: deps.Repo,
		base: base{
			store:        deps.Store,
			logger:       deps.Logger,
			queryTimeout: deps.QueryTimeout,
		},
	}
}
