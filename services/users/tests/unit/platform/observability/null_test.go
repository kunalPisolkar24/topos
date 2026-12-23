package observability_test

import (
	"context"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
)

func TestNullTelemetryExercised(t *testing.T) {
	var telemetry observability.Telemetry = observability.NullTelemetry{}
	ctx := context.Background()

	tracked, end := telemetry.TrackRPC(ctx, "/users.v1.AuthService/Login")
	if tracked == nil {
		t.Fatal("TrackRPC returned nil context")
	}
	end(observability.RPCStatusOK)

	telemetry.RecordRPC("/x", observability.RPCStatusOK, time.Millisecond)
	telemetry.RecordCacheOp("user_get", observability.CacheHit, time.Millisecond)
	telemetry.RecordDatastoreOp("GetUserByID", observability.DatastoreOK, time.Millisecond)
	telemetry.RecordRateLimitRefusal("write")
	telemetry.RecordAuthRefusal(observability.AuthRefusalAPIKey)
	telemetry.RecordDownstream("ipgeolocation", "Locate", "ok", time.Millisecond)
	telemetry.RecordUsageRefusal()
	telemetry.RecordUsageCharge(false)

	if err := telemetry.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
}
