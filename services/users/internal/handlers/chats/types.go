package chats

import (
	"connectrpc.com/connect"
	chatv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/chats"
	"google.golang.org/protobuf/types/known/emptypb"
)

type (
	Empty                      = emptypb.Empty
	Request[T any]             = connect.Request[T]
	Response[T any]            = connect.Response[T]
	Chat                       = chatv1.Chat
	ChatSummary                = chatv1.ChatSummary
	CreateChatRequest          = chatv1.CreateChatRequest
	DeleteChatRequest          = chatv1.DeleteChatRequest
	GetChatHistoryRequest      = chatv1.GetChatHistoryRequest
	GetChatHistoryResponse     = chatv1.GetChatHistoryResponse
	GetChatRequest             = chatv1.GetChatRequest
	ListChatsRequest           = chatv1.ListChatsRequest
	ListChatsResponse          = chatv1.ListChatsResponse
	Message                    = chatv1.Message
	RenameChatRequest          = chatv1.RenameChatRequest
	SaveAnalysisMessageRequest = chatv1.SaveAnalysisMessageRequest
	SaveUserMessageRequest     = chatv1.SaveUserMessageRequest
)
