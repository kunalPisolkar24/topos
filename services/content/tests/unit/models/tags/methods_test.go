package models_test

import (
	"encoding/base64"
	"testing"

	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
)

func TestEncodeCursorRoundTrips(t *testing.T) {
	cursor, err := tagmodels.EncodeCursor("golang", "t1")
	if err != nil {
		t.Fatalf("EncodeCursor: %v", err)
	}

	key, err := tagmodels.DecodeCursor(cursor)
	if err != nil {
		t.Fatalf("DecodeCursor: %v", err)
	}
	if key.Name != "golang" {
		t.Errorf("name = %q, want %q", key.Name, "golang")
	}
	if key.ID != "t1" {
		t.Errorf("tag id = %q, want %q", key.ID, "t1")
	}
}

func TestDecodeCursorRejectsAMalformedCursor(t *testing.T) {
	for name, cursor := range map[string]string{
		"not base64":      "not base64!!",
		"not json":        "bm90IGpzb24",
		"an empty cursor": "",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := tagmodels.DecodeCursor(cursor); err == nil {
				t.Fatalf("DecodeCursor(%q) = nil error, want a failure", cursor)
			}
		})
	}
}

func TestDecodeCursorRejectsTrailingGarbage(t *testing.T) {
	cursor, err := tagmodels.EncodeCursor("golang", "t1")
	if err != nil {
		t.Fatalf("EncodeCursor: %v", err)
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		t.Fatalf("decode cursor payload: %v", err)
	}
	tainted := base64.RawURLEncoding.EncodeToString(append(raw, []byte("x")...))

	if _, err := tagmodels.DecodeCursor(tainted); err == nil {
		t.Fatal("DecodeCursor with trailing garbage = nil error, want a failure")
	}
}

func TestDecodeCursorRejectsAnIncompleteKey(t *testing.T) {
	for name, payload := range map[string]string{
		"missing name": `{"i":"t1"}`,
		"missing id":   `{"n":"golang"}`,
	} {
		t.Run(name, func(t *testing.T) {
			cursor := base64.RawURLEncoding.EncodeToString([]byte(payload))
			if _, err := tagmodels.DecodeCursor(cursor); err == nil {
				t.Fatalf("DecodeCursor(%q) = nil error, want a failure", payload)
			}
		})
	}
}

func TestDecodeCursorRejectsUnknownFieldsAndTrailingData(t *testing.T) {
	for name, payload := range map[string]string{
		"an extra key":     `{"n":"golang","i":"t1","extra":1}`,
		"trailing data":    `{"n":"golang","i":"t1"}{}`,
		"a foreign cursor": `{"t":"2026-01-02T03:04:05.006Z","i":"t1"}`,
	} {
		t.Run(name, func(t *testing.T) {
			cursor := base64.RawURLEncoding.EncodeToString([]byte(payload))
			if _, err := tagmodels.DecodeCursor(cursor); err == nil {
				t.Fatalf("DecodeCursor(%q) = nil error, want a failure", payload)
			}
		})
	}
}

func TestClampTagsLimit(t *testing.T) {
	for name, tc := range map[string]struct {
		limit int
		want  int
	}{
		"unset takes the default":    {limit: 0, want: tagmodels.DefaultTagsLimit},
		"negative takes the default": {limit: -5, want: tagmodels.DefaultTagsLimit},
		"inside the cap rides":       {limit: 10, want: 10},
		"the cap holds exactly":      {limit: tagmodels.MaxTagsLimit, want: tagmodels.MaxTagsLimit},
		"over the cap clamps":        {limit: tagmodels.MaxTagsLimit + 1, want: tagmodels.MaxTagsLimit},
	} {
		t.Run(name, func(t *testing.T) {
			if got := tagmodels.ClampTagsLimit(tc.limit); got != tc.want {
				t.Errorf("ClampTagsLimit(%d) = %d, want %d", tc.limit, got, tc.want)
			}
		})
	}
}
