package handlers_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"connectrpc.com/connect"

	chathandler "github.com/kunalPisolkar24/topos/services/content/internal/handlers/chats"
	auth "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/auth"
	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	chatsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
	chatv1 "github.com/kunalPisolkar24/topos/services/content/proto/chats"
	"github.com/kunalPisolkar24/topos/services/content/tests/support"
)

const testAPIKey = "key-0123456789abcdef79"

func ownerContext(t *testing.T, apiKey, ownerID string) context.Context {
	t.Helper()
	req := connect.NewRequest(&chatv1.GetChatRequest{})
	req.Header().Set("x-api-key", apiKey)
	req.Header().Set("x-user-id", ownerID)

	var resolved context.Context
	interceptor := auth.NewAuthInterceptor(apiKey, nil)
	if _, err := interceptor(func(ctx context.Context, _ connect.AnyRequest) (connect.AnyResponse, error) {
		resolved = ctx
		return nil, nil
	})(context.Background(), req); err != nil {
		t.Fatalf("auth interceptor: %v", err)
	}
	return resolved
}

func TestGetChatReturnsTheMetaAndTheHeadPage(t *testing.T) {
	service := testsupport.StubService{
		GetChatFunc: func(_ context.Context, ownerID, chatID string) (chatmodels.Chat, []chatmodels.Message, string, error) {
			return chatmodels.Chat{ID: chatID, UserID: ownerID, Title: "a title"},
				[]chatmodels.Message{{ID: "m1", ChatID: chatID, Role: chatmodels.RoleUser, Content: "hello"}},
				"cursor-1",
				nil
		},
	}
	handler := chathandler.New(service)

	resp, err := handler.GetChat(ownerContext(t, testAPIKey, "owner-1"), connect.NewRequest(&chatv1.GetChatRequest{ChatId: "chat-1"}))
	if err != nil {
		t.Fatalf("GetChat: %v", err)
	}
	if resp.Msg.Id != "chat-1" || resp.Msg.Title != "a title" {
		t.Errorf("chat = %+v, want the id and title", resp.Msg)
	}
	if len(resp.Msg.Messages) != 1 || resp.Msg.Messages[0].Content != "hello" {
		t.Errorf("messages = %+v, want the head page", resp.Msg.Messages)
	}
	if resp.Msg.Messages[0].Role != chatv1.Role_ROLE_USER {
		t.Errorf("role = %v, want %v", resp.Msg.Messages[0].Role, chatv1.Role_ROLE_USER)
	}
	if resp.Msg.NextCursor != "cursor-1" {
		t.Errorf("next cursor = %q, want %q", resp.Msg.NextCursor, "cursor-1")
	}
}

func TestListChatsPassesTheCursorAndReturnsTheNextCursor(t *testing.T) {
	var ownerID, cursor string
	var limit int
	service := testsupport.StubService{
		ListChatsFunc: func(_ context.Context, gotOwner, gotCursor string, gotLimit int) (chatmodels.ChatListPage, error) {
			ownerID, cursor, limit = gotOwner, gotCursor, gotLimit
			return chatmodels.ChatListPage{
				Chats:      []chatmodels.ChatSummary{{ID: "c2", Title: "two"}},
				NextCursor: "next-1",
			}, nil
		},
	}
	handler := chathandler.New(service)

	resp, err := handler.ListChats(ownerContext(t, testAPIKey, "owner-1"), connect.NewRequest(&chatv1.ListChatsRequest{Limit: 2, Cursor: "cur-1"}))
	if err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	if ownerID != "owner-1" || cursor != "cur-1" || limit != 2 {
		t.Errorf("service got %q/%q/%d, want the owner, the request cursor and the request limit", ownerID, cursor, limit)
	}
	if len(resp.Msg.Chats) != 1 || resp.Msg.Chats[0].Id != "c2" {
		t.Errorf("chats = %+v, want the returned page", resp.Msg.Chats)
	}
	if resp.Msg.NextCursor != "next-1" {
		t.Errorf("next cursor = %q, want %q", resp.Msg.NextCursor, "next-1")
	}
}

