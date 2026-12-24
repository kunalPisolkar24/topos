package chats

import (
	chatsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chats"
)

type chatService struct {
	chats chatsrepo.ChatRepository
}

func NewChatService(deps ChatDependencies) ChatService {
	return &chatService{chats: deps.Chats}
}

var _ ChatService = (*chatService)(nil)
