package keys_test

import (
	"strings"
	"testing"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
)

func TestKeyShapes(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"data", keys.DataKey("user:1"), "users:user:1"},
		{"user", keys.UserResource("u1"), "user:u1"},
		{"session", keys.SessionResource("s1"), "session:s1"},
		{"session epoch", keys.SessionEpochResource("u1"), "session_epoch:u1"},
		{"lock", keys.LockKey("user:1"), "users:lock:user:1"},
		{"miss", keys.MissKey("user:1"), "users:nf:user:1"},
		{"flight", keys.FlightKey("user", "user:1"), "users:flight:user:user:1"},
		{"rate limit", keys.RateLimitKey("u:abc", "write"), "users:rate_limit:u:abc:write"},
		{"geo", keys.GeoIPResource("1.2.3.4"), "geo:1.2.3.4"},
		{"touch", keys.SessionTouchResource("s1"), "session_touch:s1"},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s = %q, want %q", tc.name, tc.got, tc.want)
		}
	}
}

func TestEmailResourceHashesNormalized(t *testing.T) {
	a := keys.EmailResource("  Ada@Example.COM ")
	b := keys.EmailResource("ada@example.com")
	if a != b {
		t.Fatalf("normalized emails differ: %q vs %q", a, b)
	}
	if !strings.HasPrefix(a, "email:") {
		t.Fatalf("email resource = %q, want email: prefix", a)
	}
	if strings.Contains(a, "ada@example") {
		t.Fatalf("email resource leaks plaintext: %q", a)
	}
	if keys.EmailResource("other@example.com") == a {
		t.Fatal("different emails hash-collided unexpectedly")
	}
}
