package config

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port                          int
	DrainTimeout                  time.Duration
	UsersBaseURL                  string
	UsersAPIKey                   string
	ContentBaseURL                string
	ContentAPIKey                 string
	JobTimeout                    time.Duration
	SessionCleanupBatchLimit      int
	OutboxBatchLimit              int
	OutboxClaimLease              time.Duration
	KafkaBrokers                  []string
	KafkaPostsPartitions          int
	KafkaUserInteractedPartitions int
	KafkaAuth                     string
	SessionCleanupSpec            string
	OutboxRelaySpec               string
	OTelEndpoint                  string
	NewRelicKey                   string
	OTelName                      string
	OTelVersion                   string
	OTelSampleRatio               float64
	LogLevel                      string
}

func Resolve(source Source) (Config, error) {
	cfg := Config{
		Port:                          defaultPort,
		DrainTimeout:                  defaultDrain,
		JobTimeout:                    defaultJobTimeout,
		SessionCleanupBatchLimit:      defaultBatchLimit,
		OutboxBatchLimit:              defaultOutboxBatchLimit,
		OutboxClaimLease:              defaultOutboxClaimLease,
		KafkaPostsPartitions:          defaultPostsPartitions,
		KafkaUserInteractedPartitions: defaultUserInteractedPartitions,
		KafkaAuth:                     defaultKafkaAuth,
		OTelName:                      defaultOTelName,
		OTelVersion:                   defaultOTelVersion,
		OTelSampleRatio:               defaultSampleRatio,
		LogLevel:                      defaultLogLevel,
	}
	if raw, ok := source.Get("PORT"); ok {
		port, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil || port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("config: PORT must be an integer between 1 and 65535; got %q", raw)
		}
		cfg.Port = port
	}
	if err := resolveDuration(source, "DRAIN_TIMEOUT", &cfg.DrainTimeout); err != nil {
		return Config{}, err
	}
	base, err := baseURL(source, "USERS_BASE_URL")
	if err != nil {
		return Config{}, err
	}
	cfg.UsersBaseURL = base
	apiKey, err := credential(source, "USERS_API_KEY", "users API key")
	if err != nil {
		return Config{}, err
	}
	cfg.UsersAPIKey = apiKey
	contentBase, err := baseURL(source, "CONTENT_BASE_URL")
	if err != nil {
		return Config{}, err
	}
	cfg.ContentBaseURL = contentBase
	contentAPIKey, err := credential(source, "CONTENT_API_KEY", "content API key")
	if err != nil {
		return Config{}, err
	}
	cfg.ContentAPIKey = contentAPIKey
	brokers, err := kafkaBrokers(source)
	if err != nil {
		return Config{}, err
	}
	cfg.KafkaBrokers = brokers
	if raw, ok := source.Get("KAFKA_AUTH"); ok {
		auth := strings.ToLower(strings.TrimSpace(raw))
		if auth != "" {
			if auth != kafkaAuthPlain && auth != kafkaAuthIAM {
				return Config{}, fmt.Errorf("config: KAFKA_AUTH must be %q or %q; got %q", kafkaAuthPlain, kafkaAuthIAM, raw)
			}
			cfg.KafkaAuth = auth
		}
	}
	if err := resolveDuration(source, "JOB_TIMEOUT", &cfg.JobTimeout); err != nil {
		return Config{}, err
	}
	if err := resolveDuration(source, "OUTBOX_CLAIM_LEASE", &cfg.OutboxClaimLease); err != nil {
		return Config{}, err
	}
	cfg.SessionCleanupBatchLimit = resolveCappedLimit(source, "SESSION_CLEANUP_BATCH_LIMIT", defaultBatchLimit)
	cfg.OutboxBatchLimit = resolveCappedLimit(source, "OUTBOX_BATCH_LIMIT", defaultOutboxBatchLimit)
	cfg.KafkaPostsPartitions = resolveCappedLimit(source, "KAFKA_POSTS_TOPIC_PARTITIONS", defaultPostsPartitions)
	cfg.KafkaUserInteractedPartitions = resolveCappedLimit(source, "KAFKA_USER_INTERACTED_TOPIC_PARTITIONS", defaultUserInteractedPartitions)
	if raw, ok := source.Get("SESSION_CLEANUP_SPEC"); ok {
		cfg.SessionCleanupSpec = strings.TrimSpace(raw)
	}
	if raw, ok := source.Get("OUTBOX_RELAY_SPEC"); ok {
		cfg.OutboxRelaySpec = strings.TrimSpace(raw)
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

func baseURL(source Source, key string) (string, error) {
	raw, _ := source.Get(key)
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", fmt.Errorf("config: %s must be an http(s) URL; got %q", key, raw)
	}
	return strings.TrimSuffix(parsed.String(), "/"), nil
}

func credential(source Source, key, purpose string) (string, error) {
	raw, _ := source.Get(key)
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("config: %s is mandatory in every plane; export the %s before the boot", key, purpose)
	}
	if len(trimmed) < minCredentialChars {
		return "", fmt.Errorf("config: %s must be at least %d characters", key, minCredentialChars)
	}
	return trimmed, nil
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

func kafkaBrokers(source Source) ([]string, error) {
	raw, _ := source.Get("KAFKA_BROKERS")
	var brokers []string
	for _, broker := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(broker); trimmed != "" {
			brokers = append(brokers, trimmed)
		}
	}
	if len(brokers) == 0 {
		return nil, fmt.Errorf("config: KAFKA_BROKERS is mandatory in every plane; export the kafka brokers before the boot")
	}
	return brokers, nil
}

func resolveCappedLimit(source Source, key string, fallback int) int {
	raw, ok := source.Get(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback
	}
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || value < 1 || value > maxBatchLimit {
		return fallback
	}
	return value
}
