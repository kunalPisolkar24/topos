package testsupport

import (
	"context"
	"sync"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability"
)

type CacheOperation struct {
	Operation string
	Result    observability.CacheResult
}

type DatastoreOperation struct {
	Operation string
	Result    observability.DatastoreResult
}

type RecordingTelemetry struct {
	mu           sync.Mutex
	tracked      []string
	statuses     []observability.RPCStatus
	codes        []observability.RPCStatus
	procedures   []string
	durations    []time.Duration
	cacheOps     []CacheOperation
	datastoreOps []DatastoreOperation
	refusals     []string
	rejections   []string
}

var _ observability.Telemetry = (*RecordingTelemetry)(nil)

func (r *RecordingTelemetry) TrackRPC(ctx context.Context, procedure string) (context.Context, func(observability.RPCStatus)) {
	r.mu.Lock()
	r.tracked = append(r.tracked, procedure)
	r.mu.Unlock()
	return ctx, func(status observability.RPCStatus) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.statuses = append(r.statuses, status)
	}
}

func (r *RecordingTelemetry) RecordRPC(procedure string, code observability.RPCStatus, duration time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.procedures = append(r.procedures, procedure)
	r.codes = append(r.codes, code)
	r.durations = append(r.durations, duration)
}

func (r *RecordingTelemetry) RecordCacheOp(operation string, result observability.CacheResult, _ time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cacheOps = append(r.cacheOps, CacheOperation{Operation: operation, Result: result})
}

func (r *RecordingTelemetry) RecordDatastoreOp(operation string, result observability.DatastoreResult, _ time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.datastoreOps = append(r.datastoreOps, DatastoreOperation{Operation: operation, Result: result})
}

func (r *RecordingTelemetry) RecordRateLimitRefusal(scope string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.refusals = append(r.refusals, scope)
}

func (r *RecordingTelemetry) RecordValidationRejection(field string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rejections = append(r.rejections, field)
}

func (r *RecordingTelemetry) Shutdown(context.Context) error { return nil }

func (r *RecordingTelemetry) SnapshotRPC() ([]string, []observability.RPCStatus, []observability.RPCStatus, []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.tracked...),
		append([]observability.RPCStatus(nil), r.statuses...),
		append([]observability.RPCStatus(nil), r.codes...),
		append([]string(nil), r.procedures...)
}

func (r *RecordingTelemetry) CacheOperations() []CacheOperation {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]CacheOperation(nil), r.cacheOps...)
}

func (r *RecordingTelemetry) DatastoreOperations() []DatastoreOperation {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]DatastoreOperation(nil), r.datastoreOps...)
}

func (r *RecordingTelemetry) ValidationRejections() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.rejections...)
}
