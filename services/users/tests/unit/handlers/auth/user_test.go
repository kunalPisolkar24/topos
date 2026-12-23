package auth_test

import (
	"context"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	authhandlers "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/interceptors/auth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"
	usagemodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/usage"
	usageservice "github.com/kunalPisolkar24/detectAI/services/users/internal/services/usage"
	userv1 "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user"
	userconnect "github.com/kunalPisolkar24/detectAI/services/users/proto/users/user/usersv1connect"
)

const testAPIKey = "users-inbound-key-16"

var (
	testUserID    = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	testSessionID = uuid.MustParse("22222222-2222-2222-2222-222222222222")
)

type fakeSessions struct{}

func (fakeSessions) GetSessionByID(_ context.Context, id uuid.UUID) (authmodels.SessionLookup, error) {
	if id != testSessionID {
		return authmodels.SessionLookup{}, models.ErrNotFound
	}
	return authmodels.SessionLookup{Session: authmodels.Session{UserID: testUserID, ExpiresAt: time.Now().Add(time.Hour)}}, nil
}

type fakeCounter struct {
	daily int
	total int64
}

func (f fakeCounter) GetUsage(_ context.Context, _ uuid.UUID, day time.Time, limit int) (usagemodels.Usage, error) {
	remaining := -1
	if limit > 0 {
		remaining = limit - f.daily
		if remaining < 0 {
			remaining = 0
		}
	}
	return usagemodels.Usage{UsageDay: day, DailyCount: f.daily, TotalCount: f.total, Remaining: remaining}, nil
}

func (f fakeCounter) ConsumeUsage(_ context.Context, _ uuid.UUID, day time.Time, _ int) (usagemodels.UsageDecision, error) {
	return usagemodels.UsageDecision{UsageDay: day}, nil
}

func newClient(t *testing.T, usage *usageservice.Service) userconnect.UserServiceClient {
	t.Helper()
	handler := authhandlers.NewUser(authhandlers.UserDependencies{Users: nil, Usage: usage, OAuth: nil})
	interceptors := connect.WithInterceptors(
		auth.NewAPIKeyInterceptor(testAPIKey, observability.NullTelemetry{}),
		auth.NewUserAuthInterceptor(fakeSessions{}, observability.NullTelemetry{}),
	)
	path, h := userconnect.NewUserServiceHandler(handler, interceptors)
	mux := http.NewServeMux()
	mux.Handle(path, h)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return userconnect.NewUserServiceClient(srv.Client(), srv.URL)
}

func getUsageRequest(sessionID uuid.UUID) *connect.Request[userv1.GetUsageRequest] {
	req := connect.NewRequest(&userv1.GetUsageRequest{})
	req.Header().Set("x-api-key", testAPIKey)
	if sessionID != uuid.Nil {
		req.Header().Set("X-Session-Id", sessionID.String())
	}
	return req
}

func TestGetUsage(t *testing.T) {
	ctx := context.Background()

	t.Run("free user snapshot", func(t *testing.T) {
		usage := usageservice.NewService(usageservice.Dependencies{Counter: fakeCounter{daily: 30, total: 130}, DailyLimit: 100, Telemetry: observability.NullTelemetry{}})
		client := newClient(t, usage)
		resp, err := client.GetUsage(ctx, getUsageRequest(testSessionID))
		if err != nil {
			t.Fatalf("GetUsage: %v", err)
		}
		got := resp.Msg
		if got.GetDailyCount() != 30 || got.GetTotalCount() != 130 || got.GetRemaining() != 70 || got.GetDailyLimit() != 100 || got.GetPremium() {
			t.Fatalf("unexpected usage: %+v", got)
		}
	})

	t.Run("missing session refused", func(t *testing.T) {
		usage := usageservice.NewService(usageservice.Dependencies{Counter: fakeCounter{}, DailyLimit: 100, Telemetry: observability.NullTelemetry{}})
		client := newClient(t, usage)
		if _, err := client.GetUsage(ctx, getUsageRequest(uuid.Nil)); connect.CodeOf(err) != connect.CodeUnauthenticated {
			t.Fatalf("GetUsage error = %v, want unauthenticated", err)
		}
	})
}
