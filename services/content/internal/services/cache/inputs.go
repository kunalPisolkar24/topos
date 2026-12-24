package cache

import (
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/decorator"
	chatsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chats"
)

type CachedChatsDependencies struct {
	Repo   chatsrepo.ChatRepository
	Config decorator.Config
}
