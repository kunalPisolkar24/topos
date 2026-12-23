package chats_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
	"google.golang.org/protobuf/types/known/emptypb"

	chatsclient "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/chats"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	chatv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/chats"
	"github.com/kunalPisolkar24/detectAI/services/users/proto/chats/chatv1connect"
)

type fakeChats struct {
	apiKey string
	userID string
}

var _ chatv1connect.ChatServiceHandler = (*fakeChats)(nil)

func (f *fakeChats) capture(req interface{ Header() http.Header }) {
	f.apiKey = req.Header().Get("x-api-key")
	f.userID = req.Header().Get("x-user-id")
}

func (f *fakeChats) CreateChat(_ context.Context, req *connect.Request[chatv1.CreateChatRequest]) (*connect.Response[chatv1.Chat], error) {
	f.capture(req)
	return connect.NewResponse(&chatv1.Chat{Id: "chat-1", Title: req.Msg.GetInitialMessage()}), nil
}

func (f *fakeChats) GetChat(_ context.Context, req *connect.Request[chatv1.GetChatRequest]) (*connect.Response[chatv1.Chat], error) {
	f.capture(req)
	return nil, connect.NewError(connect.CodeNotFound, errors.New("chat not found"))
}

func (f *fakeChats) ListChats(_ context.Context, req *connect.Request[chatv1.ListChatsRequest]) (*connect.Response[chatv1.ListChatsResponse], error) {
	f.capture(req)
	return connect.NewResponse(&chatv1.ListChatsResponse{Chats: []*chatv1.ChatSummary{{Id: "chat-1"}}}), nil
}

func (f *fakeChats) RenameChat(_ context.Context, req *connect.Request[chatv1.RenameChatRequest]) (*connect.Response[chatv1.ChatSummary], error) {
	f.capture(req)
	return connect.NewResponse(&chatv1.ChatSummary{Id: req.Msg.GetChatId(), Title: req.Msg.GetTitle()}), nil
}

func (f *fakeChats) DeleteChat(_ context.Context, req *connect.Request[chatv1.DeleteChatRequest]) (*connect.Response[emptypb.Empty], error) {
	f.capture(req)
	return connect.NewResponse(&emptypb.Empty{}), nil
}

func (f *fakeChats) SaveUserMessage(_ context.Context, req *connect.Request[chatv1.SaveUserMessageRequest]) (*connect.Response[chatv1.Message], error) {
	f.capture(req)
	return connect.NewResponse(&chatv1.Message{Id: "msg-1", ChatId: req.Msg.GetChatId(), Content: req.Msg.GetContent()}), nil
}

func (f *fakeChats) SaveAnalysisMessage(_ context.Context, req *connect.Request[chatv1.SaveAnalysisMessageRequest]) (*connect.Response[chatv1.Message], error) {
	f.capture(req)
	return connect.NewResponse(&chatv1.Message{Id: "msg-2", ChatId: req.Msg.GetChatId()}), nil
}

func (f *fakeChats) GetChatHistory(_ context.Context, req *connect.Request[chatv1.GetChatHistoryRequest]) (*connect.Response[chatv1.GetChatHistoryResponse], error) {
	f.capture(req)
	return connect.NewResponse(&chatv1.GetChatHistoryResponse{Messages: []*chatv1.Message{{Id: "msg-1", ChatId: req.Msg.GetChatId()}}}), nil
}

func newFakeServer(t *testing.T, fake *fakeChats) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	path, handler := chatv1connect.NewChatServiceHandler(fake)
	mux.Handle(path, handler)
	srv := httptest.NewUnstartedServer(h2c.NewHandler(mux, &http2.Server{}))
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}

type downstreamCall struct {
	service, procedure, code string
}

type recordingTelemetry struct {
	observability.NullTelemetry
	downstream []downstreamCall
}

func (r *recordingTelemetry) RecordDownstream(service, procedure, code string, _ time.Duration) {
	r.downstream = append(r.downstream, downstreamCall{service: service, procedure: procedure, code: code})
}

func TestClientSendsCredentialsAndPreservesCodes(t *testing.T) {
	fake := &fakeChats{}
	srv := newFakeServer(t, fake)
	recorder := &recordingTelemetry{}

	client, err := chatsclient.New(srv.URL, "chats-secret-key-16", 5*time.Second, recorder)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := context.Background()

	chat, err := client.CreateChat(ctx, "user-42", &chatv1.CreateChatRequest{InitialMessage: "hi"})
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if chat.GetId() != "chat-1" || chat.GetTitle() != "hi" {
		t.Fatalf("unexpected chat: %+v", chat)
	}
	if fake.apiKey != "chats-secret-key-16" || fake.userID != "user-42" {
		t.Fatalf("headers apiKey=%q userID=%q", fake.apiKey, fake.userID)
	}

	if _, err := client.GetChat(ctx, "user-42", &chatv1.GetChatRequest{ChatId: "missing"}); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("GetChat error = %v, want not_found", err)
	}

	wantDownstream := []downstreamCall{
		{service: "chats", procedure: "CreateChat", code: "ok"},
		{service: "chats", procedure: "GetChat", code: "not_found"},
	}
	if len(recorder.downstream) != len(wantDownstream) {
		t.Fatalf("downstream calls = %+v, want %+v", recorder.downstream, wantDownstream)
	}
	for i := range wantDownstream {
		if recorder.downstream[i] != wantDownstream[i] {
			t.Fatalf("downstream[%d] = %+v, want %+v", i, recorder.downstream[i], wantDownstream[i])
		}
	}
}

