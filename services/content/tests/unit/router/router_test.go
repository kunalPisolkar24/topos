package router_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"
	"connectrpc.com/grpchealth"
	"connectrpc.com/grpcreflect"
	"go.uber.org/zap"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"

	ratelimit "github.com/kunalPisolkar24/detectAI/services/chats/internal/handlers/interceptors/ratelimit"
	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/db"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/router"
	"github.com/kunalPisolkar24/detectAI/services/chats/proto/chats"
	chatv1connect "github.com/kunalPisolkar24/detectAI/services/chats/proto/chats/chatv1connect"
	"github.com/kunalPisolkar24/detectAI/services/chats/tests/support"
)

const testAPIKey = "key-0123456789abcdef79"

func newServer(t *testing.T, database db.Database, service testsupport.StubService) *httptest.Server {
	t.Helper()
	return newServerWithLimiter(t, database, service, testsupport.AllowAllLimiter{})
}

func newServerWithLimiter(t *testing.T, database db.Database, service testsupport.StubService, rateLimiter limiter.Limiter) *httptest.Server {
	t.Helper()
	return newServerWithLogger(t, database, service, rateLimiter, zap.NewNop())
}

func newServerWithLogger(t *testing.T, database db.Database, service testsupport.StubService, rateLimiter limiter.Limiter, logger *zap.Logger) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(router.New(router.Dependencies{Database: database, Service: service, APIKey: testAPIKey, RateLimiter: rateLimiter, Limits: ratelimit.Limits{Read: 600, Create: 10, Write: 60}, Logger: logger, Telemetry: observability.NullTelemetry{}}))
	t.Cleanup(srv.Close)
	return srv
}

// newH2CServer serves the router the way cmd/api does: HTTP/1.1 and
// unencrypted HTTP/2 on one listener. Reflection is a bidirectional stream, so
// it answers only over HTTP/2.
func newH2CServer(t *testing.T, database db.Database, service testsupport.StubService) *httptest.Server {
	t.Helper()
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)

	srv := httptest.NewUnstartedServer(router.New(router.Dependencies{Database: database, Service: service, APIKey: testAPIKey, RateLimiter: testsupport.AllowAllLimiter{}, Limits: ratelimit.Limits{Read: 600, Create: 10, Write: 60}, Logger: zap.NewNop(), Telemetry: observability.NullTelemetry{}}))
	srv.Config.Protocols = protocols
	srv.Start()
	t.Cleanup(srv.Close)
	return srv
}

func h2cClient() *http.Client {
	protocols := new(http.Protocols)
	protocols.SetUnencryptedHTTP2(true)
	return &http.Client{Transport: &http.Transport{Protocols: protocols}}
}

func TestChatServiceRejectsAnUnauthenticatedCall(t *testing.T) {
	srv := newServer(t, testsupport.FakeDatabase{}, testsupport.StubService{})

	client := chatv1connect.NewChatServiceClient(srv.Client(), srv.URL)

	_, err := client.GetChat(context.Background(), connect.NewRequest(&chatv1.GetChatRequest{ChatId: "chat-1"}))
	if connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("GetChat code = %v, want %v", connect.CodeOf(err), connect.CodeUnauthenticated)
	}
}

func TestChatServiceRejectsAWrongAPIKey(t *testing.T) {
	srv := newServer(t, testsupport.FakeDatabase{}, testsupport.StubService{})

	client := chatv1connect.NewChatServiceClient(srv.Client(), srv.URL)

	req := connect.NewRequest(&chatv1.GetChatRequest{ChatId: "chat-1"})
	req.Header().Set("x-api-key", "wrong-key-0123456789abcd")
	req.Header().Set("x-user-id", "owner-1")

	_, err := client.GetChat(context.Background(), req)
	if connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("GetChat code = %v, want %v", connect.CodeOf(err), connect.CodeUnauthenticated)
	}
}

func TestChatServiceResolvesTheOwnerFromTheHeader(t *testing.T) {
	var ownerID string
	service := testsupport.StubService{
		GetChatFunc: func(_ context.Context, owner string, chatID string) (chatmodels.Chat, []chatmodels.Message, string, error) {
			ownerID = owner
			return chatmodels.Chat{ID: chatID, UserID: owner, Title: "a title"}, nil, "", nil
		},
	}
	srv := newServer(t, testsupport.FakeDatabase{}, service)

	client := chatv1connect.NewChatServiceClient(srv.Client(), srv.URL)

	req := connect.NewRequest(&chatv1.GetChatRequest{ChatId: "chat-1"})
	req.Header().Set("x-api-key", testAPIKey)
	req.Header().Set("x-user-id", "owner-1")

	resp, err := client.GetChat(context.Background(), req)
	if err != nil {
		t.Fatalf("GetChat: %v", err)
	}
	if ownerID != "owner-1" {
		t.Errorf("owner = %q, want %q", ownerID, "owner-1")
	}
	if resp.Msg.Title != "a title" {
		t.Errorf("title = %q, want %q", resp.Msg.Title, "a title")
	}
}

func TestHealthAdvertisesChatService(t *testing.T) {
	srv := newServer(t, testsupport.FakeDatabase{}, testsupport.StubService{})

	client := grpchealth.NewClient(srv.Client(), srv.URL)

	resp, err := client.Check(context.Background(), &grpchealth.CheckRequest{Service: "chats.v1.ChatService"})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if resp.Status != grpchealth.StatusServing {
		t.Fatalf("health status = %v, want %v", resp.Status, grpchealth.StatusServing)
	}
}

func TestReflectionAdvertisesTheChatService(t *testing.T) {
	srv := newH2CServer(t, testsupport.FakeDatabase{}, testsupport.StubService{})

	client := grpcreflect.NewClient(h2cClient(), srv.URL)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream := client.NewStream(ctx)
	t.Cleanup(func() { _, _ = stream.Close() })

	serviceName := protoreflect.FullName(chatv1connect.ChatServiceName)
	names, err := stream.ListServices()
	if err != nil {
		t.Fatalf("ListServices: %v", err)
	}
	if !slices.Contains(names, serviceName) {
		t.Fatalf("reflected services = %v, want %q", names, serviceName)
	}

	files, err := stream.FileContainingSymbol(serviceName)
	if err != nil {
		t.Fatalf("FileContainingSymbol: %v", err)
	}
	if !carriesChatService(files) {
		t.Fatalf("reflected files = %v, want chats/chat_service.proto carrying ChatService", fileNames(files))
	}
}

func carriesChatService(files []*descriptorpb.FileDescriptorProto) bool {
	for _, file := range files {
		if file.GetName() != "chats/chat_service.proto" {
			continue
		}
		for _, service := range file.GetService() {
			if service.GetName() == "ChatService" {
				return true
			}
		}
	}
	return false
}

func fileNames(files []*descriptorpb.FileDescriptorProto) []string {
	names := make([]string, 0, len(files))
	for _, file := range files {
		names = append(names, file.GetName())
	}
	return names
}
