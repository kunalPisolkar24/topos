package telemetry_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/telemetry"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

type rpcRecord struct {
	procedure string
	code      observability.RPCStatus
}

type recordingTelemetry struct {
	observability.NullTelemetry
	rpc      []rpcRecord
	statuses []observability.RPCStatus
}

func (r *recordingTelemetry) TrackRPC(ctx context.Context, _ string) (context.Context, func(observability.RPCStatus)) {
	return ctx, func(status observability.RPCStatus) {
		r.statuses = append(r.statuses, status)
	}
}

func (r *recordingTelemetry) RecordRPC(procedure string, code observability.RPCStatus, _ time.Duration) {
	r.rpc = append(r.rpc, rpcRecord{procedure: procedure, code: code})
}

func TestRESTRecordsOutcome(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name   string
		status int
		want   observability.RPCStatus
	}{
		{"ok", http.StatusOK, observability.RPCStatusOK},
		{"unauthenticated", http.StatusUnauthorized, observability.RPCStatus("unauthenticated")},
		{"invalid argument", http.StatusBadRequest, observability.RPCStatus("invalid_argument")},
		{"not found", http.StatusNotFound, observability.RPCStatus("not_found")},
		{"already exists", http.StatusConflict, observability.RPCStatus("already_exists")},
		{"failed precondition", http.StatusPreconditionFailed, observability.RPCStatus("failed_precondition")},
		{"rate limited", http.StatusTooManyRequests, observability.RPCStatus("rate_limited")},
		{"unavailable", http.StatusServiceUnavailable, observability.RPCStatus("unavailable")},
		{"unimplemented", http.StatusNotImplemented, observability.RPCStatus("unimplemented")},
		{"server error", http.StatusInternalServerError, observability.RPCStatusInternal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &recordingTelemetry{}
			engine := gin.New()
			engine.Use(telemetry.REST(fake, "REST.GET./api/v1/me"))
			engine.GET("/thing", func(c *gin.Context) { c.Status(tc.status) })

			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/thing", nil))

			if len(fake.rpc) != 1 || fake.rpc[0].procedure != "REST.GET./api/v1/me" || fake.rpc[0].code != tc.want {
				t.Fatalf("recorded rpc = %+v, want one REST.GET./api/v1/me %q", fake.rpc, tc.want)
			}
			if len(fake.statuses) != 1 || fake.statuses[0] != tc.want {
				t.Fatalf("span statuses = %+v, want [%q]", fake.statuses, tc.want)
			}
		})
	}
}

func TestRESTNilTelemetryFallsBackToNull(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(telemetry.REST(nil, "REST.GET./api/v1/me"))
	engine.GET("/thing", func(c *gin.Context) { c.Status(http.StatusOK) })

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/thing", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}
