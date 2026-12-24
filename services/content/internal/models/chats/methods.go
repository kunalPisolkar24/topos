package chats

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

func (r Role) Valid() bool {
	return r == RoleUser || r == RoleAssistant
}

// SameAs reports whether two messages carry the same chat, role, content,
// and citations. Citations compare after normalization, so an incoming
// replay with duplicate ids still matches the stored, normalized message.
// Order is significant: citations read in the order the answer presented them.
func (msg Message) SameAs(other Message) bool {
	return msg.ChatID == other.ChatID &&
		msg.Role == other.Role &&
		msg.Content == other.Content &&
		slices.Equal(NormalizeCitedPostIDs(msg.CitedPostIDs), NormalizeCitedPostIDs(other.CitedPostIDs))
}

func ClampHistoryLimit(limit int) int {
	return clamp(limit, DefaultHistoryLimit, MaxHistoryLimit)
}

func ClampChatsLimit(limit int) int {
	return clamp(limit, DefaultChatsLimit, MaxChatsLimit)
}

func clamp(limit, fallback, maximum int) int {
	if limit <= 0 {
		return fallback
	}
	if limit > maximum {
		return maximum
	}
	return limit
}

func DeriveChatTitle(initialMessage string) string {
	title := strings.TrimSpace(initialMessage)
	if utf8.RuneCountInString(title) > MaxTitleLen {
		title = string([]rune(title)[:MaxTitleLen])
	}
	return title
}

func EncodeCursor(chatID string, createdAt time.Time, id string) (string, error) {
	encoded, err := encodeCursor(CursorKey{ChatID: chatID, T: createdAt, ID: id})
	if err != nil {
		return "", fmt.Errorf("models: encode cursor: %w", err)
	}
	return encoded, nil
}

func EncodeListCursor(updatedAt time.Time, id string) (string, error) {
	encoded, err := encodeCursor(ListCursorKey{T: updatedAt, ID: id})
	if err != nil {
		return "", fmt.Errorf("models: encode list cursor: %w", err)
	}
	return encoded, nil
}

func encodeCursor(key any) (string, error) {
	payload, err := json.Marshal(key)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(payload), nil
}

func DecodeListCursor(cursor string) (ListCursorKey, error) {
	var key ListCursorKey
	if err := decodeCursor(cursor, &key); err != nil {
		return ListCursorKey{}, fmt.Errorf("models: decode list cursor: %w", err)
	}
	if key.ID == "" || key.T.IsZero() {
		return ListCursorKey{}, errIncompleteCursor
	}
	return key, nil
}

func DecodeCursor(cursor string) (CursorKey, error) {
	var key CursorKey
	if err := decodeCursor(cursor, &key); err != nil {
		return CursorKey{}, fmt.Errorf("models: decode cursor: %w", err)
	}
	if key.ChatID == "" || key.ID == "" || key.T.IsZero() {
		return CursorKey{}, errIncompleteCursor
	}
	return key, nil
}

// decodeCursor is strict about shape: unknown fields (including the other
// cursor kind's fields) and trailing payloads are rejected, never ignored.
func decodeCursor(cursor string, key any) error {
	payload, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(key); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("trailing data")
		}
		return err
	}
	return nil
}
