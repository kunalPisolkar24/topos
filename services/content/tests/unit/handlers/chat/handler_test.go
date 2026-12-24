package handlers_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"connectrpc.com/connect"

	chathandler "github.com/kunalPisolkar24/topos/services/content/internal/handlers/chat"
	auth "github.com/kunalPisolkar24/topos/services/content/internal/handlers/interceptors/auth"
	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chat"
	"github.com/kunalPisolkar24/topos/services/content/internal/services"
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

func TestSaveAnalysisMessageMapsTheAnalysisPayload(t *testing.T) {
	var captured *chatmodels.Analysis
	service := testsupport.StubService{
		SaveAnalysisMessageFunc: func(_ context.Context, in services.SaveAnalysisMessageInput) (chatmodels.Message, error) {
			captured = in.Analysis
			return chatmodels.Message{ID: in.MessageID, ChatID: in.ChatID, Role: chatmodels.RoleAssistant, Analysis: in.Analysis}, nil
		},
	}
	handler := chathandler.New(service)

	req := connect.NewRequest(&chatv1.SaveAnalysisMessageRequest{
		ChatId:          "chat-1",
		MessageId:       "a1",
		State:           chatv1.AnalysisState_ANALYSIS_STATE_COMPLETED,
		Model:           chatv1.Model_MODEL_SPARK,
		SourceMessageId: "m1",
		Analysis: &chatv1.AnalysisResult{
			Label:      chatv1.Label_LABEL_AI,
			Confidence: 0.9,
			Scores:     &chatv1.Scores{Ai: 0.9, Human: 0.1},
		},
	})

	resp, err := handler.SaveAnalysisMessage(ownerContext(t, testAPIKey, "owner-1"), req)
	if err != nil {
		t.Fatalf("SaveAnalysisMessage: %v", err)
	}
	if captured == nil {
		t.Fatal("the service got no analysis payload")
	}
	if captured.State != chatmodels.StateCompleted || captured.Model != chatmodels.ModelSpark {
		t.Errorf("analysis = %+v, want the completed spark state", captured)
	}
	if captured.SourceMessageID != "m1" {
		t.Errorf("source message id = %q, want %q", captured.SourceMessageID, "m1")
	}
	if captured.Result == nil || captured.Result.Label != chatmodels.LabelAI {
		t.Errorf("result = %+v, want the ai verdict", captured.Result)
	}
	if captured.Result.Confidence != 0.9 {
		t.Errorf("confidence = %v, want 0.9", captured.Result.Confidence)
	}
	if resp.Msg.Analysis == nil || resp.Msg.Analysis.State != chatv1.AnalysisState_ANALYSIS_STATE_COMPLETED {
		t.Errorf("analysis = %+v, want the completed state", resp.Msg.Analysis)
	}
}

func TestSaveUserMessagePassesTheRequestThrough(t *testing.T) {
	var ownerID, chatID, messageID, content string
	service := testsupport.StubService{
		SaveUserMessageFunc: func(_ context.Context, in services.SaveUserMessageInput) (chatmodels.Message, error) {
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
		"a terminal state":      {err: models.ErrConflict, want: connect.CodeFailedPrecondition},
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
