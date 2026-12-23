package chats_test

import (
	"context"
	"errors"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/emptypb"

	chathandlers "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/chats"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	chatsservice "github.com/kunalPisolkar24/detectAI/services/users/internal/services/chats"
	chatv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/chats"
	chatsconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/chats/usersv1connect"
)

const testAPIKey = "users-inbound-key-16"

var (
	testUserID    = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	testSessionID = uuid.MustParse("22222222-2222-2222-2222-222222222222")
)

type fakeSessions struct{}

func (fakeSessions) GetSessionByID(_ context.Context, id uuid.UUID) (authmodels.SessionLookup, error) {
	if id != testSessionID {
		return authmodels.SessionLookup{}, models.ErrNotFound
	}
	return authmodels.SessionLookup{Session: authmodels.Session{UserID: testUserID, ExpiresAt: time.Now().Add(time.Hour)}}, nil
}

type fakeChatsClient struct {
	err         error
	nextCursor  string
	mu          sync.Mutex
	lastListReq *chatv1.ListChatsRequest
}

func (f *fakeChatsClient) recordedListReq() *chatv1.ListChatsRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastListReq
}

func (f *fakeChatsClient) CreateChat(context.Context, string, *chatv1.CreateChatRequest) (*chatv1.Chat, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &chatv1.Chat{Id: "chat-1", Title: "hello"}, nil
}

func (f *fakeChatsClient) GetChat(context.Context, string, *chatv1.GetChatRequest) (*chatv1.Chat, error) {
	if f.err != nil {
		return nil, f.err
	}
	return nil, connect.NewError(connect.CodeNotFound, errors.New("chat not found"))
}

func (f *fakeChatsClient) ListChats(_ context.Context, _ string, req *chatv1.ListChatsRequest) (*chatv1.ListChatsResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.mu.Lock()
	f.lastListReq = req
	f.mu.Unlock()
	return &chatv1.ListChatsResponse{Chats: []*chatv1.ChatSummary{{Id: "chat-1", Title: "hello"}}, NextCursor: f.nextCursor}, nil
}

func (f *fakeChatsClient) RenameChat(_ context.Context, _ string, req *chatv1.RenameChatRequest) (*chatv1.ChatSummary, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &chatv1.ChatSummary{Id: req.GetChatId(), Title: req.GetTitle()}, nil
}

func (f *fakeChatsClient) DeleteChat(context.Context, string, *chatv1.DeleteChatRequest) (*emptypb.Empty, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &emptypb.Empty{}, nil
}

func (f *fakeChatsClient) SaveUserMessage(_ context.Context, _ string, req *chatv1.SaveUserMessageRequest) (*chatv1.Message, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &chatv1.Message{Id: "msg-1", ChatId: req.GetChatId(), Role: chatv1.Role_ROLE_USER, Content: req.GetContent()}, nil
}

func (f *fakeChatsClient) SaveAnalysisMessage(_ context.Context, _ string, req *chatv1.SaveAnalysisMessageRequest) (*chatv1.Message, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &chatv1.Message{Id: "msg-2", ChatId: req.GetChatId()}, nil
}

func (f *fakeChatsClient) GetChatHistory(_ context.Context, _ string, req *chatv1.GetChatHistoryRequest) (*chatv1.GetChatHistoryResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &chatv1.GetChatHistoryResponse{Messages: []*chatv1.Message{{Id: "msg-1", ChatId: req.GetChatId()}}, NextCursor: "cursor-2"}, nil
}

func newClient(t *testing.T) chatsconnect.ChatServiceClient {
	t.Helper()
	return newClientWith(t, &fakeChatsClient{})
}

func newClientWith(t *testing.T, fake *fakeChatsClient) chatsconnect.ChatServiceClient {
	t.Helper()
	handler := chathandlers.NewChat(chathandlers.Dependencies{Chats: chatsservice.NewService(chatsservice.Dependencies{Client: fake})})
	interceptors := connect.WithInterceptors(
		auth.NewAPIKeyInterceptor(testAPIKey, observability.NullTelemetry{}),
		auth.NewUserAuthInterceptor(fakeSessions{}, observability.NullTelemetry{}),
	)
	path, h := chatsconnect.NewChatServiceHandler(handler, interceptors)
	mux := http.NewServeMux()
	mux.Handle(path, h)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return chatsconnect.NewChatServiceClient(srv.Client(), srv.URL)
}

