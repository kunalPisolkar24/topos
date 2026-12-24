package entries

import (
	"context"

	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/store"
)

type Entries struct {
	store store.Store
}

var _ Cache = (*Entries)(nil)

func New(store store.Store) *Entries {
	return &Entries{store: store}
}

func (e *Entries) Chat(ctx context.Context, chatID string) (chatmodels.Chat, bool, error) {
	var chat chatmodels.Chat
	found, err := e.store.Get(ctx, keys.ChatKey(chatID), &chat)
	if err != nil || !found {
		return chatmodels.Chat{}, false, err
	}
	return chat, true, nil
}

func (e *Entries) PutChat(ctx context.Context, chat chatmodels.Chat) error {
	return e.store.Set(ctx, keys.ChatKey(chat.ID), chat, keys.ChatMetaTTL)
}

func (e *Entries) ChatList(ctx context.Context, ownerID string) (chatmodels.ChatListPage, bool, error) {
	var page chatmodels.ChatListPage
	found, err := e.store.Get(ctx, keys.OwnerChatsKey(ownerID), &page)
	if err != nil || !found {
		return chatmodels.ChatListPage{}, false, err
	}
	if page.Chats == nil {
		page.Chats = []chatmodels.ChatSummary{}
	}
	return page, true, nil
}

func (e *Entries) PutChatList(ctx context.Context, ownerID string, page chatmodels.ChatListPage) error {
	return e.store.Set(ctx, keys.OwnerChatsKey(ownerID), page, keys.ChatListTTL)
}

func (e *Entries) Head(ctx context.Context, chatID string) (chatmodels.Page, bool, error) {
	var page chatmodels.Page
	found, err := e.store.Get(ctx, keys.ChatHeadKey(chatID), &page)
	if err != nil || !found {
		return chatmodels.Page{}, false, err
	}
	if page.Messages == nil {
		page.Messages = []chatmodels.Message{}
	}
	return page, true, nil
}

func (e *Entries) PutHead(ctx context.Context, chatID string, page chatmodels.Page) error {
	return e.store.Set(ctx, keys.ChatHeadKey(chatID), page, keys.ChatHeadTTL)
}

func (e *Entries) InvalidateMeta(ctx context.Context, chatID string) error {
	return e.store.Delete(ctx, keys.ChatKey(chatID))
}

func (e *Entries) InvalidateChat(ctx context.Context, chatID string) error {
	return e.store.Delete(ctx, keys.ChatKey(chatID), keys.ChatHeadKey(chatID))
}

func (e *Entries) InvalidateOwner(ctx context.Context, ownerID string) error {
	return e.store.Delete(ctx, keys.OwnerChatsKey(ownerID))
}

func (e *Entries) Missing(ctx context.Context, ownerID, chatID string) (bool, error) {
	var marker string
	found, err := e.store.Get(ctx, keys.MissKey(keys.ChatLookupResource(ownerID, chatID)), &marker)
	if err != nil || !found {
		return false, err
	}
	return marker == missingMarker, nil
}

func (e *Entries) MarkMissing(ctx context.Context, ownerID, chatID string) error {
	return e.store.Set(ctx, keys.MissKey(keys.ChatLookupResource(ownerID, chatID)), missingMarker, keys.NegativeTTL)
}

func (e *Entries) ClearMissing(ctx context.Context, ownerID, chatID string) error {
	return e.store.Delete(ctx, keys.MissKey(keys.ChatLookupResource(ownerID, chatID)))
}
