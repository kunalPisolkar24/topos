package chats

import (
	"context"
	"time"

	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
)

type ChatService interface {
	CreateChat(ctx context.Context, ownerID, initialMessage string) (chatmodels.Chat, error)
	GetChat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, []chatmodels.Message, string, error)
	ListChats(ctx context.Context, ownerID, cursor string, limit int) (chatmodels.ChatListPage, error)
	RenameChat(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error)
	DeleteChat(ctx context.Context, ownerID, chatID string) error
	SaveUserMessage(ctx context.Context, in SaveUserMessageInput) (chatmodels.Message, error)
	SaveAssistantMessage(ctx context.Context, in SaveAssistantMessageInput) (chatmodels.Message, error)
	GetChatHistory(ctx context.Context, in GetChatHistoryInput) ([]chatmodels.Message, string, error)
}

type SaveUserMessageInput struct {
	OwnerID   string
	ChatID    string
	MessageID string
	Content   string
	CreatedAt time.Time
}

type SaveAssistantMessageInput struct {
	OwnerID      string
	ChatID       string
	MessageID    string
	Content      string
	CitedPostIDs []string
	CreatedAt    time.Time
}

type GetChatHistoryInput struct {
	OwnerID string
	ChatID  string
	Cursor  string
	Limit   int
}
