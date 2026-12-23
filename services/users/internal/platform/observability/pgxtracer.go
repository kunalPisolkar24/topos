package observability

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// PgTracer records every pgx query as a datastore operation, labelled by
// the sqlc query name when the statement carries one.
type PgTracer struct {
	telemetry Telemetry
}

type pgTraceKey struct{}

type pgTraceState struct {
	operation string
	start     time.Time
}

func NewPgTracer(telemetry Telemetry) *PgTracer {
	return &PgTracer{telemetry: telemetry}
}

var _ pgx.QueryTracer = (*PgTracer)(nil)

func (t *PgTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	return context.WithValue(ctx, pgTraceKey{}, pgTraceState{
		operation: operationOf(data.SQL),
		start:     time.Now(),
	})
}

func (t *PgTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	state, ok := ctx.Value(pgTraceKey{}).(pgTraceState)
	if !ok {
		return
	}
	t.telemetry.RecordDatastoreOp(state.operation, datastoreResult(data.Err), time.Since(state.start))
}

func operationOf(sql string) string {
	trimmed := strings.TrimSpace(sql)
	const prefix = "-- name:"
	if !strings.HasPrefix(trimmed, prefix) {
		return "unknown"
	}
	fields := strings.Fields(strings.TrimSpace(trimmed[len(prefix):]))
	if len(fields) == 0 {
		return "unknown"
	}
	return fields[0]
}

func datastoreResult(err error) DatastoreResult {
	if err == nil {
		return DatastoreOK
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return DatastoreNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch {
		case pgErr.Code == "23505":
			return DatastoreConflict
		case strings.HasPrefix(pgErr.Code, "08"):
			return DatastoreUnavailable
		}
	}
	return DatastoreError
}
