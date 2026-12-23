// Package chats holds the use cases for the chats facade: authenticated
// pass-throughs to the chats service under the caller's identity.
package chats

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/emptypb"

	chatsclient "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/chats"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	chatv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/chats"
)

type Service struct {
	client chatsclient.Client
}

func NewService(deps Dependencies) *Service {
	return &Service{client: deps.Client}
}

var _ services.ChatsService = (*Service)(nil)

func (s *Service) CreateChat(ctx context.Context, userID uuid.UUID, req *chatv1.CreateChatRequest) (*chatv1.Chat, error) {
	return s.client.CreateChat(ctx, userID.String(), req)
}

func (s *Service) GetChat(ctx context.Context, userID uuid.UUID, req *chatv1.GetChatRequest) (*chatv1.Chat, error) {
	return s.client.GetChat(ctx, userID.String(), req)
}

func (s *Service) ListChats(ctx context.Context, userID uuid.UUID, req *chatv1.ListChatsRequest) (*chatv1.ListChatsResponse, error) {
	return s.client.ListChats(ctx, userID.String(), req)
}

func (s *Service) RenameChat(ctx context.Context, userID uuid.UUID, req *chatv1.RenameChatRequest) (*chatv1.ChatSummary, error) {
	return s.client.RenameChat(ctx, userID.String(), req)
}

func (s *Service) DeleteChat(ctx context.Context, userID uuid.UUID, req *chatv1.DeleteChatRequest) (*emptypb.Empty, error) {
	return s.client.DeleteChat(ctx, userID.String(), req)
}

func (s *Service) SaveUserMessage(ctx context.Context, userID uuid.UUID, req *chatv1.SaveUserMessageRequest) (*chatv1.Message, error) {
	return s.client.SaveUserMessage(ctx, userID.String(), req)
}

func (s *Service) SaveAnalysisMessage(ctx context.Context, userID uuid.UUID, req *chatv1.SaveAnalysisMessageRequest) (*chatv1.Message, error) {
	return s.client.SaveAnalysisMessage(ctx, userID.String(), req)
}

func (s *Service) GetChatHistory(ctx context.Context, userID uuid.UUID, req *chatv1.GetChatHistoryRequest) (*chatv1.GetChatHistoryResponse, error) {
	return s.client.GetChatHistory(ctx, userID.String(), req)
}