func TestSaveAssistantMessageMapsTheCitations(t *testing.T) {
	var capturedContent string
	var capturedCitations []string
	service := testsupport.StubService{
		SaveAssistantMessageFunc: func(_ context.Context, in chatsvc.SaveAssistantMessageInput) (chatmodels.Message, error) {
			capturedContent = in.Content
			capturedCitations = in.CitedPostIDs
			return chatmodels.Message{ID: in.MessageID, ChatID: in.ChatID, Role: chatmodels.RoleAssistant, Content: in.Content, CitedPostIDs: in.CitedPostIDs}, nil
		},
	}
	handler := chathandler.New(service)

	req := connect.NewRequest(&chatv1.SaveAssistantMessageRequest{
		ChatId:       "chat-1",
		MessageId:    "a1",
		Content:      "grounded answer",
		CitedPostIds: []string{"post-1", "post-2"},
	})

	resp, err := handler.SaveAssistantMessage(ownerContext(t, testAPIKey, "owner-1"), req)
	if err != nil {
		t.Fatalf("SaveAssistantMessage: %v", err)
	}
	if capturedContent != "grounded answer" {
		t.Errorf("content = %q, want the request content", capturedContent)
	}
	if len(capturedCitations) != 2 || capturedCitations[0] != "post-1" || capturedCitations[1] != "post-2" {
		t.Errorf("citations = %v, want the request citations", capturedCitations)
	}
	if len(resp.Msg.CitedPostIds) != 2 || resp.Msg.CitedPostIds[1] != "post-2" {
		t.Errorf("wire citations = %v, want the stored citations", resp.Msg.CitedPostIds)
	}
	if resp.Msg.Role != chatv1.Role_ROLE_ASSISTANT {
		t.Errorf("role = %v, want the assistant role", resp.Msg.Role)
	}
}

func TestSaveUserMessagePassesTheRequestThrough(t *testing.T) {
	var ownerID, chatID, messageID, content string
	service := testsupport.StubService{
		SaveUserMessageFunc: func(_ context.Context, in chatsvc.SaveUserMessageInput) (chatmodels.Message, error) {
			ownerID, chatID, messageID, content = in.OwnerID, in.ChatID, in.MessageID, in.Content
			return chatmodels.Message{ID: in.MessageID, ChatID: in.ChatID, Role: chatmodels.RoleUser, Content: in.Content}, nil
		},
	}
	handler := chathandler.New(service)

	req := connect.NewRequest(&chatv1.SaveUserMessageRequest{
		ChatId:    "chat-1",
		MessageId: "m1",
		Content:   "hello",
	})

	if _, err := handler.SaveUserMessage(ownerContext(t, testAPIKey, "owner-1"), req); err != nil {
		t.Fatalf("SaveUserMessage: %v", err)
	}
	if ownerID != "owner-1" || chatID != "chat-1" || messageID != "m1" || content != "hello" {
		t.Errorf("service got %q/%q/%q/%q, want the request and the resolved owner", ownerID, chatID, messageID, content)
	}
}

