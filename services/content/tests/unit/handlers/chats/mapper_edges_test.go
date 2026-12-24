package handlers_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	chathandler "github.com/kunalPisolkar24/topos/services/content/internal/handlers/chats"
	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	chatsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
	chatv1 "github.com/kunalPisolkar24/topos/services/content/proto/chats"
	"github.com/kunalPisolkar24/topos/services/content/tests/support"
)

func TestEveryRPCRejectsAMissingOwner(t *testing.T) {
	handler := chathandler.New(testsupport.StubService{})
	ctx := context.Background()

	calls := map[string]func() error{
		"CreateChat": func() error {
			_, err := handler.CreateChat(ctx, connect.NewRequest(&chatv1.CreateChatRequest{}))
			return err
		},
		"GetChat": func() error {
			_, err := handler.GetChat(ctx, connect.NewRequest(&chatv1.GetChatRequest{}))
			return err
		},
		"ListChats": func() error {
			_, err := handler.ListChats(ctx, connect.NewRequest(&chatv1.ListChatsRequest{}))
			return err
		},
		"RenameChat": func() error {
			_, err := handler.RenameChat(ctx, connect.NewRequest(&chatv1.RenameChatRequest{}))
			return err
		},
		"DeleteChat": func() error {
			_, err := handler.DeleteChat(ctx, connect.NewRequest(&chatv1.DeleteChatRequest{}))
			return err
		},
		"SaveUserMessage": func() error {
			_, err := handler.SaveUserMessage(ctx, connect.NewRequest(&chatv1.SaveUserMessageRequest{}))
			return err
		},
		"SaveAssistantMessage": func() error {
			_, err := handler.SaveAssistantMessage(ctx, connect.NewRequest(&chatv1.SaveAssistantMessageRequest{}))
			return err
		},
		"GetChatHistory": func() error {
			_, err := handler.GetChatHistory(ctx, connect.NewRequest(&chatv1.GetChatHistoryRequest{}))
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(); connect.CodeOf(err) != connect.CodeUnauthenticated {
				t.Fatalf("code = %v, want %v (err %v)", connect.CodeOf(err), connect.CodeUnauthenticated, err)
			}
		})
	}
}

func TestEveryRPCSurfacesAServiceFailure(t *testing.T) {
	handler := chathandler.New(testsupport.StubService{
		CreateChatFunc: func(context.Context, string, string) (chatmodels.Chat, error) {
			return chatmodels.Chat{}, models.ErrUnavailable
		},
		GetChatFunc: func(context.Context, string, string) (chatmodels.Chat, []chatmodels.Message, string, error) {
			return chatmodels.Chat{}, nil, "", models.ErrUnavailable
		},
		ListChatsFunc: func(context.Context, string, string, int) (chatmodels.ChatListPage, error) {
			return chatmodels.ChatListPage{}, models.ErrUnavailable
		},
		RenameChatFunc: func(context.Context, string, string, string) (chatmodels.ChatSummary, error) {
			return chatmodels.ChatSummary{}, models.ErrUnavailable
		},
		DeleteChatFunc: func(context.Context, string, string) error {
			return models.ErrUnavailable
		},
		SaveUserMessageFunc: func(context.Context, chatsvc.SaveUserMessageInput) (chatmodels.Message, error) {
			return chatmodels.Message{}, models.ErrUnavailable
		},
		SaveAssistantMessageFunc: func(context.Context, chatsvc.SaveAssistantMessageInput) (chatmodels.Message, error) {
			return chatmodels.Message{}, models.ErrUnavailable
		},
		GetChatHistoryFunc: func(context.Context, chatsvc.GetChatHistoryInput) ([]chatmodels.Message, string, error) {
			return nil, "", models.ErrUnavailable
		},
	})
	ctx := ownerContext(t, testAPIKey, "owner-1")

	calls := map[string]func() error{
		"CreateChat": func() error {
			_, err := handler.CreateChat(ctx, connect.NewRequest(&chatv1.CreateChatRequest{}))
			return err
		},
		"GetChat": func() error {
			_, err := handler.GetChat(ctx, connect.NewRequest(&chatv1.GetChatRequest{}))
			return err
		},
		"ListChats": func() error {
			_, err := handler.ListChats(ctx, connect.NewRequest(&chatv1.ListChatsRequest{}))
			return err
		},
		"RenameChat": func() error {
			_, err := handler.RenameChat(ctx, connect.NewRequest(&chatv1.RenameChatRequest{}))
			return err
		},
		"DeleteChat": func() error {
			_, err := handler.DeleteChat(ctx, connect.NewRequest(&chatv1.DeleteChatRequest{}))
			return err
		},
		"SaveUserMessage": func() error {
			_, err := handler.SaveUserMessage(ctx, connect.NewRequest(&chatv1.SaveUserMessageRequest{}))
			return err
		},
		"SaveAssistantMessage": func() error {
			_, err := handler.SaveAssistantMessage(ctx, connect.NewRequest(&chatv1.SaveAssistantMessageRequest{}))
			return err
		},
		"GetChatHistory": func() error {
			_, err := handler.GetChatHistory(ctx, connect.NewRequest(&chatv1.GetChatHistoryRequest{}))
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(); connect.CodeOf(err) != connect.CodeUnavailable {
				t.Fatalf("code = %v, want %v (err %v)", connect.CodeOf(err), connect.CodeUnavailable, err)
			}
		})
	}
}

