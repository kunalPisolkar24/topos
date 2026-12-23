package payments_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	paymentmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/payments"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/paddle"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/services"
	paymentsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/payments"
)

type recordingPaddle struct {
	fakePaddle
	results           map[string]paddle.Subscription
	calls             []string
	cancelEffective   string
	pauseEffective    string
	pauseResumeAt     time.Time
	pauseOnResume     string
	resumeEffective   string
	resumeOnResume    string
	addressResult     paddle.Address
	addressUpdate     paddle.AddressUpdate
	addressCustomerID string
	addressID         string
}

func (f *recordingPaddle) result(op string) (paddle.Subscription, error) {
	f.calls = append(f.calls, op)
	if f.err != nil {
		return paddle.Subscription{}, f.err
	}
	return f.results[op], nil
}

func (f *recordingPaddle) CancelSubscription(_ context.Context, _, _, effectiveFrom string) (paddle.Subscription, error) {
	f.cancelEffective = effectiveFrom
	return f.result("cancel")
}

func (f *recordingPaddle) PauseSubscription(_ context.Context, _, _, effectiveFrom string, resumeAt time.Time, onResume string) (paddle.Subscription, error) {
	f.pauseEffective = effectiveFrom
	f.pauseResumeAt = resumeAt
	f.pauseOnResume = onResume
	return f.result("pause")
}

func (f *recordingPaddle) ResumeSubscription(_ context.Context, _, _, effectiveFrom, onResume string) (paddle.Subscription, error) {
	f.resumeEffective = effectiveFrom
	f.resumeOnResume = onResume
	return f.result("resume")
}

func (f *recordingPaddle) RemoveScheduledChange(context.Context, string, string) (paddle.Subscription, error) {
	return f.result("remove")
}

func (f *recordingPaddle) UpdateAddress(_ context.Context, _, customerID, addressID string, update paddle.AddressUpdate) (paddle.Address, error) {
	f.calls = append(f.calls, "update_address")
	f.addressCustomerID = customerID
	f.addressID = addressID
	f.addressUpdate = update
	if f.err != nil {
		return paddle.Address{}, f.err
	}
	return f.addressResult, nil
}

func nullStr(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func nullTime(value time.Time) sql.NullTime {
	return sql.NullTime{Time: value, Valid: !value.IsZero()}
}

func seedSub(repo *fakeRepo, sub paymentmodels.PaymentSubscription) {
	repo.subscriptions[subscriptionKey(sub.Environment, sub.SubscriptionID)] = sub
}

func baseSub(userID uuid.UUID, status string, now time.Time) paymentmodels.PaymentSubscription {
	return paymentmodels.PaymentSubscription{
		Environment:        "production",
		SubscriptionID:     "sub_1",
		UserID:             userID,
		Status:             status,
		CurrentPeriodStart: nullTime(now.Add(-15 * 24 * time.Hour)),
		CurrentPeriodEnd:   nullTime(now.Add(15 * 24 * time.Hour)),
		NextBilledAt:       nullTime(now.Add(15 * 24 * time.Hour)),
		LastOccurredAt:     now,
	}
}

func TestCancelSubscriptionOptions(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()
	periodEnd := now.Add(15 * 24 * time.Hour)

	t.Run("next billing period schedules cancel", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "active", now))
		client := &recordingPaddle{results: map[string]paddle.Subscription{
			"cancel": {Status: "active", ScheduledChange: &paddle.ScheduledChange{Action: "cancel", EffectiveAt: periodEnd}},
		}}
		svc := newReadService(repo, client)
		view, err := svc.CancelSubscription(ctx, userID, services.EffectiveFromNextBillingPeriod)
		if err != nil {
			t.Fatalf("cancel: %v", err)
		}
		if client.cancelEffective != paddle.EffectiveNextBillingPeriod {
			t.Fatalf("effective = %q, want %q", client.cancelEffective, paddle.EffectiveNextBillingPeriod)
		}
		sub := view.Subscription
		if sub == nil || sub.Status != "active" || sub.ScheduledAction.String != "cancel" ||
			!sub.ScheduledEffectiveAt.Valid || !sub.ScheduledEffectiveAt.Time.Equal(periodEnd) ||
			!sub.CancelRequestedAt.Valid {
			t.Fatalf("view = %+v, want active with scheduled cancel", sub)
		}
	})

	t.Run("immediately cancels now", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "active", now))
		client := &recordingPaddle{results: map[string]paddle.Subscription{
			"cancel": {Status: "canceled", CanceledAt: now},
		}}
		svc := newReadService(repo, client)
		view, err := svc.CancelSubscription(ctx, userID, services.EffectiveFromImmediately)
		if err != nil {
			t.Fatalf("cancel: %v", err)
		}
		if client.cancelEffective != paddle.EffectiveImmediately {
			t.Fatalf("effective = %q, want %q", client.cancelEffective, paddle.EffectiveImmediately)
		}
		sub := view.Subscription
		if sub == nil || sub.Status != "canceled" || !sub.CanceledAt.Valid || sub.ScheduledAction.Valid {
			t.Fatalf("view = %+v, want canceled without scheduled action", sub)
		}
	})

	t.Run("paused can only cancel immediately", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "paused", now))
		client := &recordingPaddle{}
		svc := newReadService(repo, client)
		if _, err := svc.CancelSubscription(ctx, userID, services.EffectiveFromNextBillingPeriod); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("paused next-period cancel error = %v, want ErrInvalidInput", err)
		}
		if len(client.calls) != 0 {
			t.Fatalf("paddle calls = %v, want none", client.calls)
		}
	})

	t.Run("scheduled change locks cancel", func(t *testing.T) {
		repo := newFakeRepo()
		sub := baseSub(userID, "active", now)
		sub.ScheduledAction = nullStr("cancel")
		sub.ScheduledEffectiveAt = nullTime(periodEnd)
		seedSub(repo, sub)
		client := &recordingPaddle{}
		svc := newReadService(repo, client)
		if _, err := svc.CancelSubscription(ctx, userID, services.EffectiveFromImmediately); !errors.Is(err, paymentsvc.ErrSubscriptionLocked) {
			t.Fatalf("locked cancel error = %v, want ErrSubscriptionLocked", err)
		}
		if len(client.calls) != 0 {
			t.Fatalf("paddle calls = %v, want none", client.calls)
		}
	})

	t.Run("already canceled is idempotent", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "canceled", now))
		client := &recordingPaddle{}
		svc := newReadService(repo, client)
		view, err := svc.CancelSubscription(ctx, userID, services.EffectiveFromNextBillingPeriod)
		if err != nil || view.Subscription == nil || view.Subscription.Status != "canceled" {
			t.Fatalf("cancel = (%+v, %v), want canceled view", view.Subscription, err)
		}
		if len(client.calls) != 0 {
			t.Fatalf("paddle calls = %v, want none", client.calls)
		}
	})

	t.Run("no subscription is not found", func(t *testing.T) {
		svc := newReadService(newFakeRepo(), &recordingPaddle{})
		if _, err := svc.CancelSubscription(ctx, userID, services.EffectiveFromNextBillingPeriod); !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("error = %v, want ErrNotFound", err)
		}
	})

	t.Run("paddle errors map", func(t *testing.T) {
		cases := []struct {
			name string
			err  error
			want error
		}{
			{"conflict locks", models.ErrConflict, paymentsvc.ErrSubscriptionLocked},
			{"not found locks", models.ErrNotFound, paymentsvc.ErrSubscriptionLocked},
			{"bad request invalid", models.ErrInvalidArgument, services.ErrInvalidInput},
			{"unavailable", models.ErrUnavailable, models.ErrUnavailable},
		}
		for _, tc := range cases {
			repo := newFakeRepo()
			seedSub(repo, baseSub(userID, "active", now))
			client := &recordingPaddle{}
			client.err = tc.err
			svc := newReadService(repo, client)
			if _, err := svc.CancelSubscription(ctx, userID, services.EffectiveFromNextBillingPeriod); !errors.Is(err, tc.want) {
				t.Fatalf("%s: error = %v, want %v", tc.name, err, tc.want)
			}
		}
	})
}

