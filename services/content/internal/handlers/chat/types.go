package chat

import (
	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/emptypb"

	chatv1 "github.com/kunalPisolkar24/detectAI/services/chats/proto/chats"
)

type (
	Chat            = chatv1.Chat
	ChatSummary     = chatv1.ChatSummary
	Message         = chatv1.Message
	Analysis        = chatv1.Analysis
	AnalysisResult  = chatv1.AnalysisResult
	Scores          = chatv1.Scores
	Highlight       = chatv1.Highlight
	Role            = chatv1.Role
	Model           = chatv1.Model
	AnalysisState   = chatv1.AnalysisState
	Label           = chatv1.Label
	Empty           = emptypb.Empty
	Request[T any]  = connect.Request[T]
	Response[T any] = connect.Response[T]

	CreateChatRequest          = chatv1.CreateChatRequest
	GetChatRequest             = chatv1.GetChatRequest
	ListChatsRequest           = chatv1.ListChatsRequest
	ListChatsResponse          = chatv1.ListChatsResponse
	RenameChatRequest          = chatv1.RenameChatRequest
	DeleteChatRequest          = chatv1.DeleteChatRequest
	SaveUserMessageRequest     = chatv1.SaveUserMessageRequest
	SaveAnalysisMessageRequest = chatv1.SaveAnalysisMessageRequest
	GetChatHistoryRequest      = chatv1.GetChatHistoryRequest
	GetChatHistoryResponse     = chatv1.GetChatHistoryResponse
)
