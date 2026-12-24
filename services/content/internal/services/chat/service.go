package chat

import (
	chatrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chat"
	"github.com/kunalPisolkar24/topos/services/content/internal/services"
)

type ChatService struct {
	repo chatrepo.Repository
}

func NewChatService(deps Dependencies) *ChatService {
	return &ChatService{repo: deps.Repo}
}

var _ services.Service = (*ChatService)(nil)
