package util_test

import (
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/util"
)

func TestSpreadTTLBounds(t *testing.T) {
	for _, ttl := range []time.Duration{time.Minute, time.Hour} {
		for range 100 {
			got := util.SpreadTTL(ttl, 15)
			if got < ttl || got > ttl+ttl*15/100 {
				t.Fatalf("SpreadTTL(%v, 15) = %v, want within [%v, %v]", ttl, got, ttl, ttl+ttl*15/100)
			}
		}
	}
}

func TestSpreadTTLPassthrough(t *testing.T) {
	if got := util.SpreadTTL(0, 15); got != 0 {
		t.Fatalf("SpreadTTL(0, 15) = %v, want 0", got)
	}
	if got := util.SpreadTTL(-time.Minute, 15); got != -time.Minute {
		t.Fatalf("SpreadTTL(-1m, 15) = %v, want -1m", got)
	}
	if got := util.SpreadTTL(time.Nanosecond, 15); got != time.Nanosecond {
		t.Fatalf("SpreadTTL(1ns, 15) = %v, want 1ns (spread too small to express)", got)
	}
}

func TestJitterDownBounds(t *testing.T) {
	for range 100 {
		if got := util.JitterDown(100*time.Millisecond, 250*time.Millisecond); got < 0 || got > 100*time.Millisecond {
			t.Fatalf("JitterDown(100ms, 250ms) = %v, want within [0, 100ms]", got)
		}
		if got := util.JitterDown(250*time.Millisecond, 100*time.Millisecond); got < 0 || got > 100*time.Millisecond {
			t.Fatalf("JitterDown(250ms, 100ms) = %v, want within [0, 100ms]", got)
		}
		if got := util.JitterDown(50*time.Millisecond, 0); got < 0 || got > 50*time.Millisecond {
			t.Fatalf("JitterDown(50ms, 0) = %v, want within [0, 50ms]", got)
		}
	}
}

func TestJitterDownPassthrough(t *testing.T) {
	if got := util.JitterDown(0, time.Second); got != 0 {
		t.Fatalf("JitterDown(0, 1s) = %v, want 0", got)
	}
	if got := util.JitterDown(-time.Second, time.Second); got != 0 {
		t.Fatalf("JitterDown(-1s, 1s) = %v, want 0", got)
	}
}
