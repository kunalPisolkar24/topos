package config

import "time"

const (
	defaultPort               = 8090
	defaultDrain              = 5 * time.Second
	minCredentialChars        = 16
	defaultSessionTTL         = 7 * 24 * time.Hour
	defaultSessionMaxLifetime = 14 * 24 * time.Hour
	defaultQueryTimeout       = 3 * time.Second
	defaultLockTTL            = 10 * time.Second
	lockTTLSlack              = time.Second
	defaultRateLimitReadMax   = 120
	defaultRateLimitWriteMax  = 20
	defaultLogLevel           = "info"

	defaultArgon2MemoryKiB   = 19 * 1024
	defaultArgon2Iterations  = 2
	defaultArgon2Parallelism = 1
	// Caps mirror the password package's verify bounds: a configured cost
	// above them would mint hashes that Verify then rejects.
	maxArgon2MemoryKiB   = 64 * 1024
	maxArgon2Iterations  = 10
	maxArgon2Parallelism = 4

	defaultPostgresMaxConns          = 10
	defaultPostgresMinIdleConns      = 2
	defaultPostgresMaxConnIdleTime   = 30 * time.Minute
	defaultPostgresMaxConnLifetime   = time.Hour
	defaultPostgresHealthCheckPeriod = time.Minute
	defaultPostgresConnectTimeout    = 5 * time.Second
	defaultRedisPoolSize             = 10
	defaultRedisMinIdleConns         = 2
	defaultRedisConnMaxIdleTime      = 30 * time.Minute
	defaultRedisPoolTimeout          = 4 * time.Second
	defaultRedisDialTimeout          = 5 * time.Second
	defaultRedisReadTimeout          = 3 * time.Second
	defaultRedisWriteTimeout         = 3 * time.Second
)
