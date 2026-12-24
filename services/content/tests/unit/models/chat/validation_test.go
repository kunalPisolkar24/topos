package models_test

import (
	"strings"
	"testing"

	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
)

func userMessage(content string) chatmodels.Message {
	return chatmodels.Message{ID: "m1", ChatID: "chat-1", Role: chatmodels.RoleUser, Content: content}
}

func analysisMessage(mutate func(*chatmodels.Analysis)) chatmodels.Message {
	payload := &chatmodels.Analysis{State: chatmodels.StateRunning, Model: chatmodels.ModelSpark, SourceMessageID: "m-src"}
	if mutate != nil {
		mutate(payload)
	}
	return chatmodels.Message{ID: "a1", ChatID: "chat-1", Role: chatmodels.RoleAssistant, Analysis: payload}
}

func completedResult() *chatmodels.AnalysisResult {
	return &chatmodels.AnalysisResult{Label: chatmodels.LabelAI, Confidence: 0.9, Scores: chatmodels.Scores{AI: 0.9, Human: 0.1}}
}

func assertPayload(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("err = %v, want it to contain %q", err, want)
	}
}

func TestValidateChatTitle(t *testing.T) {
	for name, tc := range map[string]struct {
		title   string
		wantErr string
	}{
		"one character serves":   {title: "a"},
		"the exact bound serves": {title: strings.Repeat("a", chatmodels.MaxTitleLen)},
		"over the bound fails":   {title: strings.Repeat("a", chatmodels.MaxTitleLen+1), wantErr: "title must be at most 200 characters"},
		"empty fails":            {title: "", wantErr: "title must not be empty"},
		"whitespace-only fails":  {title: "   ", wantErr: "title must not be empty"},
	} {
		t.Run(name, func(t *testing.T) {
			assertPayload(t, chatmodels.ValidateChatTitle(tc.title), tc.wantErr)
		})
	}
}

func TestValidateChatID(t *testing.T) {
	assertPayload(t, chatmodels.ValidateChatID("chat-1"), "")
	assertPayload(t, chatmodels.ValidateChatID(""), "chat_id must not be empty")
	assertPayload(t, chatmodels.ValidateChatID("   "), "chat_id must not be empty")
}

func TestValidateUserMessage(t *testing.T) {
	for name, tc := range map[string]struct {
		msg     chatmodels.Message
		wantErr string
	}{
		"a well-formed user message serves": {msg: userMessage("hello there")},
		"the exact content bound serves":    {msg: userMessage(strings.Repeat("a", chatmodels.MaxContentLen))},
		"over the content bound fails":      {msg: userMessage(strings.Repeat("a", chatmodels.MaxContentLen+1)), wantErr: "content must be at most 100000 characters"},
		"an empty content fails":            {msg: userMessage(""), wantErr: "content must not be empty"},
		"a whitespace content fails":        {msg: userMessage("   "), wantErr: "content must not be empty"},
		"a missing chat id fails":           {msg: chatmodels.Message{Role: chatmodels.RoleUser, Content: "hi"}, wantErr: "chat_id must not be empty"},
		"the assistant role fails":          {msg: chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleAssistant, Content: "hi"}, wantErr: `role must be "user" on a user message`},
		"an unset role fails":               {msg: chatmodels.Message{ChatID: "chat-1", Content: "hi"}, wantErr: `role must be "user" on a user message`},
		"an analysis payload fails":         {msg: chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleUser, Content: "hi", Analysis: &chatmodels.Analysis{}}, wantErr: "analysis must be unset on a user message"},
	} {
		t.Run(name, func(t *testing.T) {
			assertPayload(t, tc.msg.ValidateUser(), tc.wantErr)
		})
	}
}

func TestValidateAnalysisMessage(t *testing.T) {
	for name, tc := range map[string]struct {
		msg     chatmodels.Message
		wantErr string
	}{
		"a running save serves":            {msg: analysisMessage(nil)},
		"a completed save serves":          {msg: analysisMessage(func(a *chatmodels.Analysis) { a.State = chatmodels.StateCompleted; a.Result = completedResult() })},
		"a failed save serves":             {msg: analysisMessage(func(a *chatmodels.Analysis) { a.State = chatmodels.StateFailed; a.Error = "boom" })},
		"a cancelled save serves":          {msg: analysisMessage(func(a *chatmodels.Analysis) { a.State = chatmodels.StateCancelled })},
		"the user role fails":              {msg: chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleUser, Analysis: &chatmodels.Analysis{}}, wantErr: `role must be "assistant" on an analysis message`},
		"content on the message fails":     {msg: chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleAssistant, Content: "hi", Analysis: &chatmodels.Analysis{State: chatmodels.StateRunning, Model: chatmodels.ModelSpark, SourceMessageID: "m-src"}}, wantErr: "content must be empty on an analysis message"},
		"a missing analysis payload fails": {msg: chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleAssistant}, wantErr: "analysis is required on an analysis message"},
		"a missing source message fails":   {msg: analysisMessage(func(a *chatmodels.Analysis) { a.SourceMessageID = " " }), wantErr: "source_message_id must not be empty"},
		"an unknown state fails":           {msg: analysisMessage(func(a *chatmodels.Analysis) { a.State = "weird" }), wantErr: `state must be running, completed, failed, or cancelled; got "weird"`},
		"an unknown model fails":           {msg: analysisMessage(func(a *chatmodels.Analysis) { a.Model = "gpt" }), wantErr: `model must be spark or flare; got "gpt"`},
		"completed without a result fails": {msg: analysisMessage(func(a *chatmodels.Analysis) { a.State = chatmodels.StateCompleted }), wantErr: "result is required when the state is completed"},
		"failed without an error fails":    {msg: analysisMessage(func(a *chatmodels.Analysis) { a.State = chatmodels.StateFailed }), wantErr: "error is required when the state is failed"},
	} {
		t.Run(name, func(t *testing.T) {
			assertPayload(t, tc.msg.ValidateAnalysis(), tc.wantErr)
		})
	}
}
