// Package services holds the contracts shared by the chat use cases and their callers.
package services

import (
	"context"

	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chat"
)

type Service interface {
	CreateChat(ctx context.Context, ownerID, initialMessage string) (chatmodels.Chat, error)
	GetChat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, []chatmodels.Message, string, error)
	ListChats(ctx context.Context, ownerID, cursor string, limit int) (chatmodels.ChatListPage, error)
	RenameChat(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error)
	DeleteChat(ctx context.Context, ownerID, chatID string) error
	SaveUserMessage(ctx context.Context, in SaveUserMessageInput) (chatmodels.Message, error)
	SaveAssistantMessage(ctx context.Context, in SaveAssistantMessageInput) (chatmodels.Message, error)
	GetChatHistory(ctx context.Context, in GetChatHistoryInput) ([]chatmodels.Message, string, error)
}
