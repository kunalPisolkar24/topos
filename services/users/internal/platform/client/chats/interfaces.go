// Package chats is the outbound client for the chats service, spoken to
// over HTTP/2 with the Connect protocol.
package chats

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	chatv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/chats"
)

type Client interface {
	CreateChat(ctx context.Context, userID string, req *chatv1.CreateChatRequest) (*chatv1.Chat, error)
	GetChat(ctx context.Context, userID string, req *chatv1.GetChatRequest) (*chatv1.Chat, error)
	ListChats(ctx context.Context, userID string, req *chatv1.ListChatsRequest) (*chatv1.ListChatsResponse, error)
	RenameChat(ctx context.Context, userID string, req *chatv1.RenameChatRequest) (*chatv1.ChatSummary, error)
	DeleteChat(ctx context.Context, userID string, req *chatv1.DeleteChatRequest) (*emptypb.Empty, error)
	SaveUserMessage(ctx context.Context, userID string, req *chatv1.SaveUserMessageRequest) (*chatv1.Message, error)
	SaveAnalysisMessage(ctx context.Context, userID string, req *chatv1.SaveAnalysisMessageRequest) (*chatv1.Message, error)
	GetChatHistory(ctx context.Context, userID string, req *chatv1.GetChatHistoryRequest) (*chatv1.GetChatHistoryResponse, error)
}
