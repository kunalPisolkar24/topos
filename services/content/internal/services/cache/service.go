package cache

import (
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	chatsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chats"
)

// CachedChats is the cache-aside decorator over the chat repository: reads
// serve the negative-cache-guarded, lock-filled entries, and writes
// invalidate the entries they make stale. Meta, list, and head are three
// cache families, so each gets its own decorator base (operation names).
type CachedChats struct {
	repo chatsrepo.ChatRepository
	meta decorator.Base
	list decorator.Base
	head decorator.Base
}

var _ chatsrepo.ChatRepository = (*CachedChats)(nil)

func NewCachedChats(deps CachedChatsDependencies) *CachedChats {
	return &CachedChats{
		repo: deps.Repo,
		meta: decorator.New(deps.Config, decorator.Operations{
			Get:               observability.CacheOperationChat,
			Negative:          observability.CacheOperationNegative,
			Put:               observability.CacheOperationPutChat,
			Invalidate:        observability.CacheOperationInvalidateChat,
			InvalidateWarning: "cache: chat invalidation failed",
		}),
		list: decorator.New(deps.Config, decorator.Operations{
			Get:               observability.CacheOperationChatList,
			Put:               observability.CacheOperationPutChatList,
			Invalidate:        observability.CacheOperationInvalidateOwner,
			InvalidateWarning: "cache: chat list invalidation failed",
		}),
		head: decorator.New(deps.Config, decorator.Operations{
			Get:               observability.CacheOperationHead,
			Put:               observability.CacheOperationPutHead,
			Invalidate:        observability.CacheOperationInvalidateChat,
			InvalidateWarning: "cache: chat head invalidation failed",
		}),
	}
}
