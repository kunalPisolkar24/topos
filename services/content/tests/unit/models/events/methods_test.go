package models_test

import (
	"errors"
	"testing"
	"time"

	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
)

func TestClaimable(t *testing.T) {
	leaseExpiry := testNow.Add(time.Minute)
	for name, tc := range map[string]struct {
		mutate func(e *eventmodels.OutboxEvent)
		want   bool
	}{
		"a due pending event claims": {want: true},
		"a future pending event waits": {mutate: func(e *eventmodels.OutboxEvent) {
			e.NextAttemptAt = testNow.Add(time.Hour)
		}},
		"a claimed event with a lapsed lease claims": {mutate: func(e *eventmodels.OutboxEvent) {
			e.Status = eventmodels.OutboxStatusClaimed
			e.ClaimedBy = "relay-1"
			lapsed := testNow.Add(-time.Second)
			e.LeaseExpiresAt = &lapsed
		}, want: true},
		"a claimed event under lease waits": {mutate: func(e *eventmodels.OutboxEvent) {
			e.Status = eventmodels.OutboxStatusClaimed
			e.ClaimedBy = "relay-1"
			e.LeaseExpiresAt = &leaseExpiry
		}},
		"a published event never claims": {mutate: func(e *eventmodels.OutboxEvent) {
			e.Status = eventmodels.OutboxStatusPublished
			publishedAt := testNow
			e.PublishedAt = &publishedAt
		}},
		"a dead event never claims": {mutate: func(e *eventmodels.OutboxEvent) {
			e.Status = eventmodels.OutboxStatusDead
			e.Attempts = eventmodels.MaxAttempts
			e.LastError = "boom"
		}},
	} {
		t.Run(name, func(t *testing.T) {
			event := validPostEvent(t)
			if tc.mutate != nil {
				tc.mutate(&event)
			}
			if got := event.Claimable(testNow); got != tc.want {
				t.Errorf("Claimable(%v) = %v, want %v", testNow, got, tc.want)
			}
		})
	}
}

func TestMarkClaimedAndPublished(t *testing.T) {
	event := validPostEvent(t)

	event.MarkClaimed("relay-1", testNow, time.Minute)
	if event.Status != eventmodels.OutboxStatusClaimed || event.ClaimedBy != "relay-1" {
		t.Fatalf("after claim: status=%q claimedBy=%q, want CLAIMED/relay-1", event.Status, event.ClaimedBy)
	}
	if event.LeaseExpiresAt == nil || !event.LeaseExpiresAt.Equal(testNow.Add(time.Minute)) {
		t.Errorf("lease = %v, want %v", event.LeaseExpiresAt, testNow.Add(time.Minute))
	}
	if err := event.Validate(); err != nil {
		t.Fatalf("Validate() after claim = %v, want nil", err)
	}

	publishedAt := testNow.Add(2 * time.Second)
	event.MarkPublished(publishedAt)
	if event.Status != eventmodels.OutboxStatusPublished {
		t.Errorf("after publish: status = %q, want PUBLISHED", event.Status)
	}
	if event.PublishedAt == nil || !event.PublishedAt.Equal(publishedAt) {
		t.Errorf("published_at = %v, want %v", event.PublishedAt, publishedAt)
	}
	if event.ClaimedBy != "" || event.LeaseExpiresAt != nil {
		t.Errorf("claim fields after publish = (%q, %v), want cleared", event.ClaimedBy, event.LeaseExpiresAt)
	}
	if err := event.Validate(); err != nil {
		t.Errorf("Validate() after publish = %v, want nil", err)
	}
}

