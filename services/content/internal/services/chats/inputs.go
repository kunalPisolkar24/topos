package chats

import (
	chatsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chats"
)

type ChatDependencies struct {
	Chats chatsrepo.ChatRepository
}
