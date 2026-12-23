package device_test

import (
	"testing"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/device"
)

func TestDescribe(t *testing.T) {
	cases := []struct {
		name     string
		ua       string
		wantType string
		wantPass bool
	}{
		{"empty", "", "unknown", true},
		{"blank", "   ", "unknown", true},
		{"desktop chrome", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36", "desktop", false},
		{"mobile safari", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1", "mobile", false},
		{"bot", "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)", "bot", false},
		{"tablet", "Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1", "tablet", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := device.Describe(tc.ua)
			if got.DeviceType != tc.wantType {
				t.Fatalf("DeviceType = %q, want %q (full: %+v)", got.DeviceType, tc.wantType, got)
			}
			if tc.wantPass && got.Browser != "" {
				t.Fatalf("unknown UA should have empty browser, got %+v", got)
			}
		})
	}
}

func TestDescribeDesktopBrowserFields(t *testing.T) {
	got := device.Describe("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36")
	if got.Browser == "" || got.OS == "" {
		t.Fatalf("expected parsed browser/os, got %+v", got)
	}
}
