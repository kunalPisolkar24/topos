package config

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/kunalPisolkar24/topos/services/workers/internal/config/utils"
)

type Config struct {
	Port                       int
	DrainTimeout               time.Duration
	ContentBaseURL             string
	ContentAPIKey              string
	AIBaseURL                  string
	AIAPIKey                   string
	KafkaBrokers               []string
	KafkaAuth                  string
	KafkaDLQTopic              string
	KafkaGroupID               string
	KafkaUserInteractedGroupID string
	KafkaProcessTimeout        time.Duration
	KafkaMaxAttempts           int
	KafkaRetryBackoff          time.Duration
	OTelEndpoint               string
	NewRelicKey                string
	OTelName                   string
	OTelVersion                string
	OTelSampleRatio            float64
	LogLevel                   string
}

func defaultConfig() Config {
	return Config{
		Port:                       defaultPort,
		DrainTimeout:               defaultDrain,
		KafkaAuth:                  defaultKafkaAuth,
		KafkaDLQTopic:              defaultKafkaDLQTopic,
		KafkaGroupID:               defaultKafkaGroupID,
		KafkaUserInteractedGroupID: defaultKafkaUserInteractedGroupID,
		KafkaProcessTimeout:        defaultKafkaProcessTimeout,
		KafkaMaxAttempts:           defaultKafkaMaxAttempts,
		KafkaRetryBackoff:          defaultKafkaRetryBackoff,
		OTelName:                   defaultOTelName,
		OTelVersion:                defaultOTelVersion,
		OTelSampleRatio:            defaultSampleRatio,
		LogLevel:                   defaultLogLevel,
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
	if err := utils.Duration(source, "DRAIN_TIMEOUT", &cfg.DrainTimeout); err != nil {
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
	contentBase, contentKey, err := utils.Upstream(source, "CONTENT_BASE_URL", "CONTENT_API_KEY", "content API key")
	if err != nil {
		return err
	}
	cfg.ContentBaseURL = contentBase
	cfg.ContentAPIKey = contentKey
	aiBase, aiKey, err := utils.Upstream(source, "AI_BASE_URL", "AI_API_KEY", "ai API key")
	if err != nil {
		return err
	}
	cfg.AIBaseURL = aiBase
	cfg.AIAPIKey = aiKey
	return nil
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
			if len(key) < utils.MinCredentialChars {
				return fmt.Errorf(
					"config: OTEL_EXPORTER_OTLP_ENDPOINT is set, so NEW_RELIC_LICENSE_KEY must be at least %d characters (the ingest license key)",
					utils.MinCredentialChars)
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

func resolveKafka(source Source, cfg *Config) error {
	brokers, err := utils.Brokers(source, "KAFKA_BROKERS")
	if err != nil {
		return err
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
	if topic := utils.Trimmed(source, "KAFKA_DLQ_TOPIC"); topic != "" {
		cfg.KafkaDLQTopic = topic
	}
	if group := utils.Trimmed(source, "KAFKA_GROUP_ID"); group != "" {
		cfg.KafkaGroupID = group
	}
	if group := utils.Trimmed(source, "KAFKA_USER_INTERACTED_GROUP_ID"); group != "" {
		cfg.KafkaUserInteractedGroupID = group
	}
	if err := utils.Duration(source, "KAFKA_PROCESS_TIMEOUT", &cfg.KafkaProcessTimeout); err != nil {
		return err
	}
	if err := utils.Duration(source, "KAFKA_RETRY_BACKOFF", &cfg.KafkaRetryBackoff); err != nil {
		return err
	}
	attempts, err := utils.PositiveInt(source, "KAFKA_MAX_ATTEMPTS", cfg.KafkaMaxAttempts)
	if err != nil {
		return err
	}
	cfg.KafkaMaxAttempts = attempts
	return nil
}
