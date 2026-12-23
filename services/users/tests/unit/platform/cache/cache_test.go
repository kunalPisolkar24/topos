package cache_test

import (
	"context"
	"errors"
	"go.uber.org/zap"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/store"
)

func TestNullStore(t *testing.T) {
	ctx := context.Background()
	var null store.Null
	found, err := null.Get(ctx, "k", new(string))
	if err != nil || found {
		t.Fatalf("Null.Get = (%v, %v), want miss without error", found, err)
	}
	if err := null.Set(ctx, "k", "v", time.Minute); err != nil {
		t.Fatalf("Null.Set: %v", err)
	}
	if err := null.Delete(ctx, "k"); err != nil {
		t.Fatalf("Null.Delete: %v", err)
	}
}

func TestNullLimiter(t *testing.T) {
	decision, err := limiter.Null{}.Consume(context.Background(), "id", "write", 7)
	if err != nil || !decision.Allowed || decision.Limit != 7 || decision.Remaining != 7 {
		t.Fatalf("Null.Consume = (%+v, %v), want allowed echoing limit", decision, err)
	}
}

func TestNullLocker(t *testing.T) {
	ctx := context.Background()
	token, err := lock.Null{}.Acquire(ctx, "k", time.Minute)
	if err != nil || token != "null" {
		t.Fatalf("Null.Acquire = (%q, %v), want null token", token, err)
	}
	if err := (lock.Null{}).Release(ctx, "k", token); err != nil {
		t.Fatalf("Null.Release: %v", err)
	}
}

type fakeLocker struct {
	acquireErr error
	acquires   int
	releases   []string
}

func (f *fakeLocker) Acquire(context.Context, string, time.Duration) (string, error) {
	f.acquires++
	if f.acquireErr != nil {
		return "", f.acquireErr
	}
	return "token-1", nil
}

func (f *fakeLocker) Release(_ context.Context, _, token string) error {
	f.releases = append(f.releases, token)
	return nil
}

func TestExecuteRunsAndReleases(t *testing.T) {
	locker := &fakeLocker{}
	ran := false
	value, err := lock.Execute(context.Background(), locker, "k", lock.NewPolicy(time.Minute), zap.NewNop(), func(context.Context) (string, error) {
		ran = true
		return "done", nil
	})
	if err != nil || value != "done" || !ran {
		t.Fatalf("Execute = (%q, %v, ran=%v)", value, err, ran)
	}
	if len(locker.releases) != 1 || locker.releases[0] != "token-1" {
		t.Fatalf("releases = %v, want [token-1]", locker.releases)
	}
}

func TestExecutePropagatesFnErrorAndReleases(t *testing.T) {
	locker := &fakeLocker{}
	boom := errors.New("boom")
	_, err := lock.Execute(context.Background(), locker, "k", lock.NewPolicy(time.Minute), zap.NewNop(), func(context.Context) (string, error) {
		return "", boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("Execute error = %v, want boom", err)
	}
	if len(locker.releases) != 1 {
		t.Fatalf("releases = %v, want lock released despite fn error", locker.releases)
	}
}

func TestExecuteContendedRunsWithoutLock(t *testing.T) {
	locker := &fakeLocker{acquireErr: lock.ErrLockHeld}
	policy := lock.Policy{TTL: time.Minute, MaxAttempts: 3, BaseDelay: time.Millisecond, MaxDelay: 2 * time.Millisecond}
	ran := false
	_, err := lock.Execute(context.Background(), locker, "k", policy, zap.NewNop(), func(context.Context) (string, error) {
		ran = true
		return "ran", nil
	})
	if err != nil || !ran {
		t.Fatalf("Execute contended = (%v, ran=%v), want fn run without lock", err, ran)
	}
	if locker.acquires < 3 {
		t.Fatalf("acquire attempts = %d, want >= MaxAttempts", locker.acquires)
	}
}

func TestExecuteUnavailableRunsWithoutLock(t *testing.T) {
	locker := &fakeLocker{acquireErr: errors.New("redis down")}
	ran := false
	_, err := lock.Execute(context.Background(), locker, "k", lock.NewPolicy(time.Minute), zap.NewNop(), func(context.Context) (string, error) {
		ran = true
		return "ran", nil
	})
	if err != nil || !ran {
		t.Fatalf("Execute unavailable = (%v, ran=%v), want fn run", err, ran)
	}
}

func TestExecuteCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ran := false
	_, err := lock.Execute(ctx, &fakeLocker{}, "k", lock.NewPolicy(time.Minute), zap.NewNop(), func(context.Context) (string, error) {
		ran = true
		return "", nil
	})
	if !errors.Is(err, context.Canceled) || ran {
		t.Fatalf("Execute cancelled = (%v, ran=%v), want ctx error without running", err, ran)
	}
}