func TestPauseSubscriptionOptions(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()
	periodEnd := now.Add(15 * 24 * time.Hour)
	resumeAt := periodEnd.Add(30 * 24 * time.Hour)

	t.Run("period-end pause with resume date", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "active", now))
		client := &recordingPaddle{results: map[string]paddle.Subscription{
			"pause": {Status: "active", ScheduledChange: &paddle.ScheduledChange{Action: "pause", EffectiveAt: periodEnd, ResumeAt: resumeAt}},
		}}
		svc := newReadService(repo, client)
		view, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{
			EffectiveFrom: services.EffectiveFromNextBillingPeriod,
			ResumeAt:      resumeAt,
			OnResume:      services.OnResumeContinueExistingBillingPeriod,
		})
		if err != nil {
			t.Fatalf("pause: %v", err)
		}
		if client.pauseEffective != paddle.EffectiveNextBillingPeriod || !client.pauseResumeAt.Equal(resumeAt) ||
			client.pauseOnResume != paddle.OnResumeContinueExistingBillingPeriod {
			t.Fatalf("paddle args = (%q, %v, %q)", client.pauseEffective, client.pauseResumeAt, client.pauseOnResume)
		}
		sub := view.Subscription
		if sub == nil || sub.ScheduledAction.String != "pause" || !sub.ScheduledResumeAt.Valid ||
			!sub.ScheduledResumeAt.Time.Equal(resumeAt) {
			t.Fatalf("view = %+v, want scheduled pause with resume date", sub)
		}
	})

	t.Run("immediate indefinite pause", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "active", now))
		client := &recordingPaddle{results: map[string]paddle.Subscription{
			"pause": {Status: "paused", PausedAt: now},
		}}
		svc := newReadService(repo, client)
		view, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{EffectiveFrom: services.EffectiveFromImmediately})
		if err != nil {
			t.Fatalf("pause: %v", err)
		}
		if client.pauseEffective != paddle.EffectiveImmediately || !client.pauseResumeAt.IsZero() {
			t.Fatalf("paddle args = (%q, %v)", client.pauseEffective, client.pauseResumeAt)
		}
		if view.Subscription == nil || view.Subscription.Status != "paused" || !view.Subscription.PausedAt.Valid {
			t.Fatalf("view = %+v, want paused", view.Subscription)
		}
	})

	t.Run("past resume date rejected", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "active", now))
		client := &recordingPaddle{}
		svc := newReadService(repo, client)
		_, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{
			EffectiveFrom: services.EffectiveFromNextBillingPeriod,
			ResumeAt:      now.Add(-time.Hour),
		})
		if !errors.Is(err, services.ErrInvalidInput) || len(client.calls) != 0 {
			t.Fatalf("error = %v calls = %v, want ErrInvalidInput and no calls", err, client.calls)
		}
	})

	t.Run("resume date before period end rejected for period-end pause", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "active", now))
		client := &recordingPaddle{}
		svc := newReadService(repo, client)
		_, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{
			EffectiveFrom: services.EffectiveFromNextBillingPeriod,
			ResumeAt:      now.Add(24 * time.Hour),
		})
		if !errors.Is(err, services.ErrInvalidInput) || len(client.calls) != 0 {
			t.Fatalf("error = %v calls = %v, want ErrInvalidInput and no calls", err, client.calls)
		}
	})

	t.Run("past due cannot continue existing period on resume", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "past_due", now))
		client := &recordingPaddle{}
		svc := newReadService(repo, client)
		_, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{
			EffectiveFrom: services.EffectiveFromNextBillingPeriod,
			OnResume:      services.OnResumeContinueExistingBillingPeriod,
		})
		if !errors.Is(err, services.ErrInvalidInput) || len(client.calls) != 0 {
			t.Fatalf("error = %v calls = %v, want ErrInvalidInput and no calls", err, client.calls)
		}
	})

	t.Run("already paused is idempotent without resume date", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "paused", now))
		client := &recordingPaddle{}
		svc := newReadService(repo, client)
		view, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{EffectiveFrom: services.EffectiveFromImmediately})
		if err != nil || view.Subscription == nil || view.Subscription.Status != "paused" || len(client.calls) != 0 {
			t.Fatalf("pause = (%+v, %v) calls = %v, want paused view without calls", view.Subscription, err, client.calls)
		}
	})

	t.Run("scheduled pause same resume date is idempotent, different locks", func(t *testing.T) {
		repo := newFakeRepo()
		sub := baseSub(userID, "active", now)
		sub.ScheduledAction = nullStr("pause")
		sub.ScheduledEffectiveAt = nullTime(periodEnd)
		sub.ScheduledResumeAt = nullTime(resumeAt)
		seedSub(repo, sub)
		client := &recordingPaddle{}
		svc := newReadService(repo, client)
		if _, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{ResumeAt: resumeAt}); err != nil {
			t.Fatalf("same-date pause: %v", err)
		}
		if _, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{ResumeAt: resumeAt.Add(24 * time.Hour)}); !errors.Is(err, paymentsvc.ErrSubscriptionLocked) {
			t.Fatalf("different-date pause error = %v, want ErrSubscriptionLocked", err)
		}
		if len(client.calls) != 0 {
			t.Fatalf("paddle calls = %v, want none", client.calls)
		}
	})

	t.Run("scheduled cancel and canceled lock pause", func(t *testing.T) {
		for name, mutate := range map[string]func(*paymentmodels.PaymentSubscription){
			"scheduled cancel": func(sub *paymentmodels.PaymentSubscription) {
				sub.ScheduledAction = nullStr("cancel")
				sub.ScheduledEffectiveAt = nullTime(periodEnd)
			},
			"canceled": func(sub *paymentmodels.PaymentSubscription) { sub.Status = "canceled" },
		} {
			repo := newFakeRepo()
			sub := baseSub(userID, "active", now)
			mutate(&sub)
			seedSub(repo, sub)
			client := &recordingPaddle{}
			svc := newReadService(repo, client)
			if _, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{}); !errors.Is(err, paymentsvc.ErrSubscriptionLocked) {
				t.Fatalf("%s: error = %v, want ErrSubscriptionLocked", name, err)
			}
			if len(client.calls) != 0 {
				t.Fatalf("%s: paddle calls = %v, want none", name, client.calls)
			}
		}
	})
}

