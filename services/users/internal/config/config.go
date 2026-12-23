// Package config resolves the boot config per deployment plane.
package config

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Config is the typed boot contract; plane keys without a field are ignored.
type Config struct {
	Port                      int
	DrainTimeout              time.Duration
	APIKey                    string
	GoogleClientID            string
	DatabaseURL               string
	PostgresMaxConns          int
	PostgresMinIdleConns      int
	PostgresMaxConnIdleTime   time.Duration
	PostgresMaxConnLifetime   time.Duration
	PostgresHealthCheckPeriod time.Duration
	PostgresConnectTimeout    time.Duration
	RedisEndpoint             string
	RedisPoolSize             int
	RedisMinIdleConns         int
	RedisConnMaxIdleTime      time.Duration
	RedisPoolTimeout          time.Duration
	RedisDialTimeout          time.Duration
	RedisReadTimeout          time.Duration
	RedisWriteTimeout         time.Duration
	SessionTTL                time.Duration
	SessionMaxLifetime        time.Duration
	QueryTimeout              time.Duration
	LockTTL                   time.Duration
	RateLimitReadMax          int
	RateLimitWriteMax         int
	GeoTrackingEnabled        bool
	IPGeolocationAPIKey       string
	ChatsURL                  string
	ChatsAPIKey               string
	ChatsTimeout              time.Duration
	InferenceURL              string
	InferenceAPIKey           string
	InferenceTimeout          time.Duration
	PaddleAPIKey              string
	PaddleTimeout             time.Duration
	PaddleEnvironment         string
	UsageDailyLimit           int
	OTelEndpoint              string
	NewRelicKey               string
	OTelName                  string
	OTelVersion               string
	OTelSampleRatio           float64
	LogLevel                  string
	DeploymentEnvironment     string
}

