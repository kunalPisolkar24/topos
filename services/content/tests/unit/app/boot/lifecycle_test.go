package boot_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/app/boot"
)

func TestLifecycleDrainInRegistrationOrder(t *testing.T) {
	lifecycle := boot.NewLifecycle(zap.NewNop())
	var order []string
	lifecycle.Add("telemetry", 15*time.Second, func(ctx context.Context) error {
		order = append(order, "telemetry")
		deadline, ok := ctx.Deadline()
		if !ok {
			t.Error("telemetry closer received no deadline")
		} else if remaining := time.Until(deadline); remaining > 15*time.Second || remaining < 14*time.Second {
			t.Errorf("telemetry budget = %v; want about 15s", remaining)
		}
		return nil
	})
	lifecycle.Add("mongo", 5*time.Second, func(ctx context.Context) error {
		order = append(order, "mongo")
		deadline, ok := ctx.Deadline()
		if !ok {
			t.Error("mongo closer received no deadline")
		} else if remaining := time.Until(deadline); remaining > 5*time.Second {
			t.Errorf("mongo budget = %v; want at most 5s", remaining)
		}
		return nil
	})

	lifecycle.Drain()

	if got := strings.Join(order, ","); got != "telemetry,mongo" {
		t.Fatalf("drain order = %q; want %q", got, "telemetry,mongo")
	}
}

func TestLifecycleDrainLogsFailureAndContinues(t *testing.T) {
	core, logs := observer.New(zapcore.ErrorLevel)
	lifecycle := boot.NewLifecycle(zap.New(core))
	called := false
	lifecycle.Add("observability drain incomplete", time.Second, func(context.Context) error {
		return errors.New("boom")
	})
	lifecycle.Add("redis disconnect", time.Second, func(context.Context) error {
		called = true
		return nil
	})

	lifecycle.Drain()

	if !called {
		t.Fatal("a failing closer blocked the next one")
	}
	entries := logs.FilterMessage("observability drain incomplete").All()
	if len(entries) != 1 {
		t.Fatalf("drain failure entries = %d, want exactly one", len(entries))
	}
	if got := entries[0].ContextMap()["error"]; got != "boom" {
		t.Errorf("error field = %v, want %q", got, "boom")
	}
}