func TestResumeSubscriptionOptions(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()
	periodEnd := now.Add(15 * 24 * time.Hour)

	t.Run("paused resumes immediately with new period", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "paused", now))
		client := &recordingPaddle{results: map[string]paddle.Subscription{
			"resume": {Status: "active", CurrentPeriodStart: now, CurrentPeriodEnd: now.Add(30 * 24 * time.Hour)},
		}}
		svc := newReadService(repo, client)
		view, err := svc.ResumeSubscription(ctx, userID, services.ResumeOptions{Immediate: true})
		if err != nil {
			t.Fatalf("resume: %v", err)
		}
		if client.resumeEffective != paddle.EffectiveImmediately || client.resumeOnResume != paddle.OnResumeStartNewBillingPeriod {
			t.Fatalf("paddle args = (%q, %q)", client.resumeEffective, client.resumeOnResume)
		}
		if view.Subscription == nil || view.Subscription.Status != "active" || view.Subscription.PausedAt.Valid {
			t.Fatalf("view = %+v, want active without paused_at", view.Subscription)
		}
	})

	t.Run("paused schedules resume date continuing period", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "paused", now))
		at := now.Add(5 * 24 * time.Hour)
		client := &recordingPaddle{results: map[string]paddle.Subscription{
			"resume": {Status: "paused", ScheduledChange: &paddle.ScheduledChange{Action: "resume", EffectiveAt: at}},
		}}
		svc := newReadService(repo, client)
		view, err := svc.ResumeSubscription(ctx, userID, services.ResumeOptions{
			At:       at,
			OnResume: services.OnResumeContinueExistingBillingPeriod,
		})
		if err != nil {
			t.Fatalf("resume: %v", err)
		}
		if client.resumeEffective != at.UTC().Format(time.RFC3339) {
			t.Fatalf("effective = %q, want %q", client.resumeEffective, at.UTC().Format(time.RFC3339))
		}
		if view.Subscription == nil || view.Subscription.ScheduledAction.String != "resume" {
			t.Fatalf("view = %+v, want scheduled resume", view.Subscription)
		}
	})

	t.Run("continue existing beyond period end rejected", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "paused", now))
		client := &recordingPaddle{}
		svc := newReadService(repo, client)
		_, err := svc.ResumeSubscription(ctx, userID, services.ResumeOptions{
			At:       periodEnd.Add(24 * time.Hour),
			OnResume: services.OnResumeContinueExistingBillingPeriod,
		})
		if !errors.Is(err, services.ErrInvalidInput) || len(client.calls) != 0 {
			t.Fatalf("error = %v calls = %v, want ErrInvalidInput and no calls", err, client.calls)
		}
	})

	t.Run("paused with scheduled resume can move the date", func(t *testing.T) {
		repo := newFakeRepo()
		sub := baseSub(userID, "paused", now)
		sub.ScheduledAction = nullStr("resume")
		sub.ScheduledEffectiveAt = nullTime(now.Add(7 * 24 * time.Hour))
		seedSub(repo, sub)
		at := now.Add(10 * 24 * time.Hour)
		client := &recordingPaddle{results: map[string]paddle.Subscription{
			"resume": {Status: "paused", ScheduledChange: &paddle.ScheduledChange{Action: "resume", EffectiveAt: at}},
		}}
		svc := newReadService(repo, client)
		if _, err := svc.ResumeSubscription(ctx, userID, services.ResumeOptions{At: at}); err != nil {
			t.Fatalf("resume: %v", err)
		}
		if client.resumeEffective != at.UTC().Format(time.RFC3339) {
			t.Fatalf("effective = %q, want %q", client.resumeEffective, at.UTC().Format(time.RFC3339))
		}
	})

	t.Run("active scheduled pause changes resume date only by date", func(t *testing.T) {
		repo := newFakeRepo()
		sub := baseSub(userID, "active", now)
		sub.ScheduledAction = nullStr("pause")
		sub.ScheduledEffectiveAt = nullTime(periodEnd)
		sub.ScheduledResumeAt = nullTime(periodEnd.Add(30 * 24 * time.Hour))
		seedSub(repo, sub)
		newResume := periodEnd.Add(60 * 24 * time.Hour)
		client := &recordingPaddle{results: map[string]paddle.Subscription{
			"resume": {Status: "active", ScheduledChange: &paddle.ScheduledChange{Action: "pause", EffectiveAt: periodEnd, ResumeAt: newResume}},
		}}
		svc := newReadService(repo, client)
		if _, err := svc.ResumeSubscription(ctx, userID, services.ResumeOptions{Immediate: true}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("immediate resume error = %v, want ErrInvalidInput", err)
		}
		view, err := svc.ResumeSubscription(ctx, userID, services.ResumeOptions{At: newResume})
		if err != nil {
			t.Fatalf("resume: %v", err)
		}
		if view.Subscription == nil || !view.Subscription.ScheduledResumeAt.Valid ||
			!view.Subscription.ScheduledResumeAt.Time.Equal(newResume) {
			t.Fatalf("view = %+v, want updated resume date", view.Subscription)
		}
	})

	t.Run("unsupported states lock", func(t *testing.T) {
		cases := map[string]func(*paymentmodels.PaymentSubscription){
			"active unscheduled": func(*paymentmodels.PaymentSubscription) {},
			"scheduled cancel": func(sub *paymentmodels.PaymentSubscription) {
				sub.ScheduledAction = nullStr("cancel")
				sub.ScheduledEffectiveAt = nullTime(periodEnd)
			},
			"canceled": func(sub *paymentmodels.PaymentSubscription) { sub.Status = "canceled" },
		}
		for name, mutate := range cases {
			repo := newFakeRepo()
			sub := baseSub(userID, "active", now)
			mutate(&sub)
			seedSub(repo, sub)
			client := &recordingPaddle{}
			svc := newReadService(repo, client)
			if _, err := svc.ResumeSubscription(ctx, userID, services.ResumeOptions{Immediate: true}); !errors.Is(err, paymentsvc.ErrSubscriptionLocked) {
				t.Fatalf("%s: error = %v, want ErrSubscriptionLocked", name, err)
			}
			if len(client.calls) != 0 {
				t.Fatalf("%s: paddle calls = %v, want none", name, client.calls)
			}
		}
	})

	t.Run("missing effective form rejected", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "paused", now))
		svc := newReadService(repo, &recordingPaddle{})
		if _, err := svc.ResumeSubscription(ctx, userID, services.ResumeOptions{}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("error = %v, want ErrInvalidInput", err)
		}
	})
}

