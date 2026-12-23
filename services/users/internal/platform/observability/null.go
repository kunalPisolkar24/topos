package observability

import (
	"context"
	"time"
)

type NullTelemetry struct{}

var _ Telemetry = NullTelemetry{}

func (NullTelemetry) TrackRPC(ctx context.Context, _ string) (context.Context, func(RPCStatus)) {
	return ctx, func(RPCStatus) {}
}

func (NullTelemetry) RecordRPC(string, RPCStatus, time.Duration)               {}
func (NullTelemetry) RecordCacheOp(string, CacheResult, time.Duration)         {}
func (NullTelemetry) RecordDatastoreOp(string, DatastoreResult, time.Duration) {}
func (NullTelemetry) RecordRateLimitRefusal(string)                            {}
func (NullTelemetry) RecordAuthRefusal(string)                                 {}
func (NullTelemetry) RecordDownstream(string, string, string, time.Duration)   {}
func (NullTelemetry) RecordUsageRefusal()                                      {}
func (NullTelemetry) RecordUsageCharge(bool)                                   {}
func (NullTelemetry) RecordPaymentEventOutcome(string)                         {}

func (NullTelemetry) Shutdown(context.Context) error { return nil }
