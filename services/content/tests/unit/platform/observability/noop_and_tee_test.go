package observability_test

import (
	"context"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	otelobs "github.com/kunalPisolkar24/topos/services/content/internal/platform/observability/otel"
)

func TestNullTelemetryAcceptsEveryRecordingCall(t *testing.T) {
	tel := observability.NullTelemetry{}

	ctx, end := tel.TrackRPC(t.Context(), "/chats.v1.ChatService/GetChat")
	if ctx == nil || end == nil {
		t.Fatal("TrackRPC returned nils")
	}
	end(observability.RPCStatusOK)
	tel.RecordRPC("/chats.v1.ChatService/GetChat", observability.RPCStatusInternal, time.Millisecond)
	tel.RecordCacheOp(observability.CacheOperationChat, observability.CacheMiss, time.Millisecond)
	tel.RecordDatastoreOp(observability.DatastoreOperationChat, observability.DatastoreUnavailable, time.Millisecond)
	tel.RecordRateLimitRefusal("create")
	tel.RecordAuthRefusal(observability.AuthRefusalAPIKey)
	tel.RecordDownstream(observability.DownstreamAI, "Summarize", "ok", time.Millisecond)
}

func TestWiredLoggerForwardsFieldsToOTLP(t *testing.T) {
	receiver := newOTLPReceiver(t)
	tel, logger, err := otelobs.Boot(wiredConfig(receiver.endpoint, "dev"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tel.Shutdown(t.Context()) })

	logger.With(zap.String("scope", "tee")).Info("fields reach both sinks", zap.String("key", "value"))

	drain, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := tel.Shutdown(drain); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	if receiver.hits("/v1/logs") == 0 {
		t.Error("the receiver never saw the log emitted through With fields")
	}
}
