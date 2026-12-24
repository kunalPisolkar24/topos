package chats

import (
	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/emptypb"

	chatv1 "github.com/kunalPisolkar24/topos/services/content/proto/chats"
)

type (
	Chat            = chatv1.Chat
	ChatSummary     = chatv1.ChatSummary
	Message         = chatv1.Message
	Role            = chatv1.Role
	Empty           = emptypb.Empty
	Request[T any]  = connect.Request[T]
	Response[T any] = connect.Response[T]

	CreateChatRequest           = chatv1.CreateChatRequest
	GetChatRequest              = chatv1.GetChatRequest
	ListChatsRequest            = chatv1.ListChatsRequest
	ListChatsResponse           = chatv1.ListChatsResponse
	RenameChatRequest           = chatv1.RenameChatRequest
	DeleteChatRequest           = chatv1.DeleteChatRequest
	SaveUserMessageRequest      = chatv1.SaveUserMessageRequest
	SaveAssistantMessageRequest = chatv1.SaveAssistantMessageRequest
	GetChatHistoryRequest       = chatv1.GetChatHistoryRequest
	GetChatHistoryResponse      = chatv1.GetChatHistoryResponse
)
