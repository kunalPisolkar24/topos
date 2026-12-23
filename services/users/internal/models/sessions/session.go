package sessions

import (
	"database/sql"
	"net/netip"
	"time"

	"github.com/google/uuid"
)

type Session struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	ExpiresAt      time.Time
	RevokedAt      sql.NullTime
	IPAddress      netip.Addr
	UserAgent      string
	Browser        string
	BrowserVersion string
	OS             string
	DeviceType     string
	CountryCode    string
	City           string
	LastSeenAt     time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type ClientInfo struct {
	IPAddress      netip.Addr
	UserAgent      string
	Browser        string
	BrowserVersion string
	OS             string
	DeviceType     string
}

type SessionLookup struct {
	Session Session
}

type SessionSummary struct {
	ID             uuid.UUID
	CreatedAt      time.Time
	LastSeenAt     time.Time
	ExpiresAt      time.Time
	IPAddress      netip.Addr
	Browser        string
	BrowserVersion string
	OS             string
	DeviceType     string
	CountryCode    string
	City           string
}
