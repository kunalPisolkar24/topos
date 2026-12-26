package utils_test

import (
	"strings"
	"testing"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/utils"
)

func TestDecodeResponse(t *testing.T) {
	var response struct {
		Deleted int `json:"deleted"`
	}
	if err := utils.DecodeResponse([]byte(`{"deleted":3}`), "users", "/api/v1/sessions/cleanup", &response); err != nil {
		t.Fatal(err)
	}
	if response.Deleted != 3 {
		t.Fatalf("deleted = %d, want 3", response.Deleted)
	}

	for _, raw := range []string{"{", `{"deleted":"three"}`} {
		err := utils.DecodeResponse([]byte(raw), "users", "/api/v1/sessions/cleanup", &response)
		if err == nil || !strings.Contains(err.Error(), "users: decode /api/v1/sessions/cleanup response") {
			t.Fatalf("DecodeResponse(%q) error = %v, want wrapped decode error", raw, err)
		}
	}
}

func TestHeader(t *testing.T) {
	header := utils.Header("outbox_id", "evt-1")
	if header.Key != "outbox_id" || string(header.Value) != "evt-1" {
		t.Fatalf("Header = %+v, want outbox_id/evt-1", header)
	}
}

func TestTruncateRunes(t *testing.T) {
	for _, tc := range []struct {
		name string
		text string
		max  int
		want string
	}{
		{name: "empty", text: "", max: 512, want: ""},
		{name: "short", text: "kafka down", max: 512, want: "kafka down"},
		{name: "exact", text: strings.Repeat("a", 512), max: 512, want: strings.Repeat("a", 512)},
		{name: "over", text: strings.Repeat("a", 600), max: 512, want: strings.Repeat("a", 512)},
		{name: "multibyte", text: strings.Repeat("é", 600), max: 512, want: strings.Repeat("é", 512)},
		{name: "small max", text: "abcdef", max: 3, want: "abc"},
	} {
		if got := utils.TruncateRunes(tc.text, tc.max); got != tc.want {
			t.Errorf("%s: TruncateRunes = %q (%d runes), want %q (%d runes)",
				tc.name, got, len([]rune(got)), tc.want, len([]rune(tc.want)))
		}
	}
}
