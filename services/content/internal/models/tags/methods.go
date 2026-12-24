package tags

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

func ClampTagsLimit(limit int) int {
	if limit <= 0 {
		return DefaultTagsLimit
	}
	if limit > MaxTagsLimit {
		return MaxTagsLimit
	}
	return limit
}

func EncodeCursor(name, id string) (string, error) {
	encoded, err := encodeCursor(CursorKey{Name: name, ID: id})
	if err != nil {
		return "", fmt.Errorf("models: encode cursor: %w", err)
	}
	return encoded, nil
}

func DecodeCursor(cursor string) (CursorKey, error) {
	var key CursorKey
	if err := decodeCursor(cursor, &key); err != nil {
		return CursorKey{}, fmt.Errorf("models: decode cursor: %w", err)
	}
	if key.Name == "" || key.ID == "" {
		return CursorKey{}, errIncompleteCursor
	}
	return key, nil
}

func encodeCursor(key any) (string, error) {
	payload, err := json.Marshal(key)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(payload), nil
}

// decodeCursor is strict about shape: unknown fields and trailing
// payloads are rejected, never ignored.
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
