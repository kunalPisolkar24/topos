package utils_test

import (
	"context"
	"database/sql"
	"errors"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/models"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository/utils"
)

var (
	errSentinelNotFound  = errors.New("sentinel not found")
	errSentinelConflict  = errors.New("sentinel conflict")
	errSentinelPlainText = "plain"
	_                    = errSentinelPlainText
)

func TestWrapMapping(t *testing.T) {
	if err := utils.Wrap("op", nil, errSentinelNotFound, errSentinelConflict); err != nil {
		t.Fatalf("Wrap(nil) = %v, want nil", err)
	}

	err := utils.Wrap("get user", pgx.ErrNoRows, errSentinelNotFound, errSentinelConflict)
	if !errors.Is(err, errSentinelNotFound) {
		t.Fatalf("ErrNoRows wrap = %v, want sentinel not-found", err)
	}
	if !strings.Contains(err.Error(), "get user") {
		t.Fatalf("wrap should carry op: %v", err)
	}

	err = utils.Wrap("insert", &pgconn.PgError{Code: "23505"}, errSentinelNotFound, errSentinelConflict)
	if !errors.Is(err, errSentinelConflict) {
		t.Fatalf("23505 wrap = %v, want sentinel conflict", err)
	}

	err = utils.Wrap("insert", &pgconn.PgError{Code: "23503"}, errSentinelNotFound, errSentinelConflict)
	if !errors.Is(err, errSentinelNotFound) {
		t.Fatalf("23503 wrap = %v, want sentinel not-found", err)
	}

	err = utils.Wrap("ping", context.Canceled, errSentinelNotFound, errSentinelConflict)
	if !errors.Is(err, models.ErrUnavailable) {
		t.Fatalf("canceled wrap = %v, want ErrUnavailable", err)
	}

	boom := errors.New("boom")
	err = utils.Wrap("op", boom, errSentinelNotFound, errSentinelConflict)
	if !errors.Is(err, boom) || errors.Is(err, errSentinelNotFound) {
		t.Fatalf("generic wrap = %v, want original boom only", err)
	}
}

func TestConversions(t *testing.T) {
	if got := utils.NullString(""); got.Valid {
		t.Fatalf("empty NullString valid = true, want false")
	}
	if got := utils.NullString("x"); !got.Valid || got.String != "x" {
		t.Fatalf("NullString(x) = %+v", got)
	}
	if got := utils.Text(sql.NullString{String: "y", Valid: true}); got != "y" {
		t.Fatalf("Text = %q, want y", got)
	}
	if got := utils.Text(sql.NullString{}); got != "" {
		t.Fatalf("Text invalid = %q, want empty", got)
	}

	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if got := utils.Timestamp(ts); !got.Valid || !got.Time.Equal(ts) {
		t.Fatalf("Timestamp = %+v", got)
	}
	if got := utils.NullTime(pgtype.Timestamptz{Time: ts, Valid: true}); !got.Valid || !got.Time.Equal(ts) {
		t.Fatalf("NullTime = %+v", got)
	}

	interval := utils.Interval(90 * time.Minute)
	if interval.Microseconds != int64(90*time.Minute/time.Microsecond) {
		t.Fatalf("Interval = %+v, want 90m in micros", interval)
	}
}

func TestInetConversions(t *testing.T) {
	if got := utils.InetValue(netip.Addr{}); got != netip.IPv4Unspecified() {
		t.Fatalf("InetValue(invalid) = %v, want 0.0.0.0", got)
	}
	v4in6 := netip.MustParseAddr("::ffff:203.0.113.7")
	if got := utils.InetValue(v4in6); got != netip.MustParseAddr("203.0.113.7") || got.Is4In6() {
		t.Fatalf("InetValue(v4-in-v6) = %v, want unmapped 203.0.113.7", got)
	}

	if got := utils.InetAddress(netip.Addr{}); got.IsValid() {
		t.Fatalf("InetAddress(invalid) = %v, want zero Addr", got)
	}
	if got := utils.InetAddress(netip.IPv4Unspecified()); got.IsValid() {
		t.Fatalf("InetAddress(unspecified) = %v, want zero Addr", got)
	}
	if got := utils.InetAddress(netip.IPv6Unspecified()); got.IsValid() {
		t.Fatalf("InetAddress(v6 unspecified) = %v, want zero Addr", got)
	}
	if got := utils.InetAddress(v4in6); got != netip.MustParseAddr("203.0.113.7") || got.Is4In6() {
		t.Fatalf("InetAddress(v4-in-v6) = %v, want unmapped 203.0.113.7", got)
	}
}
