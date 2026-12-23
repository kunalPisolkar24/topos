// Package utils holds the sqlc/pgx conversions and error translation shared by the repository stores.
package utils

import (
	"database/sql"
	"net/netip"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func NullString(value string) sql.NullString {
	if value == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: value, Valid: true}
}

func Text(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func NullTime(value pgtype.Timestamptz) sql.NullTime {
	if !value.Valid {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: value.Time, Valid: true}
}

func Timestamp(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: true}
}

func Interval(value time.Duration) pgtype.Interval {
	return pgtype.Interval{Microseconds: value.Microseconds(), Valid: true}
}

// InetValue prepares an address for a Postgres inet parameter: an invalid
// address writes as 0.0.0.0 and IPv4-in-IPv6 forms are unmapped.
func InetValue(ip netip.Addr) netip.Addr {
	if !ip.IsValid() {
		return netip.IPv4Unspecified()
	}
	return ip.Unmap()
}

// InetAddress reads a Postgres inet value back: invalid or unspecified
// addresses become the zero Addr and IPv4-in-IPv6 forms are unmapped.
func InetAddress(ip netip.Addr) netip.Addr {
	if !ip.IsValid() || ip.IsUnspecified() {
		return netip.Addr{}
	}
	return ip.Unmap()
}
