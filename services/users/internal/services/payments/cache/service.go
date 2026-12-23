package cache

import "go.uber.org/zap"

func NewCachedSubscriptions(deps Dependencies) *CachedSubscriptions {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &CachedSubscriptions{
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
