package chats

import (
	"context"

	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
)

type ChatRepository interface {
	CreateChat(ctx context.Context, ownerID, title string) (chatmodels.Chat, error)
	Chat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, error)
	Chats(ctx context.Context, in ListChatsInput) ([]chatmodels.ChatSummary, string, error)
	RenameChat(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error)
	DeleteChat(ctx context.Context, ownerID, chatID string) error
	SaveUserMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error)
	SaveAssistantMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error)
	ChatHistory(ctx context.Context, in ChatHistoryInput) ([]chatmodels.Message, string, error)
}
