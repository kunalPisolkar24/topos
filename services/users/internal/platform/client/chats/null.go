package chats

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/emptypb"

	chatv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/chats"
)

var errNotConfigured = errors.New("chats client not configured")

func unavailable() error {
	return connect.NewError(connect.CodeUnavailable, errNotConfigured)
}

// Null is the client installed when no chats URL is configured.
type Null struct{}

func (Null) CreateChat(context.Context, string, *chatv1.CreateChatRequest) (*chatv1.Chat, error) {
	return nil, unavailable()
}

func (Null) GetChat(context.Context, string, *chatv1.GetChatRequest) (*chatv1.Chat, error) {
	return nil, unavailable()
}

func (Null) ListChats(context.Context, string, *chatv1.ListChatsRequest) (*chatv1.ListChatsResponse, error) {
	return nil, unavailable()
}

func (Null) RenameChat(context.Context, string, *chatv1.RenameChatRequest) (*chatv1.ChatSummary, error) {
	return nil, unavailable()
}

func (Null) DeleteChat(context.Context, string, *chatv1.DeleteChatRequest) (*emptypb.Empty, error) {
	return nil, unavailable()
}

func (Null) SaveUserMessage(context.Context, string, *chatv1.SaveUserMessageRequest) (*chatv1.Message, error) {
	return nil, unavailable()
}

func (Null) SaveAnalysisMessage(context.Context, string, *chatv1.SaveAnalysisMessageRequest) (*chatv1.Message, error) {
	return nil, unavailable()
}

func (Null) GetChatHistory(context.Context, string, *chatv1.GetChatHistoryRequest) (*chatv1.GetChatHistoryResponse, error) {
	return nil, unavailable()
}
