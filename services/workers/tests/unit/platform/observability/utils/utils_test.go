package utils_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/observability/utils"
)

type fakeProvider struct {
	flushErr    error
	shutdownErr error
	deadline    time.Time
	hasDeadline bool
}

func (f *fakeProvider) ForceFlush(ctx context.Context) error {
	f.deadline, f.hasDeadline = ctx.Deadline()
	return f.flushErr
}

func (f *fakeProvider) Shutdown(ctx context.Context) error {
	f.deadline, f.hasDeadline = ctx.Deadline()
	return f.shutdownErr
}

func checkDeadline(t *testing.T, provider *fakeProvider) {
	t.Helper()
	if !provider.hasDeadline {
		t.Fatal("provider context has no deadline")
	}
	remaining := time.Until(provider.deadline)
	if remaining <= 0 || remaining > utils.FlushTimeout {
		t.Fatalf("deadline is %v away, want within FlushTimeout %v", remaining, utils.FlushTimeout)
	}
}

func TestFlush(t *testing.T) {
	provider := &fakeProvider{}
	if err := utils.Flush(context.Background(), provider); err != nil {
		t.Fatal(err)
	}
	checkDeadline(t, provider)

	sentinel := errors.New("flush failed")
	provider = &fakeProvider{flushErr: sentinel}
	if err := utils.Flush(context.Background(), provider); !errors.Is(err, sentinel) {
		t.Fatalf("Flush error = %v, want %v", err, sentinel)
	}
	checkDeadline(t, provider)
}

func TestShutdown(t *testing.T) {
	provider := &fakeProvider{}
	if err := utils.Shutdown(context.Background(), provider); err != nil {
		t.Fatal(err)
	}
	checkDeadline(t, provider)

	sentinel := errors.New("shutdown failed")
	provider = &fakeProvider{shutdownErr: sentinel}
	if err := utils.Shutdown(context.Background(), provider); !errors.Is(err, sentinel) {
		t.Fatalf("Shutdown error = %v, want %v", err, sentinel)
	}
	checkDeadline(t, provider)
}