func TestTheServiceErrorsMapOntoConnectCodes(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		want connect.Code
	}{
		"a missing chat":        {err: models.ErrNotFound, want: connect.CodeNotFound},
		"a malformed cursor":    {err: models.ErrInvalidCursor, want: connect.CodeInvalidArgument},
		"a conflicting message": {err: models.ErrConflict, want: connect.CodeFailedPrecondition},
		"an unreachable source": {err: models.ErrUnavailable, want: connect.CodeUnavailable},
		"a validation failure":  {err: &chatmodels.ValidationError{Field: "title", Reason: "must not be empty"}, want: connect.CodeInvalidArgument},
		"an unexpected failure": {err: errors.New("something broke"), want: connect.CodeInternal},
	} {
		t.Run(name, func(t *testing.T) {
			service := testsupport.StubService{
				GetChatFunc: func(_ context.Context, _, _ string) (chatmodels.Chat, []chatmodels.Message, string, error) {
					return chatmodels.Chat{}, nil, "", tc.err
				},
			}
			handler := chathandler.New(service)

			_, err := handler.GetChat(ownerContext(t, testAPIKey, "owner-1"), connect.NewRequest(&chatv1.GetChatRequest{ChatId: "chat-1"}))
			if connect.CodeOf(err) != tc.want {
				t.Fatalf("code = %v, want %v (err %v)", connect.CodeOf(err), tc.want, err)
			}
		})
	}
}

func TestTheValidationFailureReachesTheClient(t *testing.T) {
	service := testsupport.StubService{
		RenameChatFunc: func(_ context.Context, _, _, _ string) (chatmodels.ChatSummary, error) {
			return chatmodels.ChatSummary{}, &chatmodels.ValidationError{Field: "title", Reason: "must not be empty"}
		},
	}
	handler := chathandler.New(service)

	_, err := handler.RenameChat(ownerContext(t, testAPIKey, "owner-1"), connect.NewRequest(&chatv1.RenameChatRequest{ChatId: "chat-1", Title: "  "}))
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("code = %v, want %v", connect.CodeOf(err), connect.CodeInvalidArgument)
	}
	if got := err.Error(); !strings.Contains(got, "title must not be empty") {
		t.Errorf("message = %q, want the validation reason", got)
	}
}

func TestTheHandlerRejectsACallWithoutAnOwner(t *testing.T) {
	called := false
	service := testsupport.StubService{
		GetChatFunc: func(_ context.Context, _, _ string) (chatmodels.Chat, []chatmodels.Message, string, error) {
			called = true
			return chatmodels.Chat{}, nil, "", nil
		},
	}
	handler := chathandler.New(service)

	_, err := handler.GetChat(context.Background(), connect.NewRequest(&chatv1.GetChatRequest{ChatId: "chat-1"}))
	if connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("code = %v, want %v", connect.CodeOf(err), connect.CodeUnauthenticated)
	}
	if called {
		t.Error("the service was called without an owner")
	}
}

func TestTheAuthRejectsAMissingOrWrongAPIKey(t *testing.T) {
	messages := map[string]string{}
	for name, key := range map[string]string{
		"a missing key": "",
		"a wrong key":   "wrong-key-0123456789abcd",
	} {
		t.Run(name, func(t *testing.T) {
			req := connect.NewRequest(&chatv1.GetChatRequest{ChatId: "chat-1"})
			req.Header().Set("x-api-key", key)
			req.Header().Set("x-user-id", "owner-1")

			interceptor := auth.NewAuthInterceptor(testAPIKey, nil)
			_, err := interceptor(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
				return nil, nil
			})(context.Background(), req)
			if connect.CodeOf(err) != connect.CodeUnauthenticated {
				t.Fatalf("code = %v, want %v", connect.CodeOf(err), connect.CodeUnauthenticated)
			}
			messages[name] = err.Error()
		})
	}
	if messages["a missing key"] != messages["a wrong key"] {
		t.Errorf("messages = %v, want the same answer for a missing and a wrong key", messages)
	}
}

func TestTheAuthRejectsAMissingUserID(t *testing.T) {
	req := connect.NewRequest(&chatv1.GetChatRequest{ChatId: "chat-1"})
	req.Header().Set("x-api-key", testAPIKey)

	interceptor := auth.NewAuthInterceptor(testAPIKey, nil)
	_, err := interceptor(func(context.Context, connect.AnyRequest) (connect.AnyResponse, error) {
		return nil, nil
	})(context.Background(), req)
	if connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("code = %v, want %v", connect.CodeOf(err), connect.CodeUnauthenticated)
	}
}
