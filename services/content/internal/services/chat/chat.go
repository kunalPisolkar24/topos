package chat

import (
	"context"
	"errors"

	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
	chatrepo "github.com/kunalPisolkar24/detectAI/services/chats/internal/repository/chat"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/services"
)

func (s *ChatService) CreateChat(ctx context.Context, ownerID, initialMessage string) (chatmodels.Chat, error) {
	if err := chatmodels.ValidateContent(initialMessage); err != nil {
		return chatmodels.Chat{}, s.reject(err)
	}
	title := chatmodels.DeriveChatTitle(initialMessage)
	if err := chatmodels.ValidateChatTitle(title); err != nil {
		return chatmodels.Chat{}, s.reject(err)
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
	s.clearMissing(ctx, ownerID, chat.ID)
	s.invalidateOwner(ctx, ownerID)
	return chat, nil
}

func (s *ChatService) GetChat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, []chatmodels.Message, string, error) {
	if err := chatmodels.ValidateChatID(chatID); err != nil {
		return chatmodels.Chat{}, nil, "", s.reject(err)
	}
	chat, err := s.cachedChat(ctx, ownerID, chatID)
	if err != nil {
		return chatmodels.Chat{}, nil, "", err
	}
	page, err := s.headPage(ctx, ownerID, chatID, chatmodels.DefaultHistoryLimit)
	if err != nil {
		return chatmodels.Chat{}, nil, "", err
	}
	return chat, page.Messages, page.NextCursor, nil
}

func (s *ChatService) ListChats(ctx context.Context, ownerID, cursor string, limit int) (chatmodels.ChatListPage, error) {
	return s.cachedList(ctx, ownerID, cursor, chatmodels.ClampChatsLimit(limit))
}

func (s *ChatService) RenameChat(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error) {
	if err := chatmodels.ValidateChatID(chatID); err != nil {
		return chatmodels.ChatSummary{}, s.reject(err)
	}
	if err := chatmodels.ValidateChatTitle(title); err != nil {
		return chatmodels.ChatSummary{}, s.reject(err)
	}
	summary, err := s.repo.RenameChat(ctx, ownerID, chatID, title)
	if err != nil {
		return chatmodels.ChatSummary{}, err
	}
	s.invalidateMeta(ctx, chatID, ownerID)
	return summary, nil
}

func (s *ChatService) DeleteChat(ctx context.Context, ownerID, chatID string) error {
	if err := chatmodels.ValidateChatID(chatID); err != nil {
		return s.reject(err)
	}
	if err := s.repo.DeleteChat(ctx, ownerID, chatID); err != nil {
		return err
	}
	s.invalidateChat(ctx, chatID, ownerID)
	return nil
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
		return chatmodels.Message{}, s.reject(err)
	}
	saved, err := s.repo.SaveUserMessage(ctx, in.OwnerID, message)
	if err != nil {
		return chatmodels.Message{}, err
	}
	s.invalidateChat(ctx, in.ChatID, in.OwnerID)
	return saved, nil
}

func (s *ChatService) SaveAnalysisMessage(ctx context.Context, in services.SaveAnalysisMessageInput) (chatmodels.Message, error) {
	message := chatmodels.Message{
		ID:        in.MessageID,
		ChatID:    in.ChatID,
		Role:      chatmodels.RoleAssistant,
		CreatedAt: in.CreatedAt,
		Analysis:  in.Analysis,
	}
	if err := message.ValidateAnalysis(); err != nil {
		return chatmodels.Message{}, s.reject(err)
	}
	saved, err := s.repo.SaveAnalysisMessage(ctx, in.OwnerID, message)
	if err != nil {
		return chatmodels.Message{}, err
	}
	s.invalidateChat(ctx, in.ChatID, in.OwnerID)
	return saved, nil
}

func (s *ChatService) GetChatHistory(ctx context.Context, in services.GetChatHistoryInput) ([]chatmodels.Message, string, error) {
	if err := chatmodels.ValidateChatID(in.ChatID); err != nil {
		return nil, "", s.reject(err)
	}
	limit := chatmodels.ClampHistoryLimit(in.Limit)
	if in.Cursor != "" {
		messages, next, err := s.repo.ChatHistory(ctx, chatrepo.ChatHistoryInput{
			OwnerID: in.OwnerID, ChatID: in.ChatID, Cursor: in.Cursor, Limit: limit,
		})
		if err != nil {
			return nil, "", err
		}
		return messages, next, nil
	}
	if _, err := s.cachedChat(ctx, in.OwnerID, in.ChatID); err != nil {
		return nil, "", err
	}
	page, err := s.headPage(ctx, in.OwnerID, in.ChatID, limit)
	if err != nil {
		return nil, "", err
	}
	return page.Messages, page.NextCursor, nil
}

func (s *ChatService) reject(err error) error {
	var validation *chatmodels.ValidationError
	if errors.As(err, &validation) {
		s.telemetry.RecordValidationRejection(validation.Field)
	}
	return err
}
