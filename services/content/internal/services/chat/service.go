package chat

import (
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/entries"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability"
	chatrepo "github.com/kunalPisolkar24/detectAI/services/chats/internal/repository/chat"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/services"
)

type ChatService struct {
	repo      chatrepo.Repository
	cache     entries.Cache
	locker    lock.Locker
	flights   coalescer.Coalescer
	policy    lock.Policy
	logger    *zap.Logger
	telemetry observability.Telemetry
}

func NewChatService(deps Dependencies) *ChatService {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &ChatService{
		repo: deps.Repo, cache: deps.Cache, locker: deps.Locker, flights: deps.Flights,
		policy: deps.Policy, logger: deps.Logger, telemetry: deps.Telemetry,
	}
}

var _ services.Service = (*ChatService)(nil)
