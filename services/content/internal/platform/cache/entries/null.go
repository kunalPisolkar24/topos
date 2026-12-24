package entries

import (
	"context"

	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
)

type Null struct{}

var _ Cache = Null{}

func (Null) Chat(context.Context, string) (chatmodels.Chat, bool, error) {
	return chatmodels.Chat{}, false, nil
}

func (Null) PutChat(context.Context, chatmodels.Chat) error { return nil }

func (Null) ChatList(context.Context, string) (chatmodels.ChatListPage, bool, error) {
	return chatmodels.ChatListPage{}, false, nil
}

func (Null) PutChatList(context.Context, string, chatmodels.ChatListPage) error {
	return nil
}

func (Null) Head(context.Context, string) (chatmodels.Page, bool, error) {
	return chatmodels.Page{}, false, nil
}

func (Null) PutHead(context.Context, string, chatmodels.Page) error { return nil }

func (Null) InvalidateMeta(context.Context, string) error  { return nil }
func (Null) InvalidateChat(context.Context, string) error  { return nil }
func (Null) InvalidateOwner(context.Context, string) error { return nil }

func (Null) Missing(context.Context, string, string) (bool, error) { return false, nil }
func (Null) MarkMissing(context.Context, string, string) error     { return nil }
func (Null) ClearMissing(context.Context, string, string) error    { return nil }
