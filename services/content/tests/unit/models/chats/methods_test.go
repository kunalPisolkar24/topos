package models_test

import (
	"encoding/base64"
	"testing"
	"time"

	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
)

func TestEncodeCursorRoundTrips(t *testing.T) {
	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 6000000, time.UTC)

	cursor, err := chatmodels.EncodeCursor("chat-1", createdAt, "m1")
	if err != nil {
		t.Fatalf("EncodeCursor: %v", err)
	}

	key, err := chatmodels.DecodeCursor(cursor)
	if err != nil {
		t.Fatalf("DecodeCursor: %v", err)
	}
	if key.ChatID != "chat-1" {
		t.Errorf("chat id = %q, want %q", key.ChatID, "chat-1")
	}
	if key.ID != "m1" {
		t.Errorf("message id = %q, want %q", key.ID, "m1")
	}
	if !key.T.Equal(createdAt) {
		t.Errorf("timestamp = %v, want %v", key.T, createdAt)
	}
}

func TestDecodeCursorRejectsAMalformedCursor(t *testing.T) {
	for name, cursor := range map[string]string{
		"not base64":      "not base64!!",
		"not json":        "bm90IGpzb24",
		"an empty cursor": "",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := chatmodels.DecodeCursor(cursor); err == nil {
				t.Fatalf("DecodeCursor(%q) = nil error, want a failure", cursor)
			}
		})
	}
}

