package chats_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/emptypb"

	chatsservice "github.com/kunalPisolkar24/detectAI/services/users/internal/services/chats"
	chatv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/chats"
)

type fakeClient struct {
	calls []string
}

func (f *fakeClient) record(method, userID string) {
	f.calls = append(f.calls, method+":"+userID)
}

func (f *fakeClient) CreateChat(_ context.Context, userID string, _ *chatv1.CreateChatRequest) (*chatv1.Chat, error) {
	f.record("CreateChat", userID)
	return &chatv1.Chat{Id: "c1"}, nil
}

func (f *fakeClient) GetChat(_ context.Context, userID string, _ *chatv1.GetChatRequest) (*chatv1.Chat, error) {
	f.record("GetChat", userID)
	return &chatv1.Chat{Id: "c1"}, nil
}

func (f *fakeClient) ListChats(_ context.Context, userID string, _ *chatv1.ListChatsRequest) (*chatv1.ListChatsResponse, error) {
	f.record("ListChats", userID)
	return &chatv1.ListChatsResponse{}, nil
}

func (f *fakeClient) RenameChat(_ context.Context, userID string, req *chatv1.RenameChatRequest) (*chatv1.ChatSummary, error) {
	f.record("RenameChat", userID)
	return &chatv1.ChatSummary{Id: req.GetChatId(), Title: req.GetTitle()}, nil
}

func (f *fakeClient) DeleteChat(_ context.Context, userID string, _ *chatv1.DeleteChatRequest) (*emptypb.Empty, error) {
	f.record("DeleteChat", userID)
	return &emptypb.Empty{}, nil
}

func (f *fakeClient) SaveUserMessage(_ context.Context, userID string, _ *chatv1.SaveUserMessageRequest) (*chatv1.Message, error) {
	f.record("SaveUserMessage", userID)
	return &chatv1.Message{Id: "m1"}, nil
}

func (f *fakeClient) SaveAnalysisMessage(_ context.Context, userID string, _ *chatv1.SaveAnalysisMessageRequest) (*chatv1.Message, error) {
	f.record("SaveAnalysisMessage", userID)
	return &chatv1.Message{Id: "m2"}, nil
}

func (f *fakeClient) GetChatHistory(_ context.Context, userID string, _ *chatv1.GetChatHistoryRequest) (*chatv1.GetChatHistoryResponse, error) {
	f.record("GetChatHistory", userID)
	return &chatv1.GetChatHistoryResponse{}, nil
}

func TestServiceDelegatesWithUserIDString(t *testing.T) {
	client := &fakeClient{}
	svc := chatsservice.NewService(chatsservice.Dependencies{Client: client})
	ctx := context.Background()
	userID := uuid.MustParse("11111111-1111-1111-1111-111111111111")

	if _, err := svc.CreateChat(ctx, userID, &chatv1.CreateChatRequest{}); err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if _, err := svc.GetChat(ctx, userID, &chatv1.GetChatRequest{}); err != nil {
		t.Fatalf("GetChat: %v", err)
	}
	if _, err := svc.ListChats(ctx, userID, &chatv1.ListChatsRequest{}); err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	renamed, err := svc.RenameChat(ctx, userID, &chatv1.RenameChatRequest{ChatId: "c1", Title: "t"})
	if err != nil || renamed.GetTitle() != "t" {
		t.Fatalf("RenameChat = (%+v, %v)", renamed, err)
	}
	if _, err := svc.DeleteChat(ctx, userID, &chatv1.DeleteChatRequest{}); err != nil {
		t.Fatalf("DeleteChat: %v", err)
	}
	if _, err := svc.SaveUserMessage(ctx, userID, &chatv1.SaveUserMessageRequest{}); err != nil {
		t.Fatalf("SaveUserMessage: %v", err)
	}
	if _, err := svc.SaveAnalysisMessage(ctx, userID, &chatv1.SaveAnalysisMessageRequest{}); err != nil {
		t.Fatalf("SaveAnalysisMessage: %v", err)
	}
	if _, err := svc.GetChatHistory(ctx, userID, &chatv1.GetChatHistoryRequest{}); err != nil {
		t.Fatalf("GetChatHistory: %v", err)
	}

	want := []string{
		"CreateChat:" + userID.String(),
		"GetChat:" + userID.String(),
		"ListChats:" + userID.String(),
		"RenameChat:" + userID.String(),
		"DeleteChat:" + userID.String(),
		"SaveUserMessage:" + userID.String(),
		"SaveAnalysisMessage:" + userID.String(),
		"GetChatHistory:" + userID.String(),
	}
	if len(client.calls) != len(want) {
		t.Fatalf("calls = %v, want %v", client.calls, want)
	}
	for i := range want {
		if client.calls[i] != want[i] {
			t.Fatalf("calls[%d] = %q, want %q", i, client.calls[i], want[i])
		}
	}
}
