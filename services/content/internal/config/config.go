package config

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port                        int
	DrainTimeout                time.Duration
	OTelEndpoint                string
	NewRelicKey                 string
	OTelName                    string
	OTelVersion                 string
	OTelSampleRatio             float64
	LogLevel                    string
	MongoURI                    string
	MongoDatabase               string
	MongoMaxPoolSize            int
	MongoMinPoolSize            int
	MongoMaxConnIdleTime        time.Duration
	MongoConnectTimeout         time.Duration
	MongoServerSelectionTimeout time.Duration
	RedisEndpoint               string
	RedisPoolSize               int
	RedisMinIdleConns           int
	RedisConnMaxIdleTime        time.Duration
	RedisPoolTimeout            time.Duration
	RedisDialTimeout            time.Duration
	RedisReadTimeout            time.Duration
	RedisWriteTimeout           time.Duration
	APIKey                      string
	LockTTL                     time.Duration

	RateLimitReadMax   int
	RateLimitCreateMax int
	RateLimitWriteMax  int
}

// Resolve reads one plane source: numeric bounds fail closed, PORT and the
// OTel gate fail the boot, and a set OTel endpoint demands the license key.
func Resolve(source Source) (Config, error) {
	cfg := Config{
		Port:            defaultPort,
		DrainTimeout:    defaultDrain,
		OTelName:        defaultOTelName,
		OTelVersion:     defaultOTelVersion,
		OTelSampleRatio: defaultSampleRatio,
		LogLevel:        defaultLogLevel,
		MongoDatabase:   defaultMongoDatabase,
		LockTTL:         defaultLockTTL,

		MongoMaxPoolSize:            defaultMongoMaxPoolSize,
		MongoMinPoolSize:            defaultMongoMinPoolSize,
		MongoMaxConnIdleTime:        defaultMongoMaxConnIdleTime,
		MongoConnectTimeout:         defaultMongoConnectTimeout,
		MongoServerSelectionTimeout: defaultMongoServerSelectionTimeout,
		RedisPoolSize:               defaultRedisPoolSize,
		RedisMinIdleConns:           defaultRedisMinIdleConns,
		RedisConnMaxIdleTime:        defaultRedisConnMaxIdleTime,
		RedisPoolTimeout:            defaultRedisPoolTimeout,
		RedisDialTimeout:            defaultRedisDialTimeout,
		RedisReadTimeout:            defaultRedisReadTimeout,
		RedisWriteTimeout:           defaultRedisWriteTimeout,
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
	if err := resolveObservability(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveLogging(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveMongo(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveMongoPool(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveRedis(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveRedisPool(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveAPIKey(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveRateLimits(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveLockTTL(source, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// A lock must outlive the slowest source read it protects, or two workers can
// fill the same cold key after the first lock expires.
func resolveLockTTL(source Source, cfg *Config) error {
	if err := resolveDuration(source, "LOCK_TTL", &cfg.LockTTL); err != nil {
		return err
	}
	if cfg.LockTTL <= cfg.MongoServerSelectionTimeout+lockTTLSlack {
		return fmt.Errorf("config: LOCK_TTL must exceed the mongo server selection timeout (%s) by at least %s", cfg.MongoServerSelectionTimeout, lockTTLSlack)
	}
	return nil
}

func resolveDuration(source Source, key string, target *time.Duration) error {
	raw, ok := source.Get(key)
	if !ok {
		return nil
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	value, err := time.ParseDuration(trimmed)
	if err != nil || value <= 0 {
		return fmt.Errorf("config: %s must be a positive duration; got %q", key, trimmed)
	}
	*target = value
	return nil
}

func resolveRateLimits(source Source, cfg *Config) error {
	read, err := resolveRateLimitMax(source, "RATE_LIMIT_READ_MAX", defaultRateLimitReadMax)
	if err != nil {
		return err
	}
	create, err := resolveRateLimitMax(source, "RATE_LIMIT_CREATE_MAX", defaultRateLimitCreateMax)
	if err != nil {
		return err
	}
	write, err := resolveRateLimitMax(source, "RATE_LIMIT_WRITE_MAX", defaultRateLimitWriteMax)
	if err != nil {
		return err
	}
	cfg.RateLimitReadMax = read
	cfg.RateLimitCreateMax = create
	cfg.RateLimitWriteMax = write
	return nil
}

func resolveRateLimitMax(source Source, key string, fallback int) (int, error) {
	return resolvePositiveInt(source, key, fallback)
}

// resolvePositiveInt parses an optional positive count: absent or blank
// keeps the fallback, anything else must be a positive 32-bit integer.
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

// resolveAPIKey reads the service credential; API_KEY is required and must
// clear the credential floor, because an unset key would authenticate everyone.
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

// resolveMongoPool reads the mongo pool tuning; absent keys keep the
// defaults seeded in Resolve, so a plane that sets none boots unchanged.
func resolveMongoPool(source Source, cfg *Config) error {
	maxPool, err := resolvePositiveInt(source, "MONGO_MAX_POOL_SIZE", cfg.MongoMaxPoolSize)
	if err != nil {
		return err
	}
	cfg.MongoMaxPoolSize = maxPool
	minPool, err := resolvePositiveInt(source, "MONGO_MIN_POOL_SIZE", cfg.MongoMinPoolSize)
	if err != nil {
		return err
	}
	cfg.MongoMinPoolSize = minPool
	if cfg.MongoMinPoolSize > cfg.MongoMaxPoolSize {
		return fmt.Errorf("config: MONGO_MIN_POOL_SIZE (%d) must not exceed MONGO_MAX_POOL_SIZE (%d)", cfg.MongoMinPoolSize, cfg.MongoMaxPoolSize)
	}
	if err := resolveDuration(source, "MONGO_MAX_CONN_IDLE_TIME", &cfg.MongoMaxConnIdleTime); err != nil {
		return err
	}
	if err := resolveDuration(source, "MONGO_CONNECT_TIMEOUT", &cfg.MongoConnectTimeout); err != nil {
		return err
	}
	return resolveDuration(source, "MONGO_SERVER_SELECTION_TIMEOUT", &cfg.MongoServerSelectionTimeout)
}

// resolveRedisPool reads the go-redis pool tuning under the same
// absent-keeps-default rule as the mongo pool.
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

func resolveMongo(source Source, cfg *Config) error {
	raw, ok := source.Get("MONGO_URI")
	if !ok {
		return fmt.Errorf("config: MONGO_URI is required; set it in infra/environments/.env (dev) or the secrets plane (prod)")
	}
	uri := strings.TrimSpace(raw)
	if !mongoURIShaped(uri) {
		return fmt.Errorf("config: MONGO_URI must be a mongodb:// or mongodb+srv:// URI")
	}
	cfg.MongoURI = uri
	if raw, ok := source.Get("MONGO_DATABASE"); ok {
		if name := strings.TrimSpace(raw); name != "" {
			cfg.MongoDatabase = name
		}
	}
	return nil
}

func mongoURIShaped(uri string) bool {
	return strings.HasPrefix(uri, "mongodb://") || strings.HasPrefix(uri, "mongodb+srv://")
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
		// NaN parses cleanly and defeats both bounds checks, so it is refused explicitly.
		if err != nil || math.IsNaN(ratio) || ratio <= 0 || ratio > 1 {
			return fmt.Errorf("config: OTEL_TRACE_SAMPLE_RATIO must lie in the interval (0, 1]; got %q", trimmed)
		}
		cfg.OTelSampleRatio = ratio
	}
	return nil
}
