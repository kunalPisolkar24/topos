package handlers_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"

	chathandler "github.com/kunalPisolkar24/detectAI/services/chats/internal/handlers/chat"
	auth "github.com/kunalPisolkar24/detectAI/services/chats/internal/handlers/interceptors/auth"
	telemetry "github.com/kunalPisolkar24/detectAI/services/chats/internal/handlers/interceptors/telemetry"
	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability"
	chatv1 "github.com/kunalPisolkar24/detectAI/services/chats/proto/chats"
	chatv1connect "github.com/kunalPisolkar24/detectAI/services/chats/proto/chats/chatv1connect"
	"github.com/kunalPisolkar24/detectAI/services/chats/tests/support"
)

func telemetryServer(t *testing.T, service *chathandler.Handler, recorder *testsupport.RecordingTelemetry) (*httptest.Server, chatv1connect.ChatServiceClient) {
	t.Helper()
	path, handler := chatv1connect.NewChatServiceHandler(
		service,
		connect.WithInterceptors(
			telemetry.NewTelemetryInterceptor(recorder),
			auth.NewAuthInterceptor(testAPIKey),
		),
	)
	mux := httptest.NewServer(handler)
	t.Cleanup(mux.Close)
	if path != "/chats.v1.ChatService/" {
		t.Fatalf("the handler path = %q, want the ChatService prefix", path)
	}
	return mux, chatv1connect.NewChatServiceClient(mux.Client(), mux.URL)
}

func getChatRequest() *connect.Request[chatv1.GetChatRequest] {
	req := connect.NewRequest(&chatv1.GetChatRequest{ChatId: "chat-1"})
	req.Header().Set("x-user-id", "owner-1")
	req.Header().Set("x-api-key", testAPIKey)
	return req
}

func TestTheInterceptorRecordsTheProcedureAndTheAnswer(t *testing.T) {
	recorder := &testsupport.RecordingTelemetry{}
	_, client := telemetryServer(t, chathandler.New(testsupport.StubService{
		GetChatFunc: func(_ context.Context, ownerID, chatID string) (chatmodels.Chat, []chatmodels.Message, string, error) {
			return chatmodels.Chat{ID: chatID, UserID: ownerID}, nil, "", nil
		},
	}), recorder)

	if _, err := client.GetChat(context.Background(), getChatRequest()); err != nil {
		t.Fatalf("GetChat: %v", err)
	}

	tracked, statuses, codes, procedures := recorder.SnapshotRPC()
	if len(tracked) != 1 || tracked[0] != "/chats.v1.ChatService/GetChat" {
		t.Fatalf("tracked = %v, want the GetChat procedure", tracked)
	}
	if len(procedures) != 1 || procedures[0] != "/chats.v1.ChatService/GetChat" {
		t.Fatalf("recorded procedures = %v, want the GetChat procedure", procedures)
	}
	if len(codes) != 1 || codes[0] != observability.RPCStatusOK {
		t.Fatalf("recorded codes = %v, want the ok code", codes)
	}
	if len(statuses) != 1 || statuses[0] != observability.RPCStatusOK {
		t.Fatalf("span statuses = %v, want the ok status", statuses)
	}
}

func TestTheInterceptorRecordsTheFailingCode(t *testing.T) {
	recorder := &testsupport.RecordingTelemetry{}
	_, client := telemetryServer(t, chathandler.New(testsupport.StubService{
		GetChatFunc: func(context.Context, string, string) (chatmodels.Chat, []chatmodels.Message, string, error) {
			return chatmodels.Chat{}, nil, "", errors.New("boom")
		},
	}), recorder)

	if _, err := client.GetChat(context.Background(), getChatRequest()); err == nil {
		t.Fatal("GetChat answered without an error, want the stub's failure")
	}

	_, statuses, codes, _ := recorder.SnapshotRPC()
	if len(codes) != 1 {
		t.Fatalf("recorded codes = %v, want one code", codes)
	}
	if codes[0] == observability.RPCStatusOK {
		t.Error("the failing call recorded the ok code, want the failure's code")
	}
	if len(statuses) != 1 || statuses[0] != codes[0] {
		t.Errorf("span statuses = %v, want the recorded code %q", statuses, codes[0])
	}
}

// A panic must still close the span and count the call, or the crash is
// invisible to the telemetry.
func TestTheInterceptorRecordsAPanicAsAnInternalFailure(t *testing.T) {
	recorder := &testsupport.RecordingTelemetry{}
	server, client := telemetryServer(t, chathandler.New(testsupport.StubService{
		GetChatFunc: func(context.Context, string, string) (chatmodels.Chat, []chatmodels.Message, string, error) {
			panic("boom")
		},
	}), recorder)

	if _, err := client.GetChat(context.Background(), getChatRequest()); err == nil {
		t.Fatal("GetChat answered without an error, want the panic to fail the call")
	}
	// Closing waits for the outstanding request, so the recorder is settled.
	server.Close()

	_, statuses, codes, _ := recorder.SnapshotRPC()
	if len(codes) != 1 || codes[0] != observability.RPCStatusInternal {
		t.Fatalf("recorded codes = %v, want one internal code", codes)
	}
	if len(statuses) != 1 || statuses[0] != observability.RPCStatusInternal {
		t.Fatalf("span statuses = %v, want the internal status", statuses)
	}
}