// Resolve reads one plane source: PORT and API_KEY fail the boot, while an
// unreadable DRAIN_TIMEOUT falls back to the safe default.
func Resolve(source Source) (Config, error) {
	cfg := Config{
		Port:               defaultPort,
		DrainTimeout:       defaultDrain,
		SessionTTL:         defaultSessionTTL,
		SessionMaxLifetime: defaultSessionMaxLifetime,
		QueryTimeout:       defaultQueryTimeout,
		LockTTL:            defaultLockTTL,
		RateLimitReadMax:   defaultRateLimitReadMax,
		RateLimitWriteMax:  defaultRateLimitWriteMax,
		ChatsTimeout:       defaultChatsTimeout,
		InferenceTimeout:   defaultInferenceTimeout,
		PaddleTimeout:      defaultPaddleTimeout,
		UsageDailyLimit:    defaultUsageDailyLimit,
		LogLevel:           defaultLogLevel,

		PostgresMaxConns:          defaultPostgresMaxConns,
		PostgresMinIdleConns:      defaultPostgresMinIdleConns,
		PostgresMaxConnIdleTime:   defaultPostgresMaxConnIdleTime,
		PostgresMaxConnLifetime:   defaultPostgresMaxConnLifetime,
		PostgresHealthCheckPeriod: defaultPostgresHealthCheckPeriod,
		PostgresConnectTimeout:    defaultPostgresConnectTimeout,
		RedisPoolSize:             defaultRedisPoolSize,
		RedisMinIdleConns:         defaultRedisMinIdleConns,
		RedisConnMaxIdleTime:      defaultRedisConnMaxIdleTime,
		RedisPoolTimeout:          defaultRedisPoolTimeout,
		RedisDialTimeout:          defaultRedisDialTimeout,
		RedisReadTimeout:          defaultRedisReadTimeout,
		RedisWriteTimeout:         defaultRedisWriteTimeout,
	}
	if raw, ok := source.Get("PORT"); ok {
		port, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil || port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("config: PORT must be an integer between 1 and 65535; got %q", raw)
		}
		cfg.Port = port
	}
	if raw, ok := source.Get("DRAIN_TIMEOUT"); ok {
		drain, err := time.ParseDuration(strings.TrimSpace(raw))
		if err == nil && drain > 0 {
			cfg.DrainTimeout = drain
		}
	}
	if err := resolveDatabaseURL(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveRedis(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolvePostgresPool(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveRedisPool(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveAPIKey(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveGoogleClientID(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveDuration(source, "QUERY_TIMEOUT", &cfg.QueryTimeout); err != nil {
		return Config{}, err
	}
	if err := resolveDuration(source, "SESSION_TTL", &cfg.SessionTTL); err != nil {
		return Config{}, err
	}
	if err := resolveDuration(source, "SESSION_MAX_LIFETIME", &cfg.SessionMaxLifetime); err != nil {
		return Config{}, err
	}
	if cfg.SessionMaxLifetime < cfg.SessionTTL {
		return Config{}, fmt.Errorf("config: SESSION_MAX_LIFETIME (%s) must be at least SESSION_TTL (%s)", cfg.SessionMaxLifetime, cfg.SessionTTL)
	}
	if err := resolveDuration(source, "LOCK_TTL", &cfg.LockTTL); err != nil {
		return Config{}, err
	}
	if cfg.LockTTL <= cfg.QueryTimeout+lockTTLSlack {
		return Config{}, fmt.Errorf("config: LOCK_TTL must exceed QUERY_TIMEOUT by at least %s", lockTTLSlack)
	}
	if err := resolveRateLimits(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveGeoTracking(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveDownstreams(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolvePaddle(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveUsageDailyLimit(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveObservability(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveLogging(source, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func resolveLogging(source Source, cfg *Config) error {
	raw, ok := source.Get("LOG_LEVEL")
	if !ok {
		return nil
	}
	level := strings.ToLower(strings.TrimSpace(raw))
	if level == "" {
		return nil
	}
	switch level {
	case "debug", "info", "warn", "error":
		cfg.LogLevel = level
		return nil
	}
	return fmt.Errorf("config: LOG_LEVEL must be one of debug, info, warn, error; got %q", raw)
}

func resolveObservability(source Source, cfg *Config) error {
	if raw, ok := source.Get("OTEL_EXPORTER_OTLP_ENDPOINT"); ok {
		endpoint := strings.TrimSpace(raw)
		if endpoint != "" {
			key, _ := source.Get("NEW_RELIC_LICENSE_KEY")
			key = strings.TrimSpace(key)
			if len(key) < minCredentialChars {
				return fmt.Errorf(
					"config: OTEL_EXPORTER_OTLP_ENDPOINT is set, so NEW_RELIC_LICENSE_KEY must be at least %d characters (the ingest license key)",
					minCredentialChars)
			}
			cfg.OTelEndpoint = endpoint
			cfg.NewRelicKey = key
		}
	}
	if raw, ok := source.Get("OTEL_SERVICE_NAME"); ok {
		if name := strings.TrimSpace(raw); name != "" {
			cfg.OTelName = name
		}
	}
	if raw, ok := source.Get("OTEL_SERVICE_VERSION"); ok {
		if version := strings.TrimSpace(raw); version != "" {
			cfg.OTelVersion = version
		}
	}
	if raw, ok := source.Get("OTEL_TRACE_SAMPLE_RATIO"); ok {
		trimmed := strings.TrimSpace(raw)
		ratio, err := strconv.ParseFloat(trimmed, 64)
		if err != nil || math.IsNaN(ratio) || ratio <= 0 || ratio > 1 {
			return fmt.Errorf("config: OTEL_TRACE_SAMPLE_RATIO must lie in the interval (0, 1]; got %q", trimmed)
		}
		cfg.OTelSampleRatio = ratio
	}
	return nil
}

func resolveUsageDailyLimit(source Source, cfg *Config) error {
	raw, ok := source.Get("USAGE_DAILY_LIMIT")
	if !ok {
		return nil
	}
	trimmed := strings.TrimSpace(raw)
	limit, err := strconv.Atoi(trimmed)
	if err != nil || limit < 0 {
		return fmt.Errorf("config: USAGE_DAILY_LIMIT must be a non-negative integer (0 means unlimited); got %q", trimmed)
	}
	cfg.UsageDailyLimit = limit
	return nil
}

func resolveGeoTracking(source Source, cfg *Config) error {
	if raw, ok := source.Get("GEO_TRACKING_ENABLED"); ok {
		enabled, err := strconv.ParseBool(strings.TrimSpace(raw))
		if err != nil {
			return fmt.Errorf("config: GEO_TRACKING_ENABLED must be a boolean; got %q", raw)
		}
		cfg.GeoTrackingEnabled = enabled
	}
	if raw, ok := source.Get("IPGEOLOCATION_API_KEY"); ok {
		cfg.IPGeolocationAPIKey = strings.TrimSpace(raw)
	}
	if cfg.GeoTrackingEnabled && cfg.IPGeolocationAPIKey == "" {
		return fmt.Errorf("config: IPGEOLOCATION_API_KEY is required when GEO_TRACKING_ENABLED is true")
	}
	return nil
}

func resolveRateLimits(source Source, cfg *Config) error {
	read, err := resolveRateLimitMax(source, "RATE_LIMIT_READ_MAX", defaultRateLimitReadMax)
	if err != nil {
		return err
	}
	write, err := resolveRateLimitMax(source, "RATE_LIMIT_WRITE_MAX", defaultRateLimitWriteMax)
	if err != nil {
		return err
	}
	cfg.RateLimitReadMax = read
	cfg.RateLimitWriteMax = write
	return nil
}

func resolveRateLimitMax(source Source, key string, fallback int) (int, error) {
	return resolvePositiveInt(source, key, fallback)
}

// resolvePositiveInt parses an optional positive count: absent or blank
// keeps the fallback, anything else must be a positive 32-bit integer so
// counts map onto pool fields (pgx uses int32) without wrapping.
func resolvePositiveInt(source Source, key string, fallback int) (int, error) {
	raw, ok := source.Get(key)
	if !ok {
		return fallback, nil
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fallback, nil
	}
	value, err := strconv.ParseInt(trimmed, 10, 32)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("config: %s must be a positive integer; got %q", key, trimmed)
	}
	return int(value), nil
}

// resolveDatabaseURL reads the postgres DSN; the URL carries the credentials,
// so an unset or malformed value would leave the service unable to reach its
// store at boot.
func resolveDatabaseURL(source Source, cfg *Config) error {
	raw, ok := source.Get("DATABASE_URL")
	if !ok {
		return fmt.Errorf("config: DATABASE_URL is required; set it in infra/environments/.env (dev) or the secrets plane (prod)")
	}
	dsn := strings.TrimSpace(raw)
	if !databaseURLShaped(dsn) {
		return fmt.Errorf("config: DATABASE_URL must be a postgres:// or postgresql:// URL")
	}
	cfg.DatabaseURL = dsn
	return nil
}

func databaseURLShaped(dsn string) bool {
	return strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://")
}

// resolveRedis reads the cache endpoint; serverless enforces TLS in transit
// and carries no password, so a rediss:// endpoint needs no credential.
func resolveRedis(source Source, cfg *Config) error {
	raw, ok := source.Get("REDIS_ENDPOINT")
	if !ok {
		return fmt.Errorf("config: REDIS_ENDPOINT is required; set it in infra/environments/.env (dev) or the SSM plane (prod)")
	}
	endpoint := strings.TrimSpace(raw)
	if !redisEndpointShaped(endpoint) {
		return fmt.Errorf("config: REDIS_ENDPOINT must be a redis:// or rediss:// endpoint")
	}
	cfg.RedisEndpoint = endpoint
	return nil
}

func redisEndpointShaped(endpoint string) bool {
	return strings.HasPrefix(endpoint, "redis://") || strings.HasPrefix(endpoint, "rediss://")
}

// resolvePostgresPool reads the pgxpool tuning; absent keys keep the
// defaults seeded in Resolve, so a plane that sets none boots unchanged.
func resolvePostgresPool(source Source, cfg *Config) error {
	maxConns, err := resolvePositiveInt(source, "POSTGRES_MAX_CONNS", cfg.PostgresMaxConns)
	if err != nil {
		return err
	}
	cfg.PostgresMaxConns = maxConns
	minIdle, err := resolvePositiveInt(source, "POSTGRES_MIN_IDLE_CONNS", cfg.PostgresMinIdleConns)
	if err != nil {
		return err
	}
	cfg.PostgresMinIdleConns = minIdle
	if cfg.PostgresMinIdleConns > cfg.PostgresMaxConns {
		return fmt.Errorf("config: POSTGRES_MIN_IDLE_CONNS (%d) must not exceed POSTGRES_MAX_CONNS (%d)", cfg.PostgresMinIdleConns, cfg.PostgresMaxConns)
	}
	if err := resolveDuration(source, "POSTGRES_MAX_CONN_IDLE_TIME", &cfg.PostgresMaxConnIdleTime); err != nil {
		return err
	}
	if err := resolveDuration(source, "POSTGRES_MAX_CONN_LIFETIME", &cfg.PostgresMaxConnLifetime); err != nil {
		return err
	}
	if err := resolveDuration(source, "POSTGRES_HEALTH_CHECK_PERIOD", &cfg.PostgresHealthCheckPeriod); err != nil {
		return err
	}
	return resolveDuration(source, "POSTGRES_CONNECT_TIMEOUT", &cfg.PostgresConnectTimeout)
}

// resolveRedisPool reads the go-redis pool tuning under the same
// absent-keeps-default rule as the Postgres pool.
func resolveRedisPool(source Source, cfg *Config) error {
	poolSize, err := resolvePositiveInt(source, "REDIS_POOL_SIZE", cfg.RedisPoolSize)
	if err != nil {
		return err
	}
	cfg.RedisPoolSize = poolSize
	minIdle, err := resolvePositiveInt(source, "REDIS_MIN_IDLE_CONNS", cfg.RedisMinIdleConns)
	if err != nil {
		return err
	}
	cfg.RedisMinIdleConns = minIdle
	if cfg.RedisMinIdleConns > cfg.RedisPoolSize {
		return fmt.Errorf("config: REDIS_MIN_IDLE_CONNS (%d) must not exceed REDIS_POOL_SIZE (%d)", cfg.RedisMinIdleConns, cfg.RedisPoolSize)
	}
	if err := resolveDuration(source, "REDIS_CONN_MAX_IDLE_TIME", &cfg.RedisConnMaxIdleTime); err != nil {
		return err
	}
	if err := resolveDuration(source, "REDIS_POOL_TIMEOUT", &cfg.RedisPoolTimeout); err != nil {
		return err
	}
	if err := resolveDuration(source, "REDIS_DIAL_TIMEOUT", &cfg.RedisDialTimeout); err != nil {
		return err
	}
	if err := resolveDuration(source, "REDIS_READ_TIMEOUT", &cfg.RedisReadTimeout); err != nil {
		return err
	}
	return resolveDuration(source, "REDIS_WRITE_TIMEOUT", &cfg.RedisWriteTimeout)
}

// resolveAPIKey reads the service credential; an unset or short key would
// leave the service unable to authenticate its callers.
func resolveAPIKey(source Source, cfg *Config) error {
	raw, ok := source.Get("API_KEY")
	if !ok {
		return fmt.Errorf("config: API_KEY is required; set it in infra/environments/.env (dev) or the secrets plane (prod)")
	}
	key := strings.TrimSpace(raw)
	if len(key) < minCredentialChars {
		return fmt.Errorf("config: API_KEY must be at least %d characters", minCredentialChars)
	}
	cfg.APIKey = key
	return nil
}

// resolveGoogleClientID reads the audience expected on Google ID tokens so a
// token issued to another client cannot be used to sign in.
func resolveGoogleClientID(source Source, cfg *Config) error {
	raw, ok := source.Get("GOOGLE_CLIENT_ID")
	if !ok || strings.TrimSpace(raw) == "" {
		return fmt.Errorf("config: GOOGLE_CLIENT_ID is required; set it in infra/environments/.env (dev) or the SSM plane (prod)")
	}
	cfg.GoogleClientID = strings.TrimSpace(raw)
	return nil
}

func resolveDuration(source Source, key string, target *time.Duration) error {
	raw, ok := source.Get(key)
	if !ok {
		return nil
	}
	value, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil || value <= 0 {
		return fmt.Errorf("config: %s must be a positive Go duration; got %q", key, raw)
	}
	*target = value
	return nil
}

func resolveDownstreams(source Source, cfg *Config) error {
	if err := resolveDownstream(source, "CHATS_URL", "CHATS_API_KEY", &cfg.ChatsURL, &cfg.ChatsAPIKey); err != nil {
		return err
	}
	if err := resolveDownstream(source, "INFERENCE_URL", "INFERENCE_API_KEY", &cfg.InferenceURL, &cfg.InferenceAPIKey); err != nil {
		return err
	}
	if err := resolveDuration(source, "CHATS_TIMEOUT", &cfg.ChatsTimeout); err != nil {
		return err
	}
	return resolveDuration(source, "INFERENCE_TIMEOUT", &cfg.InferenceTimeout)
}

func resolveDownstream(source Source, urlKey, keyKey string, urlTarget, keyTarget *string) error {
	rawURL, _ := source.Get(urlKey)
	rawKey, _ := source.Get(keyKey)
	endpoint := strings.TrimSpace(rawURL)
	key := strings.TrimSpace(rawKey)
	if endpoint == "" && key == "" {
		return nil
	}
	if endpoint == "" {
		return fmt.Errorf("config: %s is set without %s", keyKey, urlKey)
	}
	if key == "" {
		return fmt.Errorf("config: %s is required when %s is set", keyKey, urlKey)
	}
	if len(key) < minCredentialChars {
		return fmt.Errorf("config: %s must be at least %d characters", keyKey, minCredentialChars)
	}
	if !downstreamURLShaped(endpoint) {
		return fmt.Errorf("config: %s must be an http:// or https:// URL with a host; got %q", urlKey, endpoint)
	}
	*urlTarget = endpoint
	*keyTarget = key
	return nil
}

func resolvePaddle(source Source, cfg *Config) error {
	if raw, ok := source.Get("PADDLE_API_KEY"); ok {
		key := strings.TrimSpace(raw)
		if key != "" && len(key) < minCredentialChars {
			return fmt.Errorf("config: PADDLE_API_KEY must be at least %d characters", minCredentialChars)
		}
		cfg.PaddleAPIKey = key
	}
	cfg.PaddleEnvironment = "sandbox"
	if raw, ok := source.Get("PADDLE_ENVIRONMENT"); ok {
		environment := strings.TrimSpace(raw)
		if environment != "" {
			if environment != "sandbox" && environment != "production" {
				return fmt.Errorf("config: PADDLE_ENVIRONMENT must be sandbox or production; got %q", raw)
			}
			cfg.PaddleEnvironment = environment
		}
	}
	return resolveDuration(source, "PADDLE_TIMEOUT", &cfg.PaddleTimeout)
}

func downstreamURLShaped(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}
