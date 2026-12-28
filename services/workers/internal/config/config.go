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
	Port                int
	DrainTimeout        time.Duration
	ContentBaseURL      string
	ContentAPIKey       string
	AIBaseURL           string
	AIAPIKey            string
	KafkaBrokers        []string
	KafkaAuth           string
	KafkaDLQTopic       string
	KafkaGroupID        string
	KafkaProcessTimeout time.Duration
	KafkaMaxAttempts    int
	KafkaRetryBackoff   time.Duration
	OTelEndpoint        string
	NewRelicKey         string
	OTelName            string
	OTelVersion         string
	OTelSampleRatio     float64
	LogLevel            string
}

func Resolve(source Source) (Config, error) {
	cfg := Config{
		Port:                defaultPort,
		DrainTimeout:        defaultDrain,
		KafkaAuth:           defaultKafkaAuth,
		KafkaDLQTopic:       defaultKafkaDLQTopic,
		KafkaGroupID:        defaultKafkaGroupID,
		KafkaProcessTimeout: defaultKafkaProcessTimeout,
		KafkaMaxAttempts:    defaultKafkaMaxAttempts,
		KafkaRetryBackoff:   defaultKafkaRetryBackoff,
		OTelName:            defaultOTelName,
		OTelVersion:         defaultOTelVersion,
		OTelSampleRatio:     defaultSampleRatio,
		LogLevel:            defaultLogLevel,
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
	if err := resolveUpstreams(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveKafka(source, &cfg); err != nil {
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

func resolveUpstreams(source Source, cfg *Config) error {
	contentBase, contentKey, err := upstream(source, "CONTENT_BASE_URL", "CONTENT_API_KEY", "content API key")
	if err != nil {
		return err
	}
	cfg.ContentBaseURL = contentBase
	cfg.ContentAPIKey = contentKey
	aiBase, aiKey, err := upstream(source, "AI_BASE_URL", "AI_API_KEY", "ai API key")
	if err != nil {
		return err
	}
	cfg.AIBaseURL = aiBase
	cfg.AIAPIKey = aiKey
	return nil
}

func upstream(source Source, urlKey, credentialKey, purpose string) (string, string, error) {
	rawBase, _ := source.Get(urlKey)
	parsed, err := url.Parse(strings.TrimSpace(rawBase))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", "", fmt.Errorf("config: %s must be an http(s) URL; got %q", urlKey, rawBase)
	}
	base := strings.TrimSuffix(parsed.String(), "/")
	rawKey, _ := source.Get(credentialKey)
	key := strings.TrimSpace(rawKey)
	if key == "" {
		return "", "", fmt.Errorf("config: %s is mandatory in every plane; export the %s before the boot", credentialKey, purpose)
	}
	if len(key) < minCredentialChars {
		return "", "", fmt.Errorf("config: %s must be at least %d characters", credentialKey, minCredentialChars)
	}
	return base, key, nil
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

func resolveKafka(source Source, cfg *Config) error {
	rawBrokers, _ := source.Get("KAFKA_BROKERS")
	brokers := make([]string, 0)
	for _, broker := range strings.Split(rawBrokers, ",") {
		if broker = strings.TrimSpace(broker); broker != "" {
			brokers = append(brokers, broker)
		}
	}
	if len(brokers) == 0 {
		return fmt.Errorf("config: KAFKA_BROKERS is required; set it in infra/environments/.env (dev) or the SSM plane (prod)")
	}
	cfg.KafkaBrokers = brokers
	if raw, ok := source.Get("KAFKA_AUTH"); ok {
		auth := strings.ToLower(strings.TrimSpace(raw))
		if auth != "" {
			if auth != kafkaAuthPlain && auth != kafkaAuthIAM {
				return fmt.Errorf("config: KAFKA_AUTH must be %q or %q; got %q", kafkaAuthPlain, kafkaAuthIAM, raw)
			}
			cfg.KafkaAuth = auth
		}
	}
	if raw, ok := source.Get("KAFKA_DLQ_TOPIC"); ok {
		if topic := strings.TrimSpace(raw); topic != "" {
			cfg.KafkaDLQTopic = topic
		}
	}
	if raw, ok := source.Get("KAFKA_GROUP_ID"); ok {
		if group := strings.TrimSpace(raw); group != "" {
			cfg.KafkaGroupID = group
		}
	}
	if err := resolveDuration(source, "KAFKA_PROCESS_TIMEOUT", &cfg.KafkaProcessTimeout); err != nil {
		return err
	}
	if err := resolveDuration(source, "KAFKA_RETRY_BACKOFF", &cfg.KafkaRetryBackoff); err != nil {
		return err
	}
	attempts, err := resolvePositiveInt(source, "KAFKA_MAX_ATTEMPTS", cfg.KafkaMaxAttempts)
	if err != nil {
		return err
	}
	cfg.KafkaMaxAttempts = attempts
	return nil
}

func resolvePositiveInt(source Source, key string, fallback int) (int, error) {
	raw, ok := source.Get(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 32)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("config: %s must be a positive integer; got %q", key, raw)
	}
	return int(value), nil
}