func createRequest(apiKey string, sessionID uuid.UUID) *connect.Request[chatv1.CreateChatRequest] {
	req := connect.NewRequest(&chatv1.CreateChatRequest{InitialMessage: "hello"})
	if apiKey != "" {
		req.Header().Set("x-api-key", apiKey)
	}
	if sessionID != uuid.Nil {
		req.Header().Set("X-Session-Id", sessionID.String())
	}
	return req
}

func TestChatHandlerRequiresAuthAndPreservesDownstreamCodes(t *testing.T) {
	client := newClient(t)
	ctx := context.Background()

	resp, err := client.CreateChat(ctx, createRequest(testAPIKey, testSessionID))
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if resp.Msg.GetId() != "chat-1" {
		t.Fatalf("unexpected chat: %+v", resp.Msg)
	}

	if _, err := client.CreateChat(ctx, createRequest(testAPIKey, uuid.Nil)); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("missing session error = %v, want unauthenticated", err)
	}
	if _, err := client.CreateChat(ctx, createRequest("wrong-key-0123456789", testSessionID)); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("wrong api key error = %v, want unauthenticated", err)
	}

	getReq := connect.NewRequest(&chatv1.GetChatRequest{ChatId: "chat-1"})
	getReq.Header().Set("x-api-key", testAPIKey)
	getReq.Header().Set("X-Session-Id", testSessionID.String())
	if _, err := client.GetChat(ctx, getReq); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("GetChat error = %v, want not_found preserved", err)
	}
}

func authed[T any](req *connect.Request[T]) *connect.Request[T] {
	req.Header().Set("x-api-key", testAPIKey)
	req.Header().Set("X-Session-Id", testSessionID.String())
	return req
}

func TestChatHandlerRemainingRPCs(t *testing.T) {
	client := newClient(t)
	ctx := context.Background()

	listResp, err := client.ListChats(ctx, authed(connect.NewRequest(&chatv1.ListChatsRequest{})))
	if err != nil || len(listResp.Msg.GetChats()) != 1 {
		t.Fatalf("ListChats = (%+v, %v)", listResp.Msg, err)
	}

	renameResp, err := client.RenameChat(ctx, authed(connect.NewRequest(&chatv1.RenameChatRequest{ChatId: "chat-1", Title: "renamed"})))
	if err != nil || renameResp.Msg.GetTitle() != "renamed" {
		t.Fatalf("RenameChat = (%+v, %v)", renameResp.Msg, err)
	}

	if _, err := client.DeleteChat(ctx, authed(connect.NewRequest(&chatv1.DeleteChatRequest{ChatId: "chat-1"}))); err != nil {
		t.Fatalf("DeleteChat: %v", err)
	}

	saveResp, err := client.SaveUserMessage(ctx, authed(connect.NewRequest(&chatv1.SaveUserMessageRequest{ChatId: "chat-1", Content: "hi"})))
	if err != nil || saveResp.Msg.GetContent() != "hi" {
		t.Fatalf("SaveUserMessage = (%+v, %v)", saveResp.Msg, err)
	}

	analysis := connect.NewRequest(&chatv1.SaveAnalysisMessageRequest{
		ChatId: "chat-1", State: chatv1.AnalysisState_ANALYSIS_STATE_COMPLETED, Model: chatv1.Model_MODEL_SPARK,
		SourceMessageId: "msg-1",
	})
	analysisResp, err := client.SaveAnalysisMessage(ctx, authed(analysis))
	if err != nil || analysisResp.Msg.GetId() != "msg-2" {
		t.Fatalf("SaveAnalysisMessage = (%+v, %v)", analysisResp.Msg, err)
	}

	historyResp, err := client.GetChatHistory(ctx, authed(connect.NewRequest(&chatv1.GetChatHistoryRequest{ChatId: "chat-1"})))
	if err != nil || historyResp.Msg.GetNextCursor() != "cursor-2" {
		t.Fatalf("GetChatHistory = (%+v, %v)", historyResp.Msg, err)
	}
}

func TestChatHandlerListChatsCursorPropagation(t *testing.T) {
	fake := &fakeChatsClient{nextCursor: "next-cursor-xyz"}
	client := newClientWith(t, fake)
	ctx := context.Background()

	resp, err := client.ListChats(ctx, authed(connect.NewRequest(&chatv1.ListChatsRequest{Limit: 7, Cursor: "cursor-abc"})))
	if err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	if got := fake.recordedListReq(); got.GetLimit() != 7 || got.GetCursor() != "cursor-abc" {
		t.Fatalf("downstream ListChatsRequest = (%d, %q), want (7, %q)", got.GetLimit(), got.GetCursor(), "cursor-abc")
	}
	if resp.Msg.GetNextCursor() != "next-cursor-xyz" {
		t.Fatalf("ListChats next_cursor = %q, want %q", resp.Msg.GetNextCursor(), "next-cursor-xyz")
	}
}

