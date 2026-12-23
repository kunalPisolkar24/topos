package observability_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	otelobs "github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability/otel"
)

type datastoreCall struct {
	operation string
	result    observability.DatastoreResult
}

type recordingTelemetry struct {
	observability.NullTelemetry
	datastore []datastoreCall
}

func (r *recordingTelemetry) RecordDatastoreOp(operation string, result observability.DatastoreResult, _ time.Duration) {
	r.datastore = append(r.datastore, datastoreCall{operation: operation, result: result})
}

func traceOne(t *testing.T, tracer *observability.PgTracer, sql string, err error) {
	t.Helper()
	ctx := tracer.TraceQueryStart(context.Background(), nil, pgx.TraceQueryStartData{SQL: sql})
	tracer.TraceQueryEnd(ctx, nil, pgx.TraceQueryEndData{Err: err})
}

func TestPgTracerLabelsOperations(t *testing.T) {
	recorder := &recordingTelemetry{}
	tracer := observability.NewPgTracer(recorder)

	traceOne(t, tracer, "-- name: GetUserByID :one\nSELECT id FROM users WHERE id = $1", nil)
	traceOne(t, tracer, "SELECT 1", nil)
	traceOne(t, tracer, "-- name: GetUserByID :one\nSELECT id FROM users WHERE id = $1", pgx.ErrNoRows)
	traceOne(t, tracer, "-- name: InsertUser :one\nINSERT INTO users ...", &pgconn.PgError{Code: "23505"})
	traceOne(t, tracer, "-- name: InsertUser :one\nINSERT INTO users ...", errors.New("connection reset"))

	want := []datastoreCall{
		{operation: "GetUserByID", result: observability.DatastoreOK},
		{operation: "unknown", result: observability.DatastoreOK},
		{operation: "GetUserByID", result: observability.DatastoreNotFound},
		{operation: "InsertUser", result: observability.DatastoreConflict},
		{operation: "InsertUser", result: observability.DatastoreError},
	}
	if len(recorder.datastore) != len(want) {
		t.Fatalf("datastore calls = %+v, want %+v", recorder.datastore, want)
	}
	for i := range want {
		if recorder.datastore[i] != want[i] {
			t.Fatalf("datastore[%d] = %+v, want %+v", i, recorder.datastore[i], want[i])
		}
	}
}

func TestBootWithoutEndpointIsNull(t *testing.T) {
	telemetry, _, err := otelobs.Boot(otelobs.Config{})
	if err != nil {
		t.Fatalf("Boot: %v", err)
	}
	if _, ok := telemetry.(observability.NullTelemetry); !ok {
		t.Fatalf("Boot telemetry = %T, want NullTelemetry", telemetry)
	}
	if err := telemetry.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
}
