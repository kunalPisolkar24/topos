package entries

import (
	"context"

	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
)

// Cache is the cache-aside surface over a chat's meta, the head page of its
// messages, and an owner's sidebar list. A miss is (zero value, false, nil);
// an error means the cache plane itself failed and the caller absorbs it,
// because a cache fault never fails an RPC.
type Cache interface {
	Chat(ctx context.Context, chatID string) (chatmodels.Chat, bool, error)
	PutChat(ctx context.Context, chat chatmodels.Chat) error
	ChatList(ctx context.Context, ownerID string) (chatmodels.ChatListPage, bool, error)
	PutChatList(ctx context.Context, ownerID string, page chatmodels.ChatListPage) error
	Head(ctx context.Context, chatID string) (chatmodels.Page, bool, error)
	PutHead(ctx context.Context, chatID string, page chatmodels.Page) error
	InvalidateMeta(ctx context.Context, chatID string) error
	InvalidateChat(ctx context.Context, chatID string) error
	InvalidateOwner(ctx context.Context, ownerID string) error
	Missing(ctx context.Context, ownerID, chatID string) (bool, error)
	MarkMissing(ctx context.Context, ownerID, chatID string) error
	ClearMissing(ctx context.Context, ownerID, chatID string) error
}