func TestChatHandlerDirectGuards(t *testing.T) {
	ctx := context.Background()
	handler := chathandlers.NewChat(chathandlers.Dependencies{Chats: chatsservice.NewService(chatsservice.Dependencies{Client: &fakeChatsClient{}})})
	req := connect.NewRequest(&chatv1.ListChatsRequest{})
	if _, err := handler.ListChats(ctx, req); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("no-session ListChats error = %v, want unauthenticated", err)
	}

	nilHandler := chathandlers.NewChat(chathandlers.Dependencies{Chats: nil})
	if _, err := nilHandler.CreateChat(ctx, connect.NewRequest(&chatv1.CreateChatRequest{})); connect.CodeOf(err) != connect.CodeUnimplemented {
		t.Fatalf("nil-service CreateChat error = %v, want unimplemented", err)
	}
}

func TestChatHandlerDownstreamErrorsPreserved(t *testing.T) {
	downstream := connect.NewError(connect.CodeNotFound, errors.New("chat not found"))
	client := newClientWith(t, &fakeChatsClient{err: downstream})
	ctx := context.Background()

	calls := []func() error{
		func() error {
			_, err := client.CreateChat(ctx, authed(connect.NewRequest(&chatv1.CreateChatRequest{})))
			return err
		},
		func() error {
			_, err := client.GetChat(ctx, authed(connect.NewRequest(&chatv1.GetChatRequest{ChatId: "c1"})))
			return err
		},
		func() error {
			_, err := client.ListChats(ctx, authed(connect.NewRequest(&chatv1.ListChatsRequest{})))
			return err
		},
		func() error {
			_, err := client.RenameChat(ctx, authed(connect.NewRequest(&chatv1.RenameChatRequest{ChatId: "c1"})))
			return err
		},
		func() error {
			_, err := client.DeleteChat(ctx, authed(connect.NewRequest(&chatv1.DeleteChatRequest{ChatId: "c1"})))
			return err
		},
		func() error {
			_, err := client.SaveUserMessage(ctx, authed(connect.NewRequest(&chatv1.SaveUserMessageRequest{ChatId: "c1"})))
			return err
		},
		func() error {
			_, err := client.SaveAnalysisMessage(ctx, authed(connect.NewRequest(&chatv1.SaveAnalysisMessageRequest{ChatId: "c1"})))
			return err
		},
		func() error {
			_, err := client.GetChatHistory(ctx, authed(connect.NewRequest(&chatv1.GetChatHistoryRequest{ChatId: "c1"})))
			return err
		},
	}
	for i, call := range calls {
		if err := call(); connect.CodeOf(err) != connect.CodeNotFound {
			t.Fatalf("call %d error = %v, want not_found preserved", i, err)
		}
	}
}

func TestChatHandlerDirectUnauthenticatedBranches(t *testing.T) {
	handler := chathandlers.NewChat(chathandlers.Dependencies{Chats: chatsservice.NewService(chatsservice.Dependencies{Client: &fakeChatsClient{}})})
	ctx := context.Background()

	if _, err := handler.GetChat(ctx, connect.NewRequest(&chatv1.GetChatRequest{ChatId: "c1"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("GetChat error = %v, want unauthenticated", err)
	}
	if _, err := handler.RenameChat(ctx, connect.NewRequest(&chatv1.RenameChatRequest{ChatId: "c1", Title: "x"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("RenameChat error = %v, want unauthenticated", err)
	}
	if _, err := handler.DeleteChat(ctx, connect.NewRequest(&chatv1.DeleteChatRequest{ChatId: "c1"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("DeleteChat error = %v, want unauthenticated", err)
	}
	if _, err := handler.SaveUserMessage(ctx, connect.NewRequest(&chatv1.SaveUserMessageRequest{ChatId: "c1"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("SaveUserMessage error = %v, want unauthenticated", err)
	}
	if _, err := handler.SaveAnalysisMessage(ctx, connect.NewRequest(&chatv1.SaveAnalysisMessageRequest{ChatId: "c1"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("SaveAnalysisMessage error = %v, want unauthenticated", err)
	}
	if _, err := handler.GetChatHistory(ctx, connect.NewRequest(&chatv1.GetChatHistoryRequest{ChatId: "c1"})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("GetChatHistory error = %v, want unauthenticated", err)
	}
}