func TestRemoveScheduledChangeMutation(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()
	periodEnd := now.Add(15 * 24 * time.Hour)

	t.Run("clears scheduled cancel", func(t *testing.T) {
		repo := newFakeRepo()
		sub := baseSub(userID, "active", now)
		sub.ScheduledAction = nullStr("cancel")
		sub.ScheduledEffectiveAt = nullTime(periodEnd)
		sub.CancelRequestedAt = nullTime(now.Add(-time.Hour))
		seedSub(repo, sub)
		client := &recordingPaddle{results: map[string]paddle.Subscription{
			"remove": {Status: "active"},
		}}
		svc := newReadService(repo, client)
		view, err := svc.RemoveScheduledChange(ctx, userID)
		if err != nil {
			t.Fatalf("remove: %v", err)
		}
		if len(client.calls) != 1 || client.calls[0] != "remove" {
			t.Fatalf("paddle calls = %v, want [remove]", client.calls)
		}
		got := view.Subscription
		if got == nil || got.ScheduledAction.Valid || got.ScheduledEffectiveAt.Valid || got.CancelRequestedAt.Valid {
			t.Fatalf("view = %+v, want scheduled fields cleared", got)
		}
	})

	t.Run("nothing scheduled is a no-op without paddle call", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "active", now))
		client := &recordingPaddle{}
		svc := newReadService(repo, client)
		view, err := svc.RemoveScheduledChange(ctx, userID)
		if err != nil || view.Subscription == nil || view.Subscription.Status != "active" {
			t.Fatalf("remove = (%+v, %v), want active view", view.Subscription, err)
		}
		if len(client.calls) != 0 {
			t.Fatalf("paddle calls = %v, want none", client.calls)
		}
	})

	t.Run("no subscription is not found", func(t *testing.T) {
		svc := newReadService(newFakeRepo(), &recordingPaddle{})
		if _, err := svc.RemoveScheduledChange(ctx, userID); !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("error = %v, want ErrNotFound", err)
		}
	})
}