func TestMapperFallsBackForAnUnknownRole(t *testing.T) {
	service := testsupport.StubService{
		SaveAssistantMessageFunc: func(_ context.Context, in chatsvc.SaveAssistantMessageInput) (chatmodels.Message, error) {
			return chatmodels.Message{
				ID: in.MessageID, ChatID: in.ChatID, Role: chatmodels.Role("unknown"), CreatedAt: time.Time{},
			}, nil
		},
	}
	handler := chathandler.New(service)

	resp, err := handler.SaveAssistantMessage(ownerContext(t, testAPIKey, "owner-1"),
		connect.NewRequest(&chatv1.SaveAssistantMessageRequest{ChatId: "chat-1", MessageId: "a1", Content: "answer"}))
	if err != nil {
		t.Fatalf("SaveAssistantMessage: %v", err)
	}
	if resp.Msg.Role != chatv1.Role_ROLE_UNSPECIFIED {
		t.Errorf("role = %v, want the unspecified fallback", resp.Msg.Role)
	}
}

func TestSaveAssistantMessageMapsAnExplicitTimestamp(t *testing.T) {
	createdAt := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	var captured time.Time
	service := testsupport.StubService{
		SaveAssistantMessageFunc: func(_ context.Context, in chatsvc.SaveAssistantMessageInput) (chatmodels.Message, error) {
			captured = in.CreatedAt
			return chatmodels.Message{}, nil
		},
	}
	handler := chathandler.New(service)

	_, err := handler.SaveAssistantMessage(ownerContext(t, testAPIKey, "owner-1"),
		connect.NewRequest(&chatv1.SaveAssistantMessageRequest{CreatedAt: timestamppb.New(createdAt)}))
	if err != nil {
		t.Fatalf("SaveAssistantMessage: %v", err)
	}
	if !captured.Equal(createdAt) {
		t.Errorf("createdAt = %v, want %v", captured, createdAt)
	}
}

func TestSaveAssistantMessageUsesZeroTimeForAnAbsentTimestamp(t *testing.T) {
	var createdAt time.Time
	service := testsupport.StubService{
		SaveAssistantMessageFunc: func(_ context.Context, in chatsvc.SaveAssistantMessageInput) (chatmodels.Message, error) {
			createdAt = in.CreatedAt
			return chatmodels.Message{}, nil
		},
	}
	handler := chathandler.New(service)

	if _, err := handler.SaveAssistantMessage(ownerContext(t, testAPIKey, "owner-1"), connect.NewRequest(&chatv1.SaveAssistantMessageRequest{})); err != nil {
		t.Fatalf("SaveAssistantMessage: %v", err)
	}
	if !createdAt.IsZero() {
		t.Errorf("createdAt = %v, want the zero time for an absent timestamp", createdAt)
	}
}
