package cache

import (
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

func NewCachedUsers(deps CachedUsersDependencies) *CachedUsers {
	return &CachedUsers{
		repo: deps.Repo,
		Base: decorator.New(deps.Config, decorator.Operations{
			Get:               observability.CacheOperationUserGet,
			Pointer:           observability.CacheOperationUserPointer,
			Negative:          observability.CacheOperationUserNegative,
			Put:               observability.CacheOperationUserPut,
			Invalidate:        observability.CacheOperationUserInvalidate,
			InvalidateWarning: "cache: invalidation failed",
		}),
	}
}

func NewCachedSessions(deps CachedSessionsDependencies) *CachedSessions {
	return &CachedSessions{
		repo: deps.Repo,
		Base: decorator.New(deps.Config, decorator.Operations{
			Get:               observability.CacheOperationSessionGet,
			Epoch:             observability.CacheOperationSessionEpoch,
			Negative:          observability.CacheOperationSessionNegative,
			Put:               observability.CacheOperationSessionPut,
			Invalidate:        observability.CacheOperationSessionInvalidate,
			InvalidateWarning: "cache: session invalidation failed",
		}),
	}
}

func NewCachedAuth(deps CachedAuthDependencies) *CachedAuth {
	return &CachedAuth{
		repo: deps.Repo,
		Base: decorator.New(deps.Config, decorator.Operations{
			InvalidateWarning: "cache: registration invalidation failed",
		}),
	}
}