func TestMutationsPersistSubscription(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()
	periodEnd := now.Add(15 * 24 * time.Hour)

	newPersistService := func(repo *fakeRepo, client paddle.Client, invalidator *fakeInvalidator) *paymentsvc.PaymentService {
		return paymentsvc.NewPaymentService(paymentsvc.Dependencies{Tx: repo, Events: repo, Subscriptions: repo, SubscriptionsWriter: repo, Transactions: repo, Methods: repo, Addresses: repo, Paddle: client, SubscriptionCache: invalidator, Telemetry: observability.NullTelemetry{}, Environment: "production"})
	}

	t.Run("scheduled cancel is stored and cache invalidated", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "active", now))
		client := &recordingPaddle{results: map[string]paddle.Subscription{
			"cancel": {Status: "active", ScheduledChange: &paddle.ScheduledChange{Action: "cancel", EffectiveAt: periodEnd}},
		}}
		invalidator := &fakeInvalidator{}
		svc := newPersistService(repo, client, invalidator)
		if _, err := svc.CancelSubscription(ctx, userID, services.EffectiveFromNextBillingPeriod); err != nil {
			t.Fatalf("cancel: %v", err)
		}
		stored := repo.subscriptions[subscriptionKey("production", "sub_1")]
		if stored.ScheduledAction.String != "cancel" || !stored.ScheduledEffectiveAt.Time.Equal(periodEnd) ||
			!stored.CancelRequestedAt.Valid || stored.LastEventID == "" || stored.LastOccurredAt.IsZero() {
			t.Fatalf("stored = %+v, want persisted scheduled cancel", stored)
		}
		if invalidator.calls != 1 {
			t.Fatalf("invalidations = %d, want 1", invalidator.calls)
		}
	})

	t.Run("upsert failure still returns the paddle result", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "active", now))
		repo.upsertSubErr = errors.New("db down")
		client := &recordingPaddle{results: map[string]paddle.Subscription{
			"cancel": {Status: "canceled", CanceledAt: now},
		}}
		invalidator := &fakeInvalidator{}
		svc := newPersistService(repo, client, invalidator)
		view, err := svc.CancelSubscription(ctx, userID, services.EffectiveFromImmediately)
		if err != nil || view.Subscription == nil || view.Subscription.Status != "canceled" {
			t.Fatalf("cancel = (%+v, %v), want canceled view despite upsert failure", view.Subscription, err)
		}
		if invalidator.calls != 0 {
			t.Fatalf("invalidations = %d, want 0 after failed upsert", invalidator.calls)
		}
	})
}

func TestGetUpdatePaymentMethodTransaction(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	for _, status := range []string{"active", "past_due"} {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, status, now))
		svc := newReadService(repo, fakePaddle{updateTransactionID: "txn_update_1"})
		transactionID, err := svc.GetUpdatePaymentMethodTransaction(ctx, userID)
		if err != nil || transactionID != "txn_update_1" {
			t.Fatalf("%s: transaction = (%q, %v), want txn_update_1", status, transactionID, err)
		}
	}

	for _, status := range []string{"paused", "canceled", "trialing"} {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, status, now))
		svc := newReadService(repo, fakePaddle{updateTransactionID: "txn_update_1"})
		if _, err := svc.GetUpdatePaymentMethodTransaction(ctx, userID); !errors.Is(err, paymentsvc.ErrSubscriptionLocked) {
			t.Fatalf("%s: error = %v, want ErrSubscriptionLocked", status, err)
		}
	}

	svc := newReadService(newFakeRepo(), fakePaddle{updateTransactionID: "txn_update_1"})
	if _, err := svc.GetUpdatePaymentMethodTransaction(ctx, userID); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("no subscription: error = %v, want ErrNotFound", err)
	}

	repo := newFakeRepo()
	seedSub(repo, baseSub(userID, "active", now))
	svc = newReadService(repo, fakePaddle{err: models.ErrUnavailable})
	if _, err := svc.GetUpdatePaymentMethodTransaction(ctx, userID); !errors.Is(err, models.ErrUnavailable) {
		t.Fatalf("paddle unavailable: error = %v, want ErrUnavailable", err)
	}
}

func TestUpdatePaymentAddress(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()

	seedAddressSub := func(repo *fakeRepo, status string) {
		sub := baseSub(userID, status, now)
		sub.CustomerID = nullStr("ctm_1")
		sub.AddressID = nullStr("add_1")
		seedSub(repo, sub)
		repo.addresses["production|add_1"] = paymentmodels.PaymentAddress{
			Environment: "production", AddressID: "add_1", CustomerID: "ctm_1", CountryCode: "DE",
		}
	}

	t.Run("updates through paddle and returns the fresh address", func(t *testing.T) {
		repo := newFakeRepo()
		seedAddressSub(repo, "active")
		client := &recordingPaddle{addressResult: paddle.Address{
			ID: "add_1", CustomerID: "ctm_1", FirstLine: "New Road 1", City: "Munich",
			PostalCode: "80331", Region: "BY", CountryCode: "DE", Status: "active", UpdatedAt: now,
		}}
		svc := newReadService(repo, client)
		view, err := svc.UpdatePaymentAddress(ctx, userID, services.UpdatePaymentAddressInput{
			FirstLine: "  New Road 1 ", City: "Munich", PostalCode: "80331", Region: "BY", CountryCode: " de ",
		})
		if err != nil {
			t.Fatalf("update: %v", err)
		}
		if client.addressCustomerID != "ctm_1" || client.addressID != "add_1" {
			t.Fatalf("paddle ids = (%q, %q), want (ctm_1, add_1)", client.addressCustomerID, client.addressID)
		}
		if client.addressUpdate.CountryCode != "DE" || client.addressUpdate.FirstLine != "New Road 1" {
			t.Fatalf("paddle update = %+v, want normalised DE / trimmed first line", client.addressUpdate)
		}
		if view.Address == nil || view.Address.City.String != "Munich" || view.Address.CountryCode != "DE" {
			t.Fatalf("view address = %+v, want Munich DE", view.Address)
		}
		stored := repo.addresses["production|add_1"]
		if stored.City.String != "Munich" || stored.LastEventID == "" || !stored.LastOccurredAt.Equal(now) {
			t.Fatalf("stored address = %+v, want Munich upserted at paddle updated_at", stored)
		}
	})

	t.Run("invalid country answers invalid input", func(t *testing.T) {
		repo := newFakeRepo()
		seedAddressSub(repo, "active")
		svc := newReadService(repo, &recordingPaddle{})
		if _, err := svc.UpdatePaymentAddress(ctx, userID, services.UpdatePaymentAddressInput{CountryCode: "DEU"}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("error = %v, want ErrInvalidInput", err)
		}
	})

	t.Run("canceled subscription is locked", func(t *testing.T) {
		repo := newFakeRepo()
		seedAddressSub(repo, "canceled")
		svc := newReadService(repo, &recordingPaddle{})
		if _, err := svc.UpdatePaymentAddress(ctx, userID, services.UpdatePaymentAddressInput{CountryCode: "DE"}); !errors.Is(err, paymentsvc.ErrSubscriptionLocked) {
			t.Fatalf("error = %v, want ErrSubscriptionLocked", err)
		}
	})

	t.Run("missing address is not found", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "active", now))
		svc := newReadService(repo, &recordingPaddle{})
		if _, err := svc.UpdatePaymentAddress(ctx, userID, services.UpdatePaymentAddressInput{CountryCode: "DE"}); !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("error = %v, want ErrNotFound", err)
		}
	})
}