func TestDecodeCursorRejectsAnIncompleteKey(t *testing.T) {
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"chat_id":"chat-1"}`))

	if _, err := chatmodels.DecodeCursor(payload); err == nil {
		t.Fatal("DecodeCursor = nil error, want a failure")
	}
}

func TestDecodeCursorRejectsTrailingGarbage(t *testing.T) {
	cursor, err := chatmodels.EncodeCursor("chat-1", time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), "m1")
	if err != nil {
		t.Fatalf("EncodeCursor: %v", err)
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		t.Fatalf("decode cursor payload: %v", err)
	}
	tainted := base64.RawURLEncoding.EncodeToString(append(raw, []byte("x")...))

	if _, err := chatmodels.DecodeCursor(tainted); err == nil {
		t.Fatal("DecodeCursor with trailing garbage = nil error, want a failure")
	}
}

func TestEncodeListCursorRoundTrips(t *testing.T) {
	updatedAt := time.Date(2026, 1, 2, 3, 4, 5, 6000000, time.UTC)

	cursor, err := chatmodels.EncodeListCursor(updatedAt, "c1")
	if err != nil {
		t.Fatalf("EncodeListCursor: %v", err)
	}

	key, err := chatmodels.DecodeListCursor(cursor)
	if err != nil {
		t.Fatalf("DecodeListCursor: %v", err)
	}
	if key.ID != "c1" {
		t.Errorf("chat id = %q, want %q", key.ID, "c1")
	}
	if !key.T.Equal(updatedAt) {
		t.Errorf("timestamp = %v, want %v", key.T, updatedAt)
	}
}

func TestDecodeListCursorRejectsAMalformedCursor(t *testing.T) {
	for name, cursor := range map[string]string{
		"not base64":      "not base64!!",
		"not json":        "bm90IGpzb24",
		"an empty cursor": "",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := chatmodels.DecodeListCursor(cursor); err == nil {
				t.Fatalf("DecodeListCursor(%q) = nil error, want a failure", cursor)
			}
		})
	}
}

func TestCursorDecodersRejectTheOtherKindsCursor(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 6000000, time.UTC)

	historyCursor, err := chatmodels.EncodeCursor("chat-1", at, "m1")
	if err != nil {
		t.Fatalf("EncodeCursor: %v", err)
	}
	if _, err := chatmodels.DecodeListCursor(historyCursor); err == nil {
		t.Fatal("DecodeListCursor accepted a history cursor, want a rejection")
	}

	listCursor, err := chatmodels.EncodeListCursor(at, "c1")
	if err != nil {
		t.Fatalf("EncodeListCursor: %v", err)
	}
	if _, err := chatmodels.DecodeCursor(listCursor); err == nil {
		t.Fatal("DecodeCursor accepted a list cursor, want a rejection")
	}
}

func TestCursorDecodersRejectUnknownFieldsAndTrailingData(t *testing.T) {
	at := `"2026-01-02T03:04:05.006Z"`
	for name, cursor := range map[string]string{
		"list with a chat id":     `{"chat_id":"chat-1","t":` + at + `,"i":"c1"}`,
		"list with an extra key":  `{"t":` + at + `,"i":"c1","extra":1}`,
		"list with trailing data": `{"t":` + at + `,"i":"c1"}{}`,
	} {
		t.Run(name, func(t *testing.T) {
			encoded := base64.RawURLEncoding.EncodeToString([]byte(cursor))
			if _, err := chatmodels.DecodeListCursor(encoded); err == nil {
				t.Fatalf("DecodeListCursor(%q) = nil error, want a failure", cursor)
			}
		})
	}
	for name, cursor := range map[string]string{
		"history with an extra key":  `{"chat_id":"chat-1","t":` + at + `,"i":"m1","extra":1}`,
		"history with trailing data": `{"chat_id":"chat-1","t":` + at + `,"i":"m1"}[]`,
	} {
		t.Run(name, func(t *testing.T) {
			encoded := base64.RawURLEncoding.EncodeToString([]byte(cursor))
			if _, err := chatmodels.DecodeCursor(encoded); err == nil {
				t.Fatalf("DecodeCursor(%q) = nil error, want a failure", cursor)
			}
		})
	}
}

func TestDecodeListCursorRejectsAnIncompleteKey(t *testing.T) {
	for name, payload := range map[string]string{
		"missing id":        `{"t":"2026-01-02T03:04:05.006Z"}`,
		"missing timestamp": `{"i":"c1"}`,
	} {
		t.Run(name, func(t *testing.T) {
			cursor := base64.RawURLEncoding.EncodeToString([]byte(payload))
			if _, err := chatmodels.DecodeListCursor(cursor); err == nil {
				t.Fatalf("DecodeListCursor(%q) = nil error, want a failure", cursor)
			}
		})
	}
}

func TestRoleValid(t *testing.T) {
	for role, want := range map[chatmodels.Role]bool{
		chatmodels.RoleUser:      true,
		chatmodels.RoleAssistant: true,
		"":                       false,
		"system":                 false,
		"USER":                   false,
	} {
		if got := role.Valid(); got != want {
			t.Errorf("Role(%q).Valid() = %v, want %v", role, got, want)
		}
	}
}

func TestMessageSameAs(t *testing.T) {
	base := chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleAssistant, Content: "answer", CitedPostIDs: []string{"post-1", "post-2"}}
	for name, tc := range map[string]struct {
		other chatmodels.Message
		want  bool
	}{
		"an identical message matches":         {other: base, want: true},
		"missing citations do not match":       {other: chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleAssistant, Content: "answer"}},
		"duplicate citations match normalized": {other: chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleAssistant, Content: "answer", CitedPostIDs: []string{"post-1", "post-1", " post-2 "}}, want: true},
		"different content does not match":     {other: chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleAssistant, Content: "other", CitedPostIDs: base.CitedPostIDs}},
		"different role does not match":        {other: chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleUser, Content: "answer", CitedPostIDs: base.CitedPostIDs}},
		"different chat does not match":        {other: chatmodels.Message{ChatID: "chat-2", Role: chatmodels.RoleAssistant, Content: "answer", CitedPostIDs: base.CitedPostIDs}},
		"reordered citations do not match":     {other: chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleAssistant, Content: "answer", CitedPostIDs: []string{"post-2", "post-1"}}},
		"a missing citation does not match":    {other: chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleAssistant, Content: "answer", CitedPostIDs: []string{"post-1"}}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := base.SameAs(tc.other); got != tc.want {
				t.Errorf("SameAs(%+v) = %v, want %v", tc.other, got, tc.want)
			}
		})
	}

	uncited := chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleAssistant, Content: "answer"}
	if !uncited.SameAs(chatmodels.Message{ChatID: "chat-1", Role: chatmodels.RoleAssistant, Content: "answer", CitedPostIDs: []string{}}) {
		t.Error("nil citations and empty citations should match")
	}
}

func TestClampHistoryLimit(t *testing.T) {
	for name, tc := range map[string]struct {
		limit int
		want  int
	}{
		"unset takes the default":    {limit: 0, want: chatmodels.DefaultHistoryLimit},
		"negative takes the default": {limit: -5, want: chatmodels.DefaultHistoryLimit},
		"inside the cap rides":       {limit: 10, want: 10},
		"the cap holds exactly":      {limit: chatmodels.MaxHistoryLimit, want: chatmodels.MaxHistoryLimit},
		"over the cap clamps":        {limit: chatmodels.MaxHistoryLimit + 1, want: chatmodels.MaxHistoryLimit},
	} {
		t.Run(name, func(t *testing.T) {
			if got := chatmodels.ClampHistoryLimit(tc.limit); got != tc.want {
				t.Errorf("ClampHistoryLimit(%d) = %d, want %d", tc.limit, got, tc.want)
			}
		})
	}
}

func TestClampChatsLimit(t *testing.T) {
	for name, tc := range map[string]struct {
		limit int
		want  int
	}{
		"unset takes the default":    {limit: 0, want: chatmodels.DefaultChatsLimit},
		"negative takes the default": {limit: -5, want: chatmodels.DefaultChatsLimit},
		"inside the cap rides":       {limit: 10, want: 10},
		"the cap holds exactly":      {limit: chatmodels.MaxChatsLimit, want: chatmodels.MaxChatsLimit},
		"over the cap clamps":        {limit: chatmodels.MaxChatsLimit + 1, want: chatmodels.MaxChatsLimit},
	} {
		t.Run(name, func(t *testing.T) {
			if got := chatmodels.ClampChatsLimit(tc.limit); got != tc.want {
				t.Errorf("ClampChatsLimit(%d) = %d, want %d", tc.limit, got, tc.want)
			}
		})
	}
}
