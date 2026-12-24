package models_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
)

func userMessage(content string) chatmodels.Message {
	return chatmodels.Message{ID: "m1", ChatID: "chat-1", Role: chatmodels.RoleUser, Content: content}
}

func assistantMessage(content string, citedPostIDs ...string) chatmodels.Message {
	return chatmodels.Message{ID: "a1", ChatID: "chat-1", Role: chatmodels.RoleAssistant, Content: content, CitedPostIDs: citedPostIDs}
}

func citedPostIDs(count int) []string {
	ids := make([]string, count)
	for i := range ids {
		ids[i] = fmt.Sprintf("post-%d", i+1)
	}
	return ids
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
		"citations on a user message fail":  {msg: chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleUser, Content: "hi", CitedPostIDs: []string{"post-1"}}, wantErr: "cited_post_ids must be unset on a user message"},
	} {
		t.Run(name, func(t *testing.T) {
			assertPayload(t, tc.msg.ValidateUser(), tc.wantErr)
		})
	}
}

func TestValidateAssistantMessage(t *testing.T) {
	for name, tc := range map[string]struct {
		msg     chatmodels.Message
		wantErr string
	}{
		"a cited answer serves":           {msg: assistantMessage("grounded answer", "post-1", "post-2")},
		"an uncited answer serves":        {msg: assistantMessage("plain answer")},
		"the exact content bound serves":  {msg: assistantMessage(strings.Repeat("a", chatmodels.MaxContentLen))},
		"duplicate citations serve":       {msg: assistantMessage("answer", "post-1", "post-1", " post-2 ")},
		"the exact citation bound serves": {msg: assistantMessage("answer", citedPostIDs(chatmodels.MaxCitedPostIDs)...)},
		"over the citation bound fails":   {msg: assistantMessage("answer", citedPostIDs(chatmodels.MaxCitedPostIDs+1)...), wantErr: fmt.Sprintf("cited_post_ids must list at most %d posts", chatmodels.MaxCitedPostIDs)},
		"an empty content fails":          {msg: assistantMessage(""), wantErr: "content must not be empty"},
		"a whitespace content fails":      {msg: assistantMessage("   "), wantErr: "content must not be empty"},
		"over the content bound fails":    {msg: assistantMessage(strings.Repeat("a", chatmodels.MaxContentLen+1)), wantErr: fmt.Sprintf("content must be at most %d characters", chatmodels.MaxContentLen)},
		"the user role fails":             {msg: chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleUser, Content: "hi"}, wantErr: `role must be "assistant" on an assistant message`},
		"an unset role fails":             {msg: chatmodels.Message{ChatID: "chat-1", Content: "hi"}, wantErr: `role must be "assistant" on an assistant message`},
		"a missing chat id fails":         {msg: chatmodels.Message{Role: chatmodels.RoleAssistant, Content: "hi"}, wantErr: "chat_id must not be empty"},
		"a blank citation entry fails":    {msg: assistantMessage("answer", "post-1", "  "), wantErr: "cited_post_ids entries must not be empty"},
	} {
		t.Run(name, func(t *testing.T) {
			assertPayload(t, tc.msg.ValidateAssistant(), tc.wantErr)
		})
	}
}

func TestNormalizeCitedPostIDs(t *testing.T) {
	for name, tc := range map[string]struct {
		ids  []string
		want []string
	}{
		"nothing in, nothing out":      {ids: nil},
		"blanks drop out":              {ids: []string{"", "  "}},
		"ids trim in first-seen order": {ids: []string{" post-2 ", "post-1", "post-2"}, want: []string{"post-2", "post-1"}},
		"a clean list rides unchanged": {ids: []string{"post-1", "post-2"}, want: []string{"post-1", "post-2"}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := chatmodels.NormalizeCitedPostIDs(tc.ids); !slices.Equal(got, tc.want) {
				t.Errorf("NormalizeCitedPostIDs(%q) = %q, want %q", tc.ids, got, tc.want)
			}
		})
	}
}