func TestMutationBranchCoverage(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()
	resumeAt := now.Add(10 * 24 * time.Hour)

	activeResult := map[string]paddle.Subscription{"cancel": {Status: "canceled"}, "pause": {Status: "paused"}, "resume": {Status: "active"}, "remove": {Status: "active"}}

	t.Run("cancel bogus effective and unsupported status", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "active", now))
		svc := newReadService(repo, &recordingPaddle{results: activeResult})
		if _, err := svc.CancelSubscription(ctx, userID, services.EffectiveFrom(99)); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("bogus effective error = %v, want ErrInvalidInput", err)
		}
		repo2 := newFakeRepo()
		seedSub(repo2, baseSub(userID, "incomplete", now))
		svc2 := newReadService(repo2, &recordingPaddle{results: activeResult})
		if _, err := svc2.CancelSubscription(ctx, userID, services.EffectiveFromNextBillingPeriod); !errors.Is(err, paymentsvc.ErrSubscriptionLocked) {
			t.Fatalf("incomplete cancel error = %v, want locked", err)
		}
	})

	t.Run("cancel and pause with nil paddle", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "active", now))
		svc := newService(repo, &fakeInvalidator{})
		if _, err := svc.CancelSubscription(ctx, userID, services.EffectiveFromNextBillingPeriod); !errors.Is(err, models.ErrUnavailable) {
			t.Fatalf("cancel nil paddle error = %v, want ErrUnavailable", err)
		}
		if _, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{EffectiveFrom: services.EffectiveFromImmediately}); !errors.Is(err, models.ErrUnavailable) {
			t.Fatalf("pause nil paddle error = %v, want ErrUnavailable", err)
		}
	})

	t.Run("pause invalid options and unsupported status", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "active", now))
		svc := newReadService(repo, &recordingPaddle{results: activeResult})
		if _, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{EffectiveFrom: services.EffectiveFrom(99)}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("pause bogus effective error = %v, want ErrInvalidInput", err)
		}
		if _, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{EffectiveFrom: services.EffectiveFromImmediately, OnResume: services.OnResume(99)}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("pause bogus on-resume error = %v, want ErrInvalidInput", err)
		}
		if _, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{EffectiveFrom: services.EffectiveFromImmediately, ResumeAt: now.Add(-time.Hour)}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("pause past resume error = %v, want ErrInvalidInput", err)
		}
		repo2 := newFakeRepo()
		seedSub(repo2, baseSub(userID, "incomplete", now))
		svc2 := newReadService(repo2, &recordingPaddle{results: activeResult})
		if _, err := svc2.PauseSubscription(ctx, userID, services.PauseOptions{EffectiveFrom: services.EffectiveFromImmediately}); !errors.Is(err, paymentsvc.ErrSubscriptionLocked) {
			t.Fatalf("pause incomplete error = %v, want locked", err)
		}
	})

	t.Run("paused pause idempotence and locked resume change", func(t *testing.T) {
		repo := newFakeRepo()
		sub := baseSub(userID, "paused", now)
		sub.ScheduledResumeAt = nullTime(resumeAt)
		seedSub(repo, sub)
		client := &recordingPaddle{results: activeResult}
		svc := newReadService(repo, client)
		if _, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{EffectiveFrom: services.EffectiveFromImmediately, ResumeAt: resumeAt}); err != nil {
			t.Fatalf("paused same-resume pause: %v", err)
		}
		if len(client.calls) != 0 {
			t.Fatalf("paddle calls = %v, want none for idempotent pause", client.calls)
		}
		if _, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{EffectiveFrom: services.EffectiveFromImmediately, ResumeAt: resumeAt.Add(24 * time.Hour)}); !errors.Is(err, paymentsvc.ErrSubscriptionLocked) {
			t.Fatalf("paused moved-resume error = %v, want locked", err)
		}
	})

	t.Run("pause paddle error maps through mutation error", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "active", now))
		svc := newReadService(repo, fakePaddle{err: errors.New("boom")})
		if _, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{EffectiveFrom: services.EffectiveFromImmediately}); !errors.Is(err, models.ErrUnavailable) {
			t.Fatalf("pause paddle error = %v, want ErrUnavailable", err)
		}
	})

	t.Run("resume invalid options", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "paused", now))
		svc := newReadService(repo, &recordingPaddle{results: activeResult})
		if _, err := svc.ResumeSubscription(ctx, userID, services.ResumeOptions{OnResume: services.OnResume(99), Immediate: true}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("resume bogus on-resume error = %v, want ErrInvalidInput", err)
		}
		if _, err := svc.ResumeSubscription(ctx, userID, services.ResumeOptions{Immediate: true, At: resumeAt}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("resume immediate+at error = %v, want ErrInvalidInput", err)
		}
		if _, err := svc.ResumeSubscription(ctx, userID, services.ResumeOptions{At: now.Add(-time.Hour)}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("resume past at error = %v, want ErrInvalidInput", err)
		}
	})

	t.Run("resume scheduled pause at future date and nil paddle", func(t *testing.T) {
		repo := newFakeRepo()
		sub := baseSub(userID, "active", now)
		sub.ScheduledAction = nullStr("pause")
		sub.ScheduledResumeAt = nullTime(resumeAt)
		seedSub(repo, sub)
		client := &recordingPaddle{results: activeResult}
		svc := newReadService(repo, client)
		if _, err := svc.ResumeSubscription(ctx, userID, services.ResumeOptions{At: resumeAt}); err != nil {
			t.Fatalf("resume scheduled pause at date: %v", err)
		}
		if len(client.calls) != 1 || client.calls[0] != "resume" {
			t.Fatalf("paddle calls = %v, want [resume]", client.calls)
		}

		repo2 := newFakeRepo()
		seedSub(repo2, baseSub(userID, "paused", now))
		svc2 := newService(repo2, &fakeInvalidator{})
		if _, err := svc2.ResumeSubscription(ctx, userID, services.ResumeOptions{Immediate: true}); !errors.Is(err, models.ErrUnavailable) {
			t.Fatalf("resume nil paddle error = %v, want ErrUnavailable", err)
		}
	})

	t.Run("resume paddle error and missing subscription", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "paused", now))
		svc := newReadService(repo, fakePaddle{err: errors.New("boom")})
		if _, err := svc.ResumeSubscription(ctx, userID, services.ResumeOptions{Immediate: true}); !errors.Is(err, models.ErrUnavailable) {
			t.Fatalf("resume paddle error = %v, want ErrUnavailable", err)
		}
		empty := newReadService(newFakeRepo(), &recordingPaddle{results: activeResult})
		if _, err := empty.CancelSubscription(ctx, userID, services.EffectiveFromNextBillingPeriod); !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("cancel missing sub error = %v, want ErrNotFound", err)
		}
	})

	t.Run("remove scheduled change nil paddle and paddle error", func(t *testing.T) {
		repo := newFakeRepo()
		sub := baseSub(userID, "active", now)
		sub.ScheduledAction = nullStr("cancel")
		seedSub(repo, sub)
		svc := newService(repo, &fakeInvalidator{})
		if _, err := svc.RemoveScheduledChange(ctx, userID); !errors.Is(err, models.ErrUnavailable) {
			t.Fatalf("remove nil paddle error = %v, want ErrUnavailable", err)
		}
		svc2 := newReadService(repo, fakePaddle{err: models.ErrConflict})
		if _, err := svc2.RemoveScheduledChange(ctx, userID); !errors.Is(err, paymentsvc.ErrSubscriptionLocked) {
			t.Fatalf("remove paddle conflict error = %v, want locked", err)
		}
	})

	t.Run("get update payment method transaction branches", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "trialing", now))
		svc := newReadService(repo, &recordingPaddle{results: activeResult})
		if _, err := svc.GetUpdatePaymentMethodTransaction(ctx, userID); !errors.Is(err, paymentsvc.ErrSubscriptionLocked) {
			t.Fatalf("trialing error = %v, want locked", err)
		}
		repo2 := newFakeRepo()
		seedSub(repo2, baseSub(userID, "active", now))
		svc2 := newService(repo2, &fakeInvalidator{})
		if _, err := svc2.GetUpdatePaymentMethodTransaction(ctx, userID); !errors.Is(err, models.ErrUnavailable) {
			t.Fatalf("nil paddle error = %v, want ErrUnavailable", err)
		}
		svc3 := newReadService(repo2, fakePaddle{err: errors.New("boom")})
		if _, err := svc3.GetUpdatePaymentMethodTransaction(ctx, userID); !errors.Is(err, models.ErrUnavailable) {
			t.Fatalf("paddle error = %v, want ErrUnavailable", err)
		}
	})

	t.Run("update address branch coverage", func(t *testing.T) {
		client := &recordingPaddle{results: activeResult, addressResult: paddle.Address{ID: "add_1", CustomerID: "ctm_1", CountryCode: "DE", City: "Berlin"}}

		repo := newFakeRepo()
		sub := baseSub(userID, "active", now)
		sub.AddressID = nullStr("add_1")
		sub.CustomerID = nullStr("ctm_1")
		seedSub(repo, sub)
		repo.addresses[subscriptionKey("production", "add_1")] = paymentmodels.PaymentAddress{
			Environment: "production", AddressID: "add_1", CustomerID: "ctm_1", CountryCode: "DE",
		}
		svc := newReadService(repo, client)
		if _, err := svc.UpdatePaymentAddress(ctx, userID, services.UpdatePaymentAddressInput{CountryCode: "D1"}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("digit country error = %v, want ErrInvalidInput", err)
		}
		if _, err := svc.UpdatePaymentAddress(ctx, userID, services.UpdatePaymentAddressInput{CountryCode: "DE", City: string(make([]byte, 0)) + strings.Repeat("x", 201)}); !errors.Is(err, services.ErrInvalidInput) {
			t.Fatalf("long city error = %v, want ErrInvalidInput", err)
		}

		boom := errors.New("store down")
		repo.getAddrErr = boom
		if _, err := svc.UpdatePaymentAddress(ctx, userID, services.UpdatePaymentAddressInput{CountryCode: "DE"}); !errors.Is(err, boom) {
			t.Fatalf("address read error = %v, want wrapped boom", err)
		}
		repo.getAddrErr = nil

		repo.upsertAddrErr = boom
		if _, err := svc.UpdatePaymentAddress(ctx, userID, services.UpdatePaymentAddressInput{CountryCode: "DE", City: "Berlin"}); err != nil {
			t.Fatalf("address upsert failure should still succeed: %v", err)
		}
		repo.upsertAddrErr = nil

		paddleErrSvc := newReadService(repo, fakePaddle{err: errors.New("boom")})
		if _, err := paddleErrSvc.UpdatePaymentAddress(ctx, userID, services.UpdatePaymentAddressInput{CountryCode: "DE", City: "Berlin"}); !errors.Is(err, models.ErrUnavailable) {
			t.Fatalf("paddle update error = %v, want ErrUnavailable", err)
		}
	})

	t.Run("update address without addresses repo and without customer", func(t *testing.T) {
		repo := newFakeRepo()
		sub := baseSub(userID, "active", now)
		sub.AddressID = nullStr("add_1")
		seedSub(repo, sub)
		svc := paymentsvc.NewPaymentService(paymentsvc.Dependencies{
			Tx: repo, Events: repo, Subscriptions: repo, SubscriptionsWriter: repo,
			Transactions: repo, Methods: repo, Addresses: nil,
			Paddle: &recordingPaddle{}, Telemetry: observability.NullTelemetry{}, Environment: "production",
		})
		if _, err := svc.UpdatePaymentAddress(ctx, userID, services.UpdatePaymentAddressInput{CountryCode: "DE"}); !errors.Is(err, models.ErrUnavailable) {
			t.Fatalf("nil addresses error = %v, want ErrUnavailable", err)
		}

		repo2 := newFakeRepo()
		seedSub(repo2, sub)
		repo2.addresses[subscriptionKey("production", "add_1")] = paymentmodels.PaymentAddress{
			Environment: "production", AddressID: "add_1", CountryCode: "DE",
		}
		svc2 := newReadService(repo2, &recordingPaddle{})
		if _, err := svc2.UpdatePaymentAddress(ctx, userID, services.UpdatePaymentAddressInput{CountryCode: "DE"}); !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("no customer error = %v, want ErrNotFound", err)
		}
	})

	t.Run("subscription cache invalidation failure is logged only", func(t *testing.T) {
		repo := newFakeRepo()
		seedSub(repo, baseSub(userID, "active", now))
		svc := paymentsvc.NewPaymentService(paymentsvc.Dependencies{
			Tx: repo, Events: repo, Subscriptions: repo, SubscriptionsWriter: repo,
			Transactions: repo, Methods: repo, Addresses: repo,
			Paddle:            &recordingPaddle{results: activeResult},
			SubscriptionCache: &fakeInvalidator{err: errors.New("cache down")},
			Telemetry:         observability.NullTelemetry{}, Environment: "production",
		})
		if _, err := svc.CancelSubscription(ctx, userID, services.EffectiveFromNextBillingPeriod); err != nil {
			t.Fatalf("cancel with failing sub cache: %v", err)
		}
	})
}

