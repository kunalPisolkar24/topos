package models_test

import (
	"testing"
	"time"

	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
)

func TestGenerateSlug(t *testing.T) {
	now := time.Date(2026, 12, 24, 10, 15, 30, 123456789, time.UTC)

	for name, tc := range map[string]struct {
		title string
		want  string
	}{
		"a plain title slugs and stamps": {
			title: "Shipping a GraphQL Gateway",
			want:  "shipping-a-graphql-gateway-20261224101530.123456789",
		},
		"punctuation collapses to single dashes": {
			title: "Hello,   World!! -- Again__Twice",
			want:  "hello-world-again-twice-20261224101530.123456789",
		},
		"unicode letters survive": {
			title: "Café Über",
			want:  "café-über-20261224101530.123456789",
		},
		"a punctuation-only title falls back": {
			title: "!!!",
			want:  "post-20261224101530.123456789",
		},
		"an empty title falls back": {
			title: "",
			want:  "post-20261224101530.123456789",
		},
		"a trailing dash is trimmed": {
			title: "Ends With Dash -",
			want:  "ends-with-dash-20261224101530.123456789",
		},
	} {
		t.Run(name, func(t *testing.T) {
			if got := postmodels.GenerateSlug(tc.title, now); got != tc.want {
				t.Errorf("GenerateSlug(%q) = %q, want %q", tc.title, got, tc.want)
			}
		})
	}
}

func TestGenerateSlugStampsInUTC(t *testing.T) {
	zone := time.FixedZone("UTC+2", 2*60*60)
	now := time.Date(2026, 12, 24, 12, 15, 30, 0, zone)

	want := "hello-20261224101530.000000000"
	if got := postmodels.GenerateSlug("Hello", now); got != want {
		t.Errorf("GenerateSlug = %q, want %q", got, want)
	}
}
