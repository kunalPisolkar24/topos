package cache

import (
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/decorator"
	chatsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chats"
	postsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/posts"
)

type CachedChatsDependencies struct {
	Repo   chatsrepo.ChatRepository
	Config decorator.Config
}

type CachedPostsDependencies struct {
	Repo   postsrepo.PostRepository
	Config decorator.Config
}