func TestScheduledResumeMirror(t *testing.T) {
	repo := newFakeRepo()
	svc := newService(repo, &fakeInvalidator{})
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()
	pausedAt := now.Add(-3 * time.Hour).Truncate(time.Second)
	resumeAt := now.Add(7 * 24 * time.Hour).Truncate(time.Second)

	repo.subscriptions["production|sub_1"] = paymentmodels.PaymentSubscription{
		Environment: "production", SubscriptionID: "sub_1", UserID: userID,
		Status: "paused", PausedAt: nullTime(pausedAt), LastOccurredAt: now.Add(-4 * time.Hour),
	}

	payload := `{"data":{"id":"sub_1","status":"paused","customer_id":"ctm_1","paused_at":"` +
		pausedAt.Format(time.RFC3339) + `","scheduled_change":{"action":"resume","effective_at":"` +
		resumeAt.Format(time.RFC3339) + `"}}}`
	scheduled := eventWithPayload(&userID, "subscription.updated", payload)
	scheduled.OccurredAt = now.Add(-time.Hour)
	_, _ = svc.IngestEvent(ctx, scheduled)
	if _, err := svc.ProcessBatch(ctx, services.ProcessBatchInput{BatchLimit: 5, Lease: time.Minute}); err != nil {
		t.Fatalf("batch: %v", err)
	}
	sub := repo.subscriptions["production|sub_1"]
	if sub.Status != "paused" || sub.ScheduledAction.String != "resume" ||
		!sub.ScheduledEffectiveAt.Valid || !sub.ScheduledEffectiveAt.Time.Equal(resumeAt) ||
		!sub.PausedAt.Valid || !sub.PausedAt.Time.Equal(pausedAt) {
		t.Fatalf("scheduled-resume subscription = %+v", sub)
	}
}

