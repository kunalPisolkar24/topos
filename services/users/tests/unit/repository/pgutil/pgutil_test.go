package pgutil_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/pgutil"
)

var (
	errSentinelNotFound  = errors.New("sentinel not found")
	errSentinelConflict  = errors.New("sentinel conflict")
	errSentinelPlainText = "plain"
	_                    = errSentinelPlainText
)

func TestWrapMapping(t *testing.T) {
	if err := pgutil.Wrap("op", nil, errSentinelNotFound, errSentinelConflict); err != nil {
		t.Fatalf("Wrap(nil) = %v, want nil", err)
	}

	err := pgutil.Wrap("get user", pgx.ErrNoRows, errSentinelNotFound, errSentinelConflict)
	if !errors.Is(err, errSentinelNotFound) {
		t.Fatalf("ErrNoRows wrap = %v, want sentinel not-found", err)
	}
	if !strings.Contains(err.Error(), "get user") {
		t.Fatalf("wrap should carry op: %v", err)
	}

	err = pgutil.Wrap("insert", &pgconn.PgError{Code: "23505"}, errSentinelNotFound, errSentinelConflict)
	if !errors.Is(err, errSentinelConflict) {
		t.Fatalf("23505 wrap = %v, want sentinel conflict", err)
	}

	err = pgutil.Wrap("insert", &pgconn.PgError{Code: "23503"}, errSentinelNotFound, errSentinelConflict)
	if !errors.Is(err, errSentinelNotFound) {
		t.Fatalf("23503 wrap = %v, want sentinel not-found", err)
	}

	err = pgutil.Wrap("ping", context.Canceled, errSentinelNotFound, errSentinelConflict)
	if !errors.Is(err, models.ErrUnavailable) {
		t.Fatalf("canceled wrap = %v, want ErrUnavailable", err)
	}

	boom := errors.New("boom")
	err = pgutil.Wrap("op", boom, errSentinelNotFound, errSentinelConflict)
	if !errors.Is(err, boom) || errors.Is(err, errSentinelNotFound) {
		t.Fatalf("generic wrap = %v, want original boom only", err)
	}
}

func TestConversions(t *testing.T) {
	if got := pgutil.NullString(""); got.Valid {
		t.Fatalf("empty NullString valid = true, want false")
	}
	if got := pgutil.NullString("x"); !got.Valid || got.String != "x" {
		t.Fatalf("NullString(x) = %+v", got)
	}
	if got := pgutil.Text(sql.NullString{String: "y", Valid: true}); got != "y" {
		t.Fatalf("Text = %q, want y", got)
	}
	if got := pgutil.Text(sql.NullString{}); got != "" {
		t.Fatalf("Text invalid = %q, want empty", got)
	}

	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if got := pgutil.Timestamp(ts); !got.Valid || !got.Time.Equal(ts) {
		t.Fatalf("Timestamp = %+v", got)
	}
	if got := pgutil.Date(ts); !got.Valid || got.Time.Day() != 2 {
		t.Fatalf("Date = %+v", got)
	}
	if got := pgutil.NullableTimestamp(sql.NullTime{Time: ts, Valid: true}); !got.Valid || !got.Time.Equal(ts) {
		t.Fatalf("NullableTimestamp = %+v", got)
	}
	if got := pgutil.NullableTimestamp(sql.NullTime{}); got.Valid {
		t.Fatalf("NullableTimestamp invalid = %+v", got)
	}
	if got := pgutil.NullTime(pgtype.Timestamptz{Time: ts, Valid: true}); !got.Valid || !got.Time.Equal(ts) {
		t.Fatalf("NullTime = %+v", got)
	}

	id := uuid.New()
	if got := pgutil.NullableUUID(id); got == nil || *got != id {
		t.Fatalf("NullableUUID = %v, want %v", got, id)
	}
	if got := pgutil.NullableUUID(uuid.Nil); got != nil {
		t.Fatalf("NullableUUID(Nil) = %v, want nil", got)
	}
	if got := pgutil.UUIDValue(&id); got != id {
		t.Fatalf("UUIDValue = %v, want %v", got, id)
	}
	if got := pgutil.UUIDValue(nil); got != uuid.Nil {
		t.Fatalf("UUIDValue(nil) = %v, want Nil", got)
	}

	interval := pgutil.Interval(90 * time.Minute)
	if interval.Microseconds != int64(90*time.Minute/time.Microsecond) {
		t.Fatalf("Interval = %+v, want 90m in micros", interval)
	}
}
