package cache

import (
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	chatsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chats"
	postsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/posts"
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

// CachedPosts is the cache-aside decorator over the post repository:
// meta entries by id and slug, plus first-page list entries. Posts are
// publicly readable, so entries carry no owner guard.
type CachedPosts struct {
	repo postsrepo.PostRepository
	meta decorator.Base
	list decorator.Base
}

var _ postsrepo.PostRepository = (*CachedPosts)(nil)

func NewCachedPosts(deps CachedPostsDependencies) *CachedPosts {
	return &CachedPosts{
		repo: deps.Repo,
		meta: decorator.New(deps.Config, decorator.Operations{
			Get:               observability.CacheOperationPost,
			Negative:          observability.CacheOperationNegative,
			Put:               observability.CacheOperationPutPost,
			Invalidate:        observability.CacheOperationInvalidatePost,
			InvalidateWarning: "cache: post invalidation failed",
		}),
		list: decorator.New(deps.Config, decorator.Operations{
			Get:               observability.CacheOperationPostList,
			Put:               observability.CacheOperationPutPostList,
			Invalidate:        observability.CacheOperationInvalidatePostList,
			InvalidateWarning: "cache: post list invalidation failed",
		}),
	}
}