func TestNullClientUnavailable(t *testing.T) {
	var client chatsclient.Client = chatsclient.Null{}
	ctx := context.Background()
	calls := []struct {
		name string
		call func() error
	}{
		{"CreateChat", func() error { _, err := client.CreateChat(ctx, "user-42", &chatv1.CreateChatRequest{}); return err }},
		{"GetChat", func() error { _, err := client.GetChat(ctx, "user-42", &chatv1.GetChatRequest{}); return err }},
		{"ListChats", func() error { _, err := client.ListChats(ctx, "user-42", &chatv1.ListChatsRequest{}); return err }},
		{"RenameChat", func() error { _, err := client.RenameChat(ctx, "user-42", &chatv1.RenameChatRequest{}); return err }},
		{"DeleteChat", func() error { _, err := client.DeleteChat(ctx, "user-42", &chatv1.DeleteChatRequest{}); return err }},
		{"SaveUserMessage", func() error {
			_, err := client.SaveUserMessage(ctx, "user-42", &chatv1.SaveUserMessageRequest{})
			return err
		}},
		{"SaveAnalysisMessage", func() error {
			_, err := client.SaveAnalysisMessage(ctx, "user-42", &chatv1.SaveAnalysisMessageRequest{})
			return err
		}},
		{"GetChatHistory", func() error {
			_, err := client.GetChatHistory(ctx, "user-42", &chatv1.GetChatHistoryRequest{})
			return err
		}},
	}
	for _, tc := range calls {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); connect.CodeOf(err) != connect.CodeUnavailable {
				t.Fatalf("Null.%s error = %v, want unavailable", tc.name, err)
			}
		})
	}
}

func TestClientRemainingMethods(t *testing.T) {
	fake := &fakeChats{}
	srv := newFakeServer(t, fake)
	client, err := chatsclient.New(srv.URL, "chats-secret-key-16", 5*time.Second, observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := context.Background()
	userID := "user-42"

	list, err := client.ListChats(ctx, userID, &chatv1.ListChatsRequest{})
	if err != nil || len(list.GetChats()) != 1 {
		t.Fatalf("ListChats = (%+v, %v)", list, err)
	}
	renamed, err := client.RenameChat(ctx, userID, &chatv1.RenameChatRequest{ChatId: "chat-1", Title: "new"})
	if err != nil || renamed.GetTitle() != "new" {
		t.Fatalf("RenameChat = (%+v, %v)", renamed, err)
	}
	if _, err := client.DeleteChat(ctx, userID, &chatv1.DeleteChatRequest{ChatId: "chat-1"}); err != nil {
		t.Fatalf("DeleteChat: %v", err)
	}
	msg, err := client.SaveUserMessage(ctx, userID, &chatv1.SaveUserMessageRequest{ChatId: "chat-1", Content: "hi"})
	if err != nil || msg.GetContent() != "hi" {
		t.Fatalf("SaveUserMessage = (%+v, %v)", msg, err)
	}
	analysis, err := client.SaveAnalysisMessage(ctx, userID, &chatv1.SaveAnalysisMessageRequest{ChatId: "chat-1"})
	if err != nil || analysis.GetId() != "msg-2" {
		t.Fatalf("SaveAnalysisMessage = (%+v, %v)", analysis, err)
	}
	history, err := client.GetChatHistory(ctx, userID, &chatv1.GetChatHistoryRequest{ChatId: "chat-1"})
	if err != nil || len(history.GetMessages()) != 1 {
		t.Fatalf("GetChatHistory = (%+v, %v)", history, err)
	}
	if fake.apiKey != "chats-secret-key-16" || fake.userID != userID {
		t.Fatalf("last headers apiKey=%q userID=%q, want credential pair", fake.apiKey, fake.userID)
	}
}

func TestClientZeroTimeoutSkipsDeadline(t *testing.T) {
	fake := &fakeChats{}
	srv := newFakeServer(t, fake)
	client, err := chatsclient.New(srv.URL, "chats-secret-key-16", 0, observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := client.CreateChat(context.Background(), "user-42", &chatv1.CreateChatRequest{InitialMessage: "hi"}); err != nil {
		t.Fatalf("CreateChat with zero timeout: %v", err)
	}
}
