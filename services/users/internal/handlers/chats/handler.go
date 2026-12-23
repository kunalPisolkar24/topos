package chats

import (
	"context"

	"connectrpc.com/connect"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/apierrors"
	authintercept "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	chatsconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/chats/usersv1connect"
)

type ChatHandler struct {
	chats services.ChatsService
}

var _ chatsconnect.ChatServiceHandler = (*ChatHandler)(nil)

func NewChat(deps Dependencies) *ChatHandler {
	return &ChatHandler{chats: deps.Chats}
}

func (c *ChatHandler) owner(ctx context.Context) (uuid.UUID, error) {
	if c.chats == nil {
		return uuid.Nil, apierrors.Unimplemented()
	}
	userID, ok := authintercept.UserIDFrom(ctx)
	if !ok {
		return uuid.Nil, apierrors.Unauthenticated()
	}
	return userID, nil
}

func (c *ChatHandler) CreateChat(ctx context.Context, req *Request[CreateChatRequest]) (*Response[Chat], error) {
	userID, err := c.owner(ctx)
	if err != nil {
		return nil, err
	}
	chat, err := c.chats.CreateChat(ctx, userID, req.Msg)
	if err != nil {
		return nil, apierrors.Downstream(err)
	}
	return connect.NewResponse(chat), nil
}

func (c *ChatHandler) GetChat(ctx context.Context, req *Request[GetChatRequest]) (*Response[Chat], error) {
	userID, err := c.owner(ctx)
	if err != nil {
		return nil, err
	}
	chat, err := c.chats.GetChat(ctx, userID, req.Msg)
	if err != nil {
		return nil, apierrors.Downstream(err)
	}
	return connect.NewResponse(chat), nil
}

func (c *ChatHandler) ListChats(ctx context.Context, req *Request[ListChatsRequest]) (*Response[ListChatsResponse], error) {
	userID, err := c.owner(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := c.chats.ListChats(ctx, userID, req.Msg)
	if err != nil {
		return nil, apierrors.Downstream(err)
	}
	return connect.NewResponse(resp), nil
}

func (c *ChatHandler) RenameChat(ctx context.Context, req *Request[RenameChatRequest]) (*Response[ChatSummary], error) {
	userID, err := c.owner(ctx)
	if err != nil {
		return nil, err
	}
	summary, err := c.chats.RenameChat(ctx, userID, req.Msg)
	if err != nil {
		return nil, apierrors.Downstream(err)
	}
	return connect.NewResponse(summary), nil
}

func (c *ChatHandler) DeleteChat(ctx context.Context, req *Request[DeleteChatRequest]) (*Response[Empty], error) {
	userID, err := c.owner(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := c.chats.DeleteChat(ctx, userID, req.Msg); err != nil {
		return nil, apierrors.Downstream(err)
	}
	return connect.NewResponse(&Empty{}), nil
}

func (c *ChatHandler) SaveUserMessage(ctx context.Context, req *Request[SaveUserMessageRequest]) (*Response[Message], error) {
	userID, err := c.owner(ctx)
	if err != nil {
		return nil, err
	}
	message, err := c.chats.SaveUserMessage(ctx, userID, req.Msg)
	if err != nil {
		return nil, apierrors.Downstream(err)
	}
	return connect.NewResponse(message), nil
}

func (c *ChatHandler) SaveAnalysisMessage(ctx context.Context, req *Request[SaveAnalysisMessageRequest]) (*Response[Message], error) {
	userID, err := c.owner(ctx)
	if err != nil {
		return nil, err
	}
	message, err := c.chats.SaveAnalysisMessage(ctx, userID, req.Msg)
	if err != nil {
		return nil, apierrors.Downstream(err)
	}
	return connect.NewResponse(message), nil
}

func (c *ChatHandler) GetChatHistory(ctx context.Context, req *Request[GetChatHistoryRequest]) (*Response[GetChatHistoryResponse], error) {
	userID, err := c.owner(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := c.chats.GetChatHistory(ctx, userID, req.Msg)
	if err != nil {
		return nil, apierrors.Downstream(err)
	}
	return connect.NewResponse(resp), nil
}
