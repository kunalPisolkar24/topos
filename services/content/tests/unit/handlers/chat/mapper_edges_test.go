package handlers_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	chathandler "github.com/kunalPisolkar24/detectAI/services/chats/internal/handlers/chat"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/models"
	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/services"
	chatv1 "github.com/kunalPisolkar24/detectAI/services/chats/proto/chats"
	"github.com/kunalPisolkar24/detectAI/services/chats/tests/support"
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
		"SaveAnalysisMessage": func() error {
			_, err := handler.SaveAnalysisMessage(ctx, connect.NewRequest(&chatv1.SaveAnalysisMessageRequest{}))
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
		SaveUserMessageFunc: func(context.Context, services.SaveUserMessageInput) (chatmodels.Message, error) {
			return chatmodels.Message{}, models.ErrUnavailable
		},
		SaveAnalysisMessageFunc: func(context.Context, services.SaveAnalysisMessageInput) (chatmodels.Message, error) {
			return chatmodels.Message{}, models.ErrUnavailable
		},
		GetChatHistoryFunc: func(context.Context, services.GetChatHistoryInput) ([]chatmodels.Message, string, error) {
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
		"SaveAnalysisMessage": func() error {
			_, err := handler.SaveAnalysisMessage(ctx, connect.NewRequest(&chatv1.SaveAnalysisMessageRequest{}))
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

func TestMapperFallsBackForUnknownEnums(t *testing.T) {
	var captured *chatmodels.Analysis
	service := testsupport.StubService{
		SaveAnalysisMessageFunc: func(_ context.Context, in services.SaveAnalysisMessageInput) (chatmodels.Message, error) {
			captured = in.Analysis
			return chatmodels.Message{
				ID: in.MessageID, ChatID: in.ChatID, Role: chatmodels.Role("unknown"), CreatedAt: time.Time{},
				Analysis: &chatmodels.Analysis{
					State: chatmodels.AnalysisState("unknown"), Model: chatmodels.Model("unknown"),
					Result: &chatmodels.AnalysisResult{Label: chatmodels.Label("unknown")},
				},
			}, nil
		},
	}
	handler := chathandler.New(service)

	req := connect.NewRequest(&chatv1.SaveAnalysisMessageRequest{
		State: chatv1.AnalysisState(99),
		Model: chatv1.Model(99),
		Analysis: &chatv1.AnalysisResult{
			Label: chatv1.Label(99),
		},
	})
	resp, err := handler.SaveAnalysisMessage(ownerContext(t, testAPIKey, "owner-1"), req)
	if err != nil {
		t.Fatalf("SaveAnalysisMessage: %v", err)
	}
	if captured.State != "" || captured.Model != "" || captured.Result.Label != "" {
		t.Errorf("incoming enums = %q/%q/%q, want the empty domain values", captured.State, captured.Model, captured.Result.Label)
	}
	if resp.Msg.Role != chatv1.Role_ROLE_UNSPECIFIED {
		t.Errorf("role = %v, want the unspecified fallback", resp.Msg.Role)
	}
	if resp.Msg.Analysis.State != chatv1.AnalysisState_ANALYSIS_STATE_UNSPECIFIED ||
		resp.Msg.Analysis.Model != chatv1.Model_MODEL_UNSPECIFIED ||
		resp.Msg.Analysis.Result.Label != chatv1.Label_LABEL_UNSPECIFIED {
		t.Errorf("outgoing enums = %+v, want unspecified fallbacks", resp.Msg.Analysis)
	}
}

func TestMapperRoundTripsRawAndHighlights(t *testing.T) {
	raw, err := structpb.NewStruct(map[string]any{"verdict": "ai"})
	if err != nil {
		t.Fatal(err)
	}
	service := testsupport.StubService{
		SaveAnalysisMessageFunc: func(_ context.Context, in services.SaveAnalysisMessageInput) (chatmodels.Message, error) {
			return chatmodels.Message{
				ID: in.MessageID, ChatID: in.ChatID, Role: chatmodels.RoleAssistant,
				Analysis: &chatmodels.Analysis{
					State: chatmodels.StateCompleted, Model: chatmodels.ModelFlare,
					Result: &chatmodels.AnalysisResult{
						Label: chatmodels.LabelHuman, Confidence: 0.4,
						Scores:     chatmodels.Scores{AI: 0.4, Human: 0.6},
						Highlights: []chatmodels.Highlight{{CharStart: 1, CharEnd: 3, AIConfidence: 0.7, Label: chatmodels.LabelAI}},
						Raw:        map[string]any{"verdict": "human"},
					},
				},
			}, nil
		},
	}
	handler := chathandler.New(service)

	req := connect.NewRequest(&chatv1.SaveAnalysisMessageRequest{
		State: chatv1.AnalysisState_ANALYSIS_STATE_COMPLETED,
		Model: chatv1.Model_MODEL_FLARE,
		Analysis: &chatv1.AnalysisResult{
			Label:      chatv1.Label_LABEL_HUMAN,
			Confidence: 0.4,
			Highlights: []*chatv1.Highlight{{CharStart: 1, CharEnd: 3, AiConfidence: 0.7, Label: chatv1.Label_LABEL_AI}},
			Raw:        raw,
		},
	})
	resp, err := handler.SaveAnalysisMessage(ownerContext(t, testAPIKey, "owner-1"), req)
	if err != nil {
		t.Fatalf("SaveAnalysisMessage: %v", err)
	}
	if len(resp.Msg.Analysis.Result.Highlights) != 1 || resp.Msg.Analysis.Result.Highlights[0].Label != chatv1.Label_LABEL_AI {
		t.Errorf("highlights = %+v, want the mapping to survive the wire", resp.Msg.Analysis.Result.Highlights)
	}
	if got := resp.Msg.Analysis.Result.Raw.AsMap()["verdict"]; got != "human" {
		t.Errorf("raw verdict = %v, want the stored value", got)
	}
}

func TestMapperRejectsAnUnserialisableRawPayload(t *testing.T) {
	service := testsupport.StubService{
		SaveAnalysisMessageFunc: func(_ context.Context, in services.SaveAnalysisMessageInput) (chatmodels.Message, error) {
			return chatmodels.Message{
				ID: in.MessageID, ChatID: in.ChatID,
				Analysis: &chatmodels.Analysis{
					State:  chatmodels.StateCompleted,
					Result: &chatmodels.AnalysisResult{Raw: map[string]any{"bad": make(chan int)}},
				},
			}, nil
		},
	}
	handler := chathandler.New(service)

	_, err := handler.SaveAnalysisMessage(ownerContext(t, testAPIKey, "owner-1"), connect.NewRequest(&chatv1.SaveAnalysisMessageRequest{}))
	if connect.CodeOf(err) != connect.CodeInternal {
		t.Fatalf("code = %v, want %v (err %v)", connect.CodeOf(err), connect.CodeInternal, err)
	}
}

func TestMapperFaultsFromEveryMessageRPC(t *testing.T) {
	bad := chatmodels.Message{Analysis: &chatmodels.Analysis{
		State:  chatmodels.StateCompleted,
		Result: &chatmodels.AnalysisResult{Raw: map[string]any{"bad": make(chan int)}},
	}}
	handler := chathandler.New(testsupport.StubService{
		GetChatFunc: func(context.Context, string, string) (chatmodels.Chat, []chatmodels.Message, string, error) {
			return chatmodels.Chat{}, []chatmodels.Message{bad}, "", nil
		},
		SaveUserMessageFunc: func(context.Context, services.SaveUserMessageInput) (chatmodels.Message, error) {
			return bad, nil
		},
		GetChatHistoryFunc: func(context.Context, services.GetChatHistoryInput) ([]chatmodels.Message, string, error) {
			return []chatmodels.Message{bad}, "", nil
		},
	})
	ctx := ownerContext(t, testAPIKey, "owner-1")

	for name, call := range map[string]func() error{
		"GetChat": func() error {
			_, err := handler.GetChat(ctx, connect.NewRequest(&chatv1.GetChatRequest{}))
			return err
		},
		"SaveUserMessage": func() error {
			_, err := handler.SaveUserMessage(ctx, connect.NewRequest(&chatv1.SaveUserMessageRequest{}))
			return err
		},
		"GetChatHistory": func() error {
			_, err := handler.GetChatHistory(ctx, connect.NewRequest(&chatv1.GetChatHistoryRequest{}))
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			if err := call(); connect.CodeOf(err) != connect.CodeInternal {
				t.Fatalf("code = %v, want %v (err %v)", connect.CodeOf(err), connect.CodeInternal, err)
			}
		})
	}
}

func TestMapperCoversEveryAnalysisState(t *testing.T) {
	for _, state := range []struct {
		wire chatv1.AnalysisState
		want chatmodels.AnalysisState
	}{
		{wire: chatv1.AnalysisState_ANALYSIS_STATE_FAILED, want: chatmodels.StateFailed},
		{wire: chatv1.AnalysisState_ANALYSIS_STATE_CANCELLED, want: chatmodels.StateCancelled},
	} {
		t.Run(state.wire.String(), func(t *testing.T) {
			var captured chatmodels.AnalysisState
			service := testsupport.StubService{
				SaveAnalysisMessageFunc: func(_ context.Context, in services.SaveAnalysisMessageInput) (chatmodels.Message, error) {
					captured = in.Analysis.State
					return chatmodels.Message{Analysis: &chatmodels.Analysis{State: in.Analysis.State}}, nil
				},
			}
			handler := chathandler.New(service)

			resp, err := handler.SaveAnalysisMessage(ownerContext(t, testAPIKey, "owner-1"),
				connect.NewRequest(&chatv1.SaveAnalysisMessageRequest{State: state.wire, Error: "stopped"}))
			if err != nil {
				t.Fatalf("SaveAnalysisMessage: %v", err)
			}
			if captured != state.want {
				t.Errorf("mapped state = %q, want %q", captured, state.want)
			}
			if resp.Msg.Analysis.State != state.wire {
				t.Errorf("wire state = %v, want %v", resp.Msg.Analysis.State, state.wire)
			}
		})
	}
}

func TestSaveAnalysisMessageMapsAnExplicitTimestamp(t *testing.T) {
	createdAt := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	var captured time.Time
	service := testsupport.StubService{
		SaveAnalysisMessageFunc: func(_ context.Context, in services.SaveAnalysisMessageInput) (chatmodels.Message, error) {
			captured = in.CreatedAt
			return chatmodels.Message{}, nil
		},
	}
	handler := chathandler.New(service)

	_, err := handler.SaveAnalysisMessage(ownerContext(t, testAPIKey, "owner-1"),
		connect.NewRequest(&chatv1.SaveAnalysisMessageRequest{CreatedAt: timestamppb.New(createdAt)}))
	if err != nil {
		t.Fatalf("SaveAnalysisMessage: %v", err)
	}
	if !captured.Equal(createdAt) {
		t.Errorf("createdAt = %v, want %v", captured, createdAt)
	}
}

func TestSaveAnalysisMessageUsesZeroTimeForAnAbsentTimestamp(t *testing.T) {
	var createdAt time.Time
	service := testsupport.StubService{
		SaveAnalysisMessageFunc: func(_ context.Context, in services.SaveAnalysisMessageInput) (chatmodels.Message, error) {
			createdAt = in.CreatedAt
			return chatmodels.Message{}, nil
		},
	}
	handler := chathandler.New(service)

	if _, err := handler.SaveAnalysisMessage(ownerContext(t, testAPIKey, "owner-1"), connect.NewRequest(&chatv1.SaveAnalysisMessageRequest{})); err != nil {
		t.Fatalf("SaveAnalysisMessage: %v", err)
	}
	if !createdAt.IsZero() {
		t.Errorf("createdAt = %v, want the zero time for an absent timestamp", createdAt)
	}
}
