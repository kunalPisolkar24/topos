package chat

import (
	"context"

	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
)

// Repository is the chat data-access contract the service codes against. Every
// method threads the owner's id — a chat missing or not owned answers models.ErrNotFound.
type Repository interface {
	CreateChat(ctx context.Context, ownerID, title string) (chatmodels.Chat, error)
	Chat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, error)
	// Chats pages newest-first on the (updated_at, _id) keyset; an empty cursor
	// is the first page and the next-cursor return is empty at the end.
	Chats(ctx context.Context, in ListChatsInput) ([]chatmodels.ChatSummary, string, error)
	RenameChat(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error)
	// DeleteChat runs without a transaction: re-deleting an already-deleted chat succeeds,
	// another owner's chat is models.ErrNotFound.
	DeleteChat(ctx context.Context, ownerID, chatID string) error
	// SaveUserMessage is insert-only: a duplicate id replays the existing message, never overwrites it.
	SaveUserMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error)
	// SaveAnalysisMessage upserts the analysis state machine keyed on id: created_at
	// is set once, a foreign chat id is models.ErrNotFound, and a non-replay write
	// into a terminal state is models.ErrConflict.
	SaveAnalysisMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error)
	// ChatHistory pages newest-first on the (created_at, _id) keyset; an empty cursor
	// is the first page and the next-cursor return is empty at the end.
	ChatHistory(ctx context.Context, in ChatHistoryInput) ([]chatmodels.Message, string, error)
}
