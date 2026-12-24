package chat

import (
	"context"

	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chat"
	chatrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chat"
	"github.com/kunalPisolkar24/topos/services/content/internal/services"
)

func (s *ChatService) CreateChat(ctx context.Context, ownerID, initialMessage string) (chatmodels.Chat, error) {
	if err := chatmodels.ValidateContent(initialMessage); err != nil {
		return chatmodels.Chat{}, err
	}
	title := chatmodels.DeriveChatTitle(initialMessage)
	if err := chatmodels.ValidateChatTitle(title); err != nil {
		return chatmodels.Chat{}, err
	}

	chat, err := s.repo.CreateChat(ctx, ownerID, title)
	if err != nil {
		return chatmodels.Chat{}, err
	}
	if _, err := s.repo.SaveUserMessage(ctx, ownerID, chatmodels.Message{
		ChatID:  chat.ID,
		Role:    chatmodels.RoleUser,
		Content: initialMessage,
	}); err != nil {
		return chatmodels.Chat{}, err
	}
	return chat, nil
}

func (s *ChatService) GetChat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, []chatmodels.Message, string, error) {
	if err := chatmodels.ValidateChatID(chatID); err != nil {
		return chatmodels.Chat{}, nil, "", err
	}
	chat, err := s.repo.Chat(ctx, ownerID, chatID)
	if err != nil {
		return chatmodels.Chat{}, nil, "", err
	}
	messages, next, err := s.repo.ChatHistory(ctx, chatrepo.ChatHistoryInput{
		OwnerID: ownerID, ChatID: chatID, Limit: chatmodels.DefaultHistoryLimit,
	})
	if err != nil {
		return chatmodels.Chat{}, nil, "", err
	}
	return chat, messages, next, nil
}

func (s *ChatService) ListChats(ctx context.Context, ownerID, cursor string, limit int) (chatmodels.ChatListPage, error) {
	chats, next, err := s.repo.Chats(ctx, chatrepo.ListChatsInput{
		OwnerID: ownerID, Cursor: cursor, Limit: chatmodels.ClampChatsLimit(limit),
	})
	if err != nil {
		return chatmodels.ChatListPage{}, err
	}
	return chatmodels.ChatListPage{Chats: chats, NextCursor: next}, nil
}

func (s *ChatService) RenameChat(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error) {
	if err := chatmodels.ValidateChatID(chatID); err != nil {
		return chatmodels.ChatSummary{}, err
	}
	if err := chatmodels.ValidateChatTitle(title); err != nil {
		return chatmodels.ChatSummary{}, err
	}
	return s.repo.RenameChat(ctx, ownerID, chatID, title)
}

func (s *ChatService) DeleteChat(ctx context.Context, ownerID, chatID string) error {
	if err := chatmodels.ValidateChatID(chatID); err != nil {
		return err
	}
	return s.repo.DeleteChat(ctx, ownerID, chatID)
}

func (s *ChatService) SaveUserMessage(ctx context.Context, in services.SaveUserMessageInput) (chatmodels.Message, error) {
	message := chatmodels.Message{
		ID:        in.MessageID,
		ChatID:    in.ChatID,
		Role:      chatmodels.RoleUser,
		Content:   in.Content,
		CreatedAt: in.CreatedAt,
	}
	if err := message.ValidateUser(); err != nil {
		return chatmodels.Message{}, err
	}
	return s.repo.SaveUserMessage(ctx, in.OwnerID, message)
}

func (s *ChatService) SaveAssistantMessage(ctx context.Context, in services.SaveAssistantMessageInput) (chatmodels.Message, error) {
	message := chatmodels.Message{
		ID:           in.MessageID,
		ChatID:       in.ChatID,
		Role:         chatmodels.RoleAssistant,
		Content:      in.Content,
		CitedPostIDs: in.CitedPostIDs,
		CreatedAt:    in.CreatedAt,
	}
	if err := message.ValidateAssistant(); err != nil {
		return chatmodels.Message{}, err
	}
	return s.repo.SaveAssistantMessage(ctx, in.OwnerID, message)
}

func (s *ChatService) GetChatHistory(ctx context.Context, in services.GetChatHistoryInput) ([]chatmodels.Message, string, error) {
	if err := chatmodels.ValidateChatID(in.ChatID); err != nil {
		return nil, "", err
	}
	if in.Cursor == "" {
		// The first page may be served from the per-chat head cache, so
		// ownership is checked against the meta entry first.
		if _, err := s.repo.Chat(ctx, in.OwnerID, in.ChatID); err != nil {
			return nil, "", err
		}
	}
	return s.repo.ChatHistory(ctx, chatrepo.ChatHistoryInput{
		OwnerID: in.OwnerID, ChatID: in.ChatID, Cursor: in.Cursor, Limit: chatmodels.ClampHistoryLimit(in.Limit),
	})
}
