package chat

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func (s AnalysisState) Valid() bool {
	switch s {
	case StateRunning, StateCompleted, StateFailed, StateCancelled:
		return true
	}
	return false
}

func (a *Analysis) IsTerminal() bool {
	if a == nil {
		return false
	}
	switch a.State {
	case StateCompleted, StateFailed, StateCancelled:
		return true
	}
	return false
}

func (a *Analysis) SameAs(other *Analysis) bool {
	if a == nil || other == nil {
		return a == other
	}
	if a.State != other.State ||
		a.Model != other.Model ||
		a.SourceMessageID != other.SourceMessageID ||
		a.Error != other.Error {
		return false
	}
	return a.Result.SameAs(other.Result)
}

func (r *AnalysisResult) SameAs(other *AnalysisResult) bool {
	if r == nil || other == nil {
		return r == other
	}
	if r.Label != other.Label ||
		r.Confidence != other.Confidence ||
		r.Scores != other.Scores {
		return false
	}
	if !slices.Equal(r.Highlights, other.Highlights) {
		return false
	}
	return reflect.DeepEqual(normalizeRaw(r.Raw), normalizeRaw(other.Raw))
}

// normalizeRaw flattens the document types bson decodes into, so a stored
// payload and the one that produced it compare equal.
func normalizeRaw(value any) any {
	switch typed := value.(type) {
	case bson.D:
		out := make(map[string]any, len(typed))
		for _, element := range typed {
			out[element.Key] = normalizeRaw(element.Value)
		}
		return out
	case bson.A:
		out := make([]any, len(typed))
		for i, element := range typed {
			out[i] = normalizeRaw(element)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, element := range typed {
			out[key] = normalizeRaw(element)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for i, element := range typed {
			out[i] = normalizeRaw(element)
		}
		return out
	default:
		return value
	}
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
