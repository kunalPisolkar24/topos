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
	APIKey                      string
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
	QueryTimeout                time.Duration
	LockTTL                     time.Duration
	RateLimitReadMax            int
	RateLimitCreateMax          int
	RateLimitWriteMax           int
	OTelEndpoint                string
	NewRelicKey                 string
	OTelName                    string
	OTelVersion                 string
	OTelSampleRatio             float64
	LogLevel                    string
	DeploymentEnvironment       string
}

func defaultConfig() Config {
	return Config{
		Port:               defaultPort,
		DrainTimeout:       defaultDrain,
		MongoDatabase:      defaultMongoDatabase,
		QueryTimeout:       defaultQueryTimeout,
		LockTTL:            defaultLockTTL,
		RateLimitReadMax:   defaultRateLimitReadMax,
		RateLimitCreateMax: defaultRateLimitCreateMax,
		RateLimitWriteMax:  defaultRateLimitWriteMax,
		LogLevel:           defaultLogLevel,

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
}

func Resolve(source Source) (Config, error) {
	cfg := defaultConfig()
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
	if err := resolveLockTTL(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveRateLimits(source, &cfg); err != nil {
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

func resolveLockTTL(source Source, cfg *Config) error {
	if err := resolveDuration(source, "QUERY_TIMEOUT", &cfg.QueryTimeout); err != nil {
		return err
	}
	if err := resolveDuration(source, "LOCK_TTL", &cfg.LockTTL); err != nil {
		return err
	}
	if cfg.LockTTL <= cfg.QueryTimeout+lockTTLSlack {
		return fmt.Errorf("config: LOCK_TTL must exceed the query timeout (%s) by at least %s", cfg.QueryTimeout, lockTTLSlack)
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

func resolvePoolPair(source Source, maxKey, minKey string, max, min *int) error {
	resolvedMax, err := resolvePositiveInt(source, maxKey, *max)
	if err != nil {
		return err
	}
	*max = resolvedMax
	resolvedMin, err := resolvePositiveInt(source, minKey, *min)
	if err != nil {
		return err
	}
	*min = resolvedMin
	if *min > *max {
		return fmt.Errorf("config: %s (%d) must not exceed %s (%d)", minKey, *min, maxKey, *max)
	}
	return nil
}

func resolveRateLimits(source Source, cfg *Config) error {
	read, err := resolvePositiveInt(source, "RATE_LIMIT_READ_MAX", defaultRateLimitReadMax)
	if err != nil {
		return err
	}
	create, err := resolvePositiveInt(source, "RATE_LIMIT_CREATE_MAX", defaultRateLimitCreateMax)
	if err != nil {
		return err
	}
	write, err := resolvePositiveInt(source, "RATE_LIMIT_WRITE_MAX", defaultRateLimitWriteMax)
	if err != nil {
		return err
	}
	cfg.RateLimitReadMax = read
	cfg.RateLimitCreateMax = create
	cfg.RateLimitWriteMax = write
	return nil
}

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

func resolveMongoPool(source Source, cfg *Config) error {
	if err := resolvePoolPair(source, "MONGO_MAX_POOL_SIZE", "MONGO_MIN_POOL_SIZE", &cfg.MongoMaxPoolSize, &cfg.MongoMinPoolSize); err != nil {
		return err
	}
	if err := resolveDuration(source, "MONGO_MAX_CONN_IDLE_TIME", &cfg.MongoMaxConnIdleTime); err != nil {
		return err
	}
	if err := resolveDuration(source, "MONGO_CONNECT_TIMEOUT", &cfg.MongoConnectTimeout); err != nil {
		return err
	}
	return resolveDuration(source, "MONGO_SERVER_SELECTION_TIMEOUT", &cfg.MongoServerSelectionTimeout)
}

func resolveRedisPool(source Source, cfg *Config) error {
	if err := resolvePoolPair(source, "REDIS_POOL_SIZE", "REDIS_MIN_IDLE_CONNS", &cfg.RedisPoolSize, &cfg.RedisMinIdleConns); err != nil {
		return err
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
		if err != nil || math.IsNaN(ratio) || ratio <= 0 || ratio > 1 {
			return fmt.Errorf("config: OTEL_TRACE_SAMPLE_RATIO must lie in the interval (0, 1]; got %q", trimmed)
		}
		cfg.OTelSampleRatio = ratio
	}
	return nil
}