type failingReleaseLocker struct{ *fakeLocker }

func (failingReleaseLocker) Release(context.Context, string, string) error {
	return errors.New("release failed")
}

func TestExecuteReleaseFailureSwallowed(t *testing.T) {
	value, err := lock.Execute(context.Background(), failingReleaseLocker{fakeLocker: &fakeLocker{}}, "k", lock.NewPolicy(time.Minute), zap.NewNop(), func(context.Context) (string, error) {
		return "ran", nil
	})
	if err != nil || value != "ran" {
		t.Fatalf("Execute = (%q, %v), want result despite release failure", value, err)
	}
}

func TestExecuteJitterEdgePolicies(t *testing.T) {
	// BaseDelay 0 exercises the zero-delay jitter branch; MaxDelay 0 falls
	// back to the delay as its own bound.
	locker := &fakeLocker{acquireErr: lock.ErrLockHeld}
	policy := lock.Policy{TTL: time.Minute, MaxAttempts: 2, BaseDelay: 0, MaxDelay: 0}
	ran := false
	_, err := lock.Execute(context.Background(), locker, "k", policy, zap.NewNop(), func(context.Context) (string, error) {
		ran = true
		return "", nil
	})
	if err != nil || !ran {
		t.Fatalf("Execute zero-delay policy = (%v, ran=%v), want fallback run", err, ran)
	}
}

func TestExecuteCancelDuringBackoff(t *testing.T) {
	locker := &fakeLocker{acquireErr: lock.ErrLockHeld}
	policy := lock.Policy{TTL: time.Minute, MaxAttempts: 10, BaseDelay: 5 * time.Second, MaxDelay: 5 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	ran := false
	_, err := lock.Execute(ctx, locker, "k", policy, zap.NewNop(), func(context.Context) (string, error) {
		ran = true
		return "", nil
	})
	if !errors.Is(err, context.DeadlineExceeded) || ran {
		t.Fatalf("Execute cancelled = (%v, ran=%v), want deadline without running", err, ran)
	}
}

type flakyLocker struct {
	failures int
}

func (f *flakyLocker) Acquire(context.Context, string, time.Duration) (string, error) {
	if f.failures > 0 {
		f.failures--
		return "", lock.ErrLockHeld
	}
	return "token-after-retry", nil
}

func (f *flakyLocker) Release(context.Context, string, string) error { return nil }

func TestExecuteRetriesUntilAcquired(t *testing.T) {
	locker := &flakyLocker{failures: 1}
	policy := lock.Policy{TTL: time.Minute, MaxAttempts: 5, MaxDelay: 2 * time.Millisecond}
	ran := false
	value, err := lock.Execute(context.Background(), locker, "k", policy, zap.NewNop(), func(context.Context) (string, error) {
		ran = true
		return "ok", nil
	})
	if err != nil || value != "ok" || !ran {
		t.Fatalf("Execute retry = (%q, %v, ran=%v), want acquired on retry", value, err, ran)
	}
}
