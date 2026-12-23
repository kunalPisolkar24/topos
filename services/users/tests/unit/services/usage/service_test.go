package usage_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	usagemodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/usage"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	usageservice "github.com/kunalPisolkar24/detectAI/services/users/internal/services/usage"
)

var testUserID = uuid.MustParse("11111111-1111-1111-1111-111111111111")

type fakeCounter struct {
	daily        int
	total        int64
	getErr       error
	consumeErr   error
	getCalls     int
	consumeCalls int
	lastLimit    int
	lastDay      time.Time
}

func (f *fakeCounter) GetUsage(_ context.Context, _ uuid.UUID, day time.Time, limit int) (usagemodels.Usage, error) {
	f.getCalls++
	f.lastLimit = limit
	f.lastDay = day
	if f.getErr != nil {
		return usagemodels.Usage{}, f.getErr
	}
	remaining := -1
	if limit > 0 {
		remaining = limit - f.daily
		if remaining < 0 {
			remaining = 0
		}
	}
	return usagemodels.Usage{UsageDay: day, DailyCount: f.daily, TotalCount: f.total, Remaining: remaining}, nil
}

func (f *fakeCounter) ConsumeUsage(_ context.Context, _ uuid.UUID, day time.Time, limit int) (usagemodels.UsageDecision, error) {
	f.consumeCalls++
	f.lastLimit = limit
	f.lastDay = day
	if f.consumeErr != nil {
		return usagemodels.UsageDecision{}, f.consumeErr
	}
	allowed := limit <= 0 || f.daily < limit
	if allowed {
		f.daily++
		f.total++
	}
	return usagemodels.UsageDecision{Allowed: allowed, UsageDay: day, DailyCount: f.daily, TotalCount: f.total}, nil
}

type recordingTelemetry struct {
	observability.NullTelemetry
	refusals int
	charges  []bool
}

func (r *recordingTelemetry) RecordUsageRefusal() { r.refusals++ }

func (r *recordingTelemetry) RecordUsageCharge(premium bool) { r.charges = append(r.charges, premium) }

func TestUsageRecording(t *testing.T) {
	ctx := context.Background()

	recorder := &recordingTelemetry{}
	svc := usageservice.NewService(usageservice.Dependencies{Counter: &fakeCounter{daily: 100}, DailyLimit: 100, Telemetry: recorder})
	if err := svc.Check(ctx, testUserID); !errors.Is(err, services.ErrLimitExceeded) {
		t.Fatalf("Check error = %v, want ErrLimitExceeded", err)
	}
	if recorder.refusals != 1 {
		t.Fatalf("refusals = %d, want 1", recorder.refusals)
	}

	freeRecorder := &recordingTelemetry{}
	freeSvc := usageservice.NewService(usageservice.Dependencies{Counter: &fakeCounter{}, DailyLimit: 100, Telemetry: freeRecorder})
	freeSvc.Charge(ctx, testUserID)
	if len(freeRecorder.charges) != 1 || freeRecorder.charges[0] {
		t.Fatalf("free charges = %v, want [false]", freeRecorder.charges)
	}
}

func TestCheckRefusesWhenExhausted(t *testing.T) {
	counter := &fakeCounter{daily: 100}
	svc := usageservice.NewService(usageservice.Dependencies{Counter: counter, DailyLimit: 100, Telemetry: observability.NullTelemetry{}})

	if err := svc.Check(context.Background(), testUserID); !errors.Is(err, services.ErrLimitExceeded) {
		t.Fatalf("Check error = %v, want ErrLimitExceeded", err)
	}
}

func TestCheckFailsOpen(t *testing.T) {
	boom := errors.New("db down")

	t.Run("counter error", func(t *testing.T) {
		svc := usageservice.NewService(usageservice.Dependencies{Counter: &fakeCounter{getErr: boom}, DailyLimit: 100, Telemetry: observability.NullTelemetry{}})
		if err := svc.Check(context.Background(), testUserID); err != nil {
			t.Fatalf("Check: %v", err)
		}
	})
}

func TestCharge(t *testing.T) {
	t.Run("free user charged at configured limit", func(t *testing.T) {
		counter := &fakeCounter{}
		svc := usageservice.NewService(usageservice.Dependencies{Counter: counter, DailyLimit: 100, Telemetry: observability.NullTelemetry{}})
		svc.Charge(context.Background(), testUserID)
		if counter.consumeCalls != 1 || counter.lastLimit != 100 || counter.daily != 1 {
			t.Fatalf("calls=%d limit=%d daily=%d", counter.consumeCalls, counter.lastLimit, counter.daily)
		}
	})

	t.Run("counter error swallowed", func(t *testing.T) {
		counter := &fakeCounter{consumeErr: errors.New("db down")}
		svc := usageservice.NewService(usageservice.Dependencies{Counter: counter, DailyLimit: 100, Telemetry: observability.NullTelemetry{}})
		svc.Charge(context.Background(), testUserID)
		if counter.consumeCalls != 1 {
			t.Fatalf("consume calls = %d, want 1", counter.consumeCalls)
		}
	})
}

func TestUsageView(t *testing.T) {
	t.Run("free user", func(t *testing.T) {
		counter := &fakeCounter{daily: 30, total: 130}
		svc := usageservice.NewService(usageservice.Dependencies{Counter: counter, DailyLimit: 100, Telemetry: observability.NullTelemetry{}})
		view, err := svc.Usage(context.Background(), testUserID)
		if err != nil {
			t.Fatalf("Usage: %v", err)
		}
		want := services.UsageView{DailyCount: 30, TotalCount: 130, Remaining: 70, DailyLimit: 100, Premium: false}
		if view != want {
			t.Fatalf("view = %+v, want %+v", view, want)
		}
	})

	t.Run("counter error surfaces", func(t *testing.T) {
		svc := usageservice.NewService(usageservice.Dependencies{Counter: &fakeCounter{getErr: errors.New("db down")}, DailyLimit: 100, Telemetry: observability.NullTelemetry{}})
		if _, err := svc.Usage(context.Background(), testUserID); err == nil {
			t.Fatal("Usage error = nil, want error")
		}
	})
}

func TestDayIsTodayUTC(t *testing.T) {
	counter := &fakeCounter{}
	svc := usageservice.NewService(usageservice.Dependencies{Counter: counter, DailyLimit: 100, Telemetry: observability.NullTelemetry{}})
	svc.Charge(context.Background(), testUserID)

	now := time.Now().UTC()
	want := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if !counter.lastDay.Equal(want) {
		t.Fatalf("day = %s, want %s", counter.lastDay, want)
	}
}

func TestCheckUnlimitedSkipsCounter(t *testing.T) {
	counter := &fakeCounter{daily: 9999}
	svc := usageservice.NewService(usageservice.Dependencies{Counter: counter, DailyLimit: 0, Telemetry: observability.NullTelemetry{}})
	if err := svc.Check(context.Background(), testUserID); err != nil {
		t.Fatalf("Check unlimited: %v", err)
	}
	if counter.getCalls != 0 {
		t.Fatalf("GetUsage calls = %d, want 0 when unlimited", counter.getCalls)
	}
}