func TestMutationLoadCurrentAndNilPaddleBranches(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now().UTC()
	boom := errors.New("store down")

	t.Run("pause resume update-address without subscription", func(t *testing.T) {
		svc := newReadService(newFakeRepo(), &recordingPaddle{})
		if _, err := svc.PauseSubscription(ctx, userID, services.PauseOptions{EffectiveFrom: services.EffectiveFromImmediately}); !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("pause missing sub error = %v, want ErrNotFound", err)
		}
		if _, err := svc.ResumeSubscription(ctx, userID, services.ResumeOptions{Immediate: true}); !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("resume missing sub error = %v, want ErrNotFound", err)
		}
		if _, err := svc.UpdatePaymentAddress(ctx, userID, services.UpdatePaymentAddressInput{CountryCode: "DE"}); !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("update address missing sub error = %v, want ErrNotFound", err)
		}
	})

	t.Run("subscription list failure surfaces from load", func(t *testing.T) {
		repo := newFakeRepo()
		repo.listSubsErr = boom
		svc := newReadService(repo, &recordingPaddle{})
		if _, err := svc.ResumeSubscription(ctx, userID, services.ResumeOptions{Immediate: true}); !errors.Is(err, boom) {
			t.Fatalf("resume list error = %v, want wrapped boom", err)
		}
		if _, err := svc.CancelSubscription(ctx, userID, services.EffectiveFromNextBillingPeriod); !errors.Is(err, boom) {
			t.Fatalf("cancel list error = %v, want wrapped boom", err)
		}
	})

	t.Run("update address with nil paddle", func(t *testing.T) {
		repo := newFakeRepo()
		sub := baseSub(userID, "active", now)
		sub.AddressID = nullStr("add_1")
		sub.CustomerID = nullStr("ctm_1")
		seedSub(repo, sub)
		repo.addresses[subscriptionKey("production", "add_1")] = paymentmodels.PaymentAddress{
			Environment: "production", AddressID: "add_1", CustomerID: "ctm_1", CountryCode: "DE",
		}
		svc := paymentsvc.NewPaymentService(paymentsvc.Dependencies{
			Tx: repo, Events: repo, Subscriptions: repo, SubscriptionsWriter: repo,
			Transactions: repo, Methods: repo, Addresses: repo, Paddle: nil,
			Telemetry: observability.NullTelemetry{}, Environment: "production",
		})
		if _, err := svc.UpdatePaymentAddress(ctx, userID, services.UpdatePaymentAddressInput{CountryCode: "DE", City: "Berlin"}); !errors.Is(err, models.ErrUnavailable) {
			t.Fatalf("nil paddle update error = %v, want ErrUnavailable", err)
		}
	})
}
