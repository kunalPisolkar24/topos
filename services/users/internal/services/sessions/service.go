package sessions

import "go.uber.org/zap"

func NewSessionService(deps SessionDependencies) SessionService {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &sessionService{
		sessions: deps.Sessions,
		cache:    deps.Cache,
		logger:   deps.Logger,
	}
}

var _ SessionService = (*sessionService)(nil)