func TestMarkFailedReschedules(t *testing.T) {
	event := validPostEvent(t)
	event.MarkClaimed("relay-1", testNow, time.Minute)

	event.MarkFailed(errors.New("broker unavailable"), testNow)

	if event.Status != eventmodels.OutboxStatusPending {
		t.Errorf("status = %q, want PENDING", event.Status)
	}
	if event.Attempts != 1 {
		t.Errorf("attempts = %d, want 1", event.Attempts)
	}
	if event.LastError != "broker unavailable" {
		t.Errorf("last_error = %q, want the publish error", event.LastError)
	}
	if want := testNow.Add(eventmodels.Backoff(1)); !event.NextAttemptAt.Equal(want) {
		t.Errorf("next_attempt_at = %v, want %v", event.NextAttemptAt, want)
	}
	if event.ClaimedBy != "" || event.LeaseExpiresAt != nil {
		t.Errorf("claim fields after failure = (%q, %v), want cleared", event.ClaimedBy, event.LeaseExpiresAt)
	}
	if err := event.Validate(); err != nil {
		t.Errorf("Validate() after failure = %v, want nil", err)
	}
}

func TestMarkFailedSettlesDeadAtTheCap(t *testing.T) {
	event := validPostEvent(t)
	event.Attempts = eventmodels.MaxAttempts - 1
	event.MarkClaimed("relay-1", testNow, time.Minute)

	event.MarkFailed(errors.New("broker unavailable"), testNow)

	if event.Status != eventmodels.OutboxStatusDead {
		t.Errorf("status = %q, want DEAD", event.Status)
	}
	if event.Attempts != eventmodels.MaxAttempts {
		t.Errorf("attempts = %d, want %d", event.Attempts, eventmodels.MaxAttempts)
	}
	if err := event.Validate(); err != nil {
		t.Errorf("Validate() after settling dead = %v, want nil", err)
	}
}

func TestMarkFailedWithoutError(t *testing.T) {
	event := validPostEvent(t)
	event.MarkFailed(nil, testNow)
	if event.LastError != "publish failed" {
		t.Errorf("last_error = %q, want the fallback message", event.LastError)
	}
}

func TestResetForReplay(t *testing.T) {
	event := validPostEvent(t)
	event.Status = eventmodels.OutboxStatusDead
	event.Attempts = eventmodels.MaxAttempts
	event.LastError = "boom"
	event.ClaimedBy = "relay-1"
	lease := testNow.Add(time.Minute)
	event.LeaseExpiresAt = &lease

	event.ResetForReplay(testNow)

	if event.Status != eventmodels.OutboxStatusPending || event.Attempts != 0 || event.LastError != "" {
		t.Errorf("after reset: (%q, attempts %d, %q), want clean PENDING", event.Status, event.Attempts, event.LastError)
	}
	if event.ReplayCount != 1 {
		t.Errorf("replay_count = %d, want 1 after one reset", event.ReplayCount)
	}
	event.ResetForReplay(testNow)
	if event.ReplayCount != 2 {
		t.Errorf("replay_count = %d, want 2 after a second reset", event.ReplayCount)
	}
	if event.ClaimedBy != "" || event.LeaseExpiresAt != nil || event.PublishedAt != nil {
		t.Errorf("claim/publish fields after reset not cleared: (%q, %v, %v)", event.ClaimedBy, event.LeaseExpiresAt, event.PublishedAt)
	}
	if !event.NextAttemptAt.Equal(testNow) {
		t.Errorf("next_attempt_at = %v, want %v", event.NextAttemptAt, testNow)
	}
	if err := event.Validate(); err != nil {
		t.Errorf("Validate() after reset = %v, want nil", err)
	}
}

func TestBackoff(t *testing.T) {
	for attempts, want := range map[int]time.Duration{
		0:  eventmodels.BaseBackoff,
		1:  eventmodels.BaseBackoff,
		2:  2 * eventmodels.BaseBackoff,
		3:  4 * eventmodels.BaseBackoff,
		9:  256 * time.Second,
		10: eventmodels.MaxBackoff,
		25: eventmodels.MaxBackoff,
	} {
		if got := eventmodels.Backoff(attempts); got != want {
			t.Errorf("Backoff(%d) = %v, want %v", attempts, got, want)
		}
	}
}
