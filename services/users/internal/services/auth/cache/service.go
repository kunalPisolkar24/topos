package cache

import "go.uber.org/zap"

func NewCachedUsers(deps CachedUsersDependencies) *CachedUsers {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &CachedUsers{
		repo:         deps.Repo,
		store:        deps.Store,
		locker:       deps.Locker,
		policy:       deps.Policy,
		queryTimeout: deps.QueryTimeout,
		flights:      deps.Flights,
		telemetry:    deps.Telemetry,
		logger:       deps.Logger,
	}
}

func NewCachedSessions(deps CachedSessionsDependencies) *CachedSessions {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &CachedSessions{
		repo:         deps.Repo,
		store:        deps.Store,
		locker:       deps.Locker,
		policy:       deps.Policy,
		queryTimeout: deps.QueryTimeout,
		flights:      deps.Flights,
		telemetry:    deps.Telemetry,
		logger:       deps.Logger,
	}
}

func NewCachedRegistrations(deps CachedRegistrationsDependencies) *CachedRegistrations {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &CachedRegistrations{
		repo:         deps.Repo,
		store:        deps.Store,
		queryTimeout: deps.QueryTimeout,
		logger:       deps.Logger,
	}
}
