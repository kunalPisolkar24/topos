package testsupport

import (
	"context"

	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	chatsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
)

type StubService struct {
	CreateChatFunc           func(ctx context.Context, ownerID, initialMessage string) (chatmodels.Chat, error)
	GetChatFunc              func(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, []chatmodels.Message, string, error)
	ListChatsFunc            func(ctx context.Context, ownerID, cursor string, limit int) (chatmodels.ChatListPage, error)
	RenameChatFunc           func(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error)
	DeleteChatFunc           func(ctx context.Context, ownerID, chatID string) error
	SaveUserMessageFunc      func(ctx context.Context, in chatsvc.SaveUserMessageInput) (chatmodels.Message, error)
	SaveAssistantMessageFunc func(ctx context.Context, in chatsvc.SaveAssistantMessageInput) (chatmodels.Message, error)
	GetChatHistoryFunc       func(ctx context.Context, in chatsvc.GetChatHistoryInput) ([]chatmodels.Message, string, error)
}

var _ chatsvc.ChatService = StubService{}

func (s StubService) CreateChat(ctx context.Context, ownerID, initialMessage string) (chatmodels.Chat, error) {
	if s.CreateChatFunc == nil {
		return chatmodels.Chat{}, nil
	}
	return s.CreateChatFunc(ctx, ownerID, initialMessage)
}

func (s StubService) GetChat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, []chatmodels.Message, string, error) {
	if s.GetChatFunc == nil {
		return chatmodels.Chat{}, nil, "", nil
	}
	return s.GetChatFunc(ctx, ownerID, chatID)
}

func (s StubService) ListChats(ctx context.Context, ownerID, cursor string, limit int) (chatmodels.ChatListPage, error) {
	if s.ListChatsFunc == nil {
		return chatmodels.ChatListPage{}, nil
	}
	return s.ListChatsFunc(ctx, ownerID, cursor, limit)
}

func (s StubService) RenameChat(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error) {
	if s.RenameChatFunc == nil {
		return chatmodels.ChatSummary{}, nil
	}
	return s.RenameChatFunc(ctx, ownerID, chatID, title)
}

func (s StubService) DeleteChat(ctx context.Context, ownerID, chatID string) error {
	if s.DeleteChatFunc == nil {
		return nil
	}
	return s.DeleteChatFunc(ctx, ownerID, chatID)
}

func (s StubService) SaveUserMessage(ctx context.Context, in chatsvc.SaveUserMessageInput) (chatmodels.Message, error) {
	if s.SaveUserMessageFunc == nil {
		return chatmodels.Message{}, nil
	}
	return s.SaveUserMessageFunc(ctx, in)
}

func (s StubService) SaveAssistantMessage(ctx context.Context, in chatsvc.SaveAssistantMessageInput) (chatmodels.Message, error) {
	if s.SaveAssistantMessageFunc == nil {
		return chatmodels.Message{}, nil
	}
	return s.SaveAssistantMessageFunc(ctx, in)
}

func (s StubService) GetChatHistory(ctx context.Context, in chatsvc.GetChatHistoryInput) ([]chatmodels.Message, string, error) {
	if s.GetChatHistoryFunc == nil {
		return nil, "", nil
	}
	return s.GetChatHistoryFunc(ctx, in)
}
