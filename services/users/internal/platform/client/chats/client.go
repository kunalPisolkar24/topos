package chats

import (
	"context"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/transport"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	chatv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/chats"
	"github.com/kunalPisolkar24/detectAI/services/users/proto/chats/chatv1connect"
)

const (
	apiKeyHeader = "x-api-key"
	userIDHeader = "x-user-id"
)

type client struct {
	rpc     chatv1connect.ChatServiceClient
	apiKey  string
	timeout time.Duration
}

func New(baseURL, apiKey string, timeout time.Duration, telemetry observability.Telemetry) (Client, error) {
	httpClient, err := transport.NewClient(baseURL)
	if err != nil {
		return nil, err
	}
	var opts []connect.ClientOption
	if telemetry != nil {
		opts = append(opts, connect.WithInterceptors(
			observability.NewDownstreamClientInterceptor(telemetry, observability.DownstreamChats),
		))
	}
	return &client{
		rpc:     chatv1connect.NewChatServiceClient(httpClient, baseURL, opts...),
		apiKey:  apiKey,
		timeout: timeout,
	}, nil
}

func (c *client) callContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if c.timeout <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, c.timeout)
}

func invoke[Req, Res any](
	c *client, ctx context.Context, userID string, req *Req,
	rpc func(context.Context, *connect.Request[Req]) (*connect.Response[Res], error),
) (*Res, error) {
	ctx, cancel := c.callContext(ctx)
	defer cancel()
	connectReq := connect.NewRequest(req)
	connectReq.Header().Set(apiKeyHeader, c.apiKey)
	connectReq.Header().Set(userIDHeader, userID)
	resp, err := rpc(ctx, connectReq)
	if err != nil {
		return nil, err
	}
	return resp.Msg, nil
}

func (c *client) CreateChat(ctx context.Context, userID string, req *chatv1.CreateChatRequest) (*chatv1.Chat, error) {
	return invoke(c, ctx, userID, req, c.rpc.CreateChat)
}

func (c *client) GetChat(ctx context.Context, userID string, req *chatv1.GetChatRequest) (*chatv1.Chat, error) {
	return invoke(c, ctx, userID, req, c.rpc.GetChat)
}

func (c *client) ListChats(ctx context.Context, userID string, req *chatv1.ListChatsRequest) (*chatv1.ListChatsResponse, error) {
	return invoke(c, ctx, userID, req, c.rpc.ListChats)
}

func (c *client) RenameChat(ctx context.Context, userID string, req *chatv1.RenameChatRequest) (*chatv1.ChatSummary, error) {
	return invoke(c, ctx, userID, req, c.rpc.RenameChat)
}

func (c *client) DeleteChat(ctx context.Context, userID string, req *chatv1.DeleteChatRequest) (*emptypb.Empty, error) {
	return invoke(c, ctx, userID, req, c.rpc.DeleteChat)
}

func (c *client) SaveUserMessage(ctx context.Context, userID string, req *chatv1.SaveUserMessageRequest) (*chatv1.Message, error) {
	return invoke(c, ctx, userID, req, c.rpc.SaveUserMessage)
}

func (c *client) SaveAnalysisMessage(ctx context.Context, userID string, req *chatv1.SaveAnalysisMessageRequest) (*chatv1.Message, error) {
	return invoke(c, ctx, userID, req, c.rpc.SaveAnalysisMessage)
}

func (c *client) GetChatHistory(ctx context.Context, userID string, req *chatv1.GetChatHistoryRequest) (*chatv1.GetChatHistoryResponse, error) {
	return invoke(c, ctx, userID, req, c.rpc.GetChatHistory)
}
