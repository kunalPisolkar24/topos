package chats

import (
	"context"

	"connectrpc.com/connect"

	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/apierrors"
	auth "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/auth"
	chatsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
	chatv1connect "github.com/kunalPisolkar24/topos/services/content/proto/chats/chatv1connect"
)

// Handler serves the ChatService surface; the identity of every request comes
// from the auth interceptor.
type Handler struct {
	chatv1connect.UnimplementedChatServiceHandler
	service chatsvc.ChatService
}

func New(service chatsvc.ChatService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateChat(ctx context.Context, req *Request[CreateChatRequest]) (*Response[Chat], error) {
	ownerID, err := auth.OwnerFrom(ctx)
	if err != nil {
		return nil, err
	}
	chat, err := h.service.CreateChat(ctx, ownerID, req.Msg.InitialMessage)
	if err != nil {
		return nil, apierrors.ToConnectError(err)
	}
	return connect.NewResponse(chatToProto(chat)), nil
}

func (h *Handler) GetChat(ctx context.Context, req *Request[GetChatRequest]) (*Response[Chat], error) {
	ownerID, err := auth.OwnerFrom(ctx)
	if err != nil {
		return nil, err
	}
	chat, messages, cursor, err := h.service.GetChat(ctx, ownerID, req.Msg.ChatId)
	if err != nil {
		return nil, apierrors.ToConnectError(err)
	}
	protoChat := chatToProto(chat)
	protoChat.Messages = messagesToProto(messages)
	protoChat.NextCursor = cursor
	return connect.NewResponse(protoChat), nil
}

func (h *Handler) ListChats(ctx context.Context, req *Request[ListChatsRequest]) (*Response[ListChatsResponse], error) {
	ownerID, err := auth.OwnerFrom(ctx)
	if err != nil {
		return nil, err
	}
	page, err := h.service.ListChats(ctx, ownerID, req.Msg.Cursor, int(req.Msg.Limit))
	if err != nil {
		return nil, apierrors.ToConnectError(err)
	}
	response := &ListChatsResponse{NextCursor: page.NextCursor}
	for _, summary := range page.Chats {
		response.Chats = append(response.Chats, summaryToProto(summary))
	}
	return connect.NewResponse(response), nil
}

func (h *Handler) RenameChat(ctx context.Context, req *Request[RenameChatRequest]) (*Response[ChatSummary], error) {
	ownerID, err := auth.OwnerFrom(ctx)
	if err != nil {
		return nil, err
	}
	summary, err := h.service.RenameChat(ctx, ownerID, req.Msg.ChatId, req.Msg.Title)
	if err != nil {
		return nil, apierrors.ToConnectError(err)
	}
	return connect.NewResponse(summaryToProto(summary)), nil
}

func (h *Handler) DeleteChat(ctx context.Context, req *Request[DeleteChatRequest]) (*Response[Empty], error) {
	ownerID, err := auth.OwnerFrom(ctx)
	if err != nil {
		return nil, err
	}
	if err := h.service.DeleteChat(ctx, ownerID, req.Msg.ChatId); err != nil {
		return nil, apierrors.ToConnectError(err)
	}
	return connect.NewResponse(&Empty{}), nil
}

func (h *Handler) SaveUserMessage(ctx context.Context, req *Request[SaveUserMessageRequest]) (*Response[Message], error) {
	ownerID, err := auth.OwnerFrom(ctx)
	if err != nil {
		return nil, err
	}
	saved, err := h.service.SaveUserMessage(ctx, chatsvc.SaveUserMessageInput{
		OwnerID:   ownerID,
		ChatID:    req.Msg.ChatId,
		MessageID: req.Msg.MessageId,
		Content:   req.Msg.Content,
		CreatedAt: timestampOf(req.Msg.CreatedAt),
	})
	if err != nil {
		return nil, apierrors.ToConnectError(err)
	}
	return connect.NewResponse(messageToProto(saved)), nil
}

func (h *Handler) SaveAssistantMessage(ctx context.Context, req *Request[SaveAssistantMessageRequest]) (*Response[Message], error) {
	ownerID, err := auth.OwnerFrom(ctx)
	if err != nil {
		return nil, err
	}
	saved, err := h.service.SaveAssistantMessage(ctx, chatsvc.SaveAssistantMessageInput{
		OwnerID:      ownerID,
		ChatID:       req.Msg.ChatId,
		MessageID:    req.Msg.MessageId,
		Content:      req.Msg.Content,
		CitedPostIDs: req.Msg.CitedPostIds,
		CreatedAt:    timestampOf(req.Msg.CreatedAt),
	})
	if err != nil {
		return nil, apierrors.ToConnectError(err)
	}
	return connect.NewResponse(messageToProto(saved)), nil
}

func (h *Handler) GetChatHistory(ctx context.Context, req *Request[GetChatHistoryRequest]) (*Response[GetChatHistoryResponse], error) {
	ownerID, err := auth.OwnerFrom(ctx)
	if err != nil {
		return nil, err
	}
	messages, cursor, err := h.service.GetChatHistory(ctx, chatsvc.GetChatHistoryInput{
		OwnerID: ownerID,
		ChatID:  req.Msg.ChatId,
		Cursor:  req.Msg.Cursor,
		Limit:   int(req.Msg.Limit),
	})
	if err != nil {
		return nil, apierrors.ToConnectError(err)
	}
	return connect.NewResponse(&GetChatHistoryResponse{Messages: messagesToProto(messages), NextCursor: cursor}), nil
}
