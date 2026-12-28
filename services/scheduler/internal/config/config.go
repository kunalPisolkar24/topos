package config

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/config/utils"
)

type Config struct {
	Port                            int
	DrainTimeout                    time.Duration
	UsersBaseURL                    string
	UsersAPIKey                     string
	ContentBaseURL                  string
	ContentAPIKey                   string
	AIBaseURL                       string
	AIAPIKey                        string
	JobTimeout                      time.Duration
	SessionCleanupBatchLimit        int
	SessionCleanupSpec              string
	OutboxBatchLimit                int
	OutboxClaimLease                time.Duration
	OutboxRelaySpec                 string
	PostIndexCleanupBatchLimit      int
	PostIndexCleanupRetentionDays   int
	PostIndexCleanupSpec            string
	InteractionCleanupBatchLimit    int
	InteractionCleanupRetentionDays int
	InteractionCleanupSpec          string
	KafkaBrokers                    []string
	KafkaPostsPartitions            int
	KafkaUserInteractedPartitions   int
	KafkaAuth                       string
	OTelEndpoint                    string
	NewRelicKey                     string
	OTelName                        string
	OTelVersion                     string
	OTelSampleRatio                 float64
	LogLevel                        string
	DeploymentEnvironment           string
}

func defaultConfig() Config {
	return Config{
		Port:                            defaultPort,
		DrainTimeout:                    defaultDrain,
		JobTimeout:                      defaultJobTimeout,
		SessionCleanupBatchLimit:        defaultSessionCleanupBatchLimit,
		OutboxBatchLimit:                defaultOutboxBatchLimit,
		OutboxClaimLease:                defaultOutboxClaimLease,
		PostIndexCleanupBatchLimit:      defaultPostIndexCleanupBatchLimit,
		PostIndexCleanupRetentionDays:   defaultPostIndexCleanupRetention,
		InteractionCleanupBatchLimit:    defaultInteractionCleanupBatchLimit,
		InteractionCleanupRetentionDays: defaultInteractionCleanupRetention,
		LogLevel:                        defaultLogLevel,

		KafkaPostsPartitions:          defaultPostsPartitions,
		KafkaUserInteractedPartitions: defaultUserInteractedPartitions,
		KafkaAuth:                     defaultKafkaAuth,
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
	if err := resolveUsers(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveContent(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveAI(source, &cfg); err != nil {
		return Config{}, err
	}
	if err := resolveJobs(source, &cfg); err != nil {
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

func resolveUsers(source Source, cfg *Config) error {
	base, apiKey, err := utils.Upstream(source, "USERS_BASE_URL", "USERS_API_KEY", "users API key")
	if err != nil {
		return err
	}
	cfg.UsersBaseURL = base
	cfg.UsersAPIKey = apiKey
	return nil
}

func resolveContent(source Source, cfg *Config) error {
	base, apiKey, err := utils.Upstream(source, "CONTENT_BASE_URL", "CONTENT_API_KEY", "content API key")
	if err != nil {
		return err
	}
	cfg.ContentBaseURL = base
	cfg.ContentAPIKey = apiKey
	return nil
}

func resolveAI(source Source, cfg *Config) error {
	base, apiKey, err := utils.Upstream(source, "AI_BASE_URL", "AI_API_KEY", "ai API key")
	if err != nil {
		return err
	}
	cfg.AIBaseURL = base
	cfg.AIAPIKey = apiKey
	return nil
}

func resolveJobs(source Source, cfg *Config) error {
	if err := utils.Duration(source, "JOB_TIMEOUT", &cfg.JobTimeout); err != nil {
		return err
	}
	sessionLimit, err := utils.CappedInt(source, "SESSION_CLEANUP_BATCH_LIMIT", cfg.SessionCleanupBatchLimit, maxBatchLimit)
	if err != nil {
		return err
	}
	cfg.SessionCleanupBatchLimit = sessionLimit
	cfg.SessionCleanupSpec = utils.Trimmed(source, "SESSION_CLEANUP_SPEC")
	outboxLimit, err := utils.CappedInt(source, "OUTBOX_BATCH_LIMIT", cfg.OutboxBatchLimit, maxBatchLimit)
	if err != nil {
		return err
	}
	cfg.OutboxBatchLimit = outboxLimit
	if err := utils.Duration(source, "OUTBOX_CLAIM_LEASE", &cfg.OutboxClaimLease); err != nil {
		return err
	}
	cfg.OutboxRelaySpec = utils.Trimmed(source, "OUTBOX_RELAY_SPEC")
	postIndexLimit, err := utils.CappedInt(source, "POST_INDEX_CLEANUP_BATCH_LIMIT", cfg.PostIndexCleanupBatchLimit, maxBatchLimit)
	if err != nil {
		return err
	}
	cfg.PostIndexCleanupBatchLimit = postIndexLimit
	retention, err := utils.CappedInt(source, "POST_INDEX_CLEANUP_RETENTION_DAYS", cfg.PostIndexCleanupRetentionDays, maxRetentionDays)
	if err != nil {
		return err
	}
	cfg.PostIndexCleanupRetentionDays = retention
	cfg.PostIndexCleanupSpec = utils.Trimmed(source, "POST_INDEX_CLEANUP_SPEC")
	interactionLimit, err := utils.CappedInt(source, "INTERACTION_CLEANUP_BATCH_LIMIT", cfg.InteractionCleanupBatchLimit, maxBatchLimit)
	if err != nil {
		return err
	}
	cfg.InteractionCleanupBatchLimit = interactionLimit
	interactionRetention, err := utils.CappedInt(source, "INTERACTION_CLEANUP_RETENTION_DAYS", cfg.InteractionCleanupRetentionDays, maxRetentionDays)
	if err != nil {
		return err
	}
	cfg.InteractionCleanupRetentionDays = interactionRetention
	cfg.InteractionCleanupSpec = utils.Trimmed(source, "INTERACTION_CLEANUP_SPEC")
	return nil
}

func resolveKafka(source Source, cfg *Config) error {
	brokers, err := utils.Brokers(source, "KAFKA_BROKERS")
	if err != nil {
		return err
	}
	cfg.KafkaBrokers = brokers
	postsPartitions, err := utils.CappedInt(source, "KAFKA_POSTS_TOPIC_PARTITIONS", cfg.KafkaPostsPartitions, maxBatchLimit)
	if err != nil {
		return err
	}
	cfg.KafkaPostsPartitions = postsPartitions
	userInteractedPartitions, err := utils.CappedInt(source, "KAFKA_USER_INTERACTED_TOPIC_PARTITIONS", cfg.KafkaUserInteractedPartitions, maxBatchLimit)
	if err != nil {
		return err
	}
	cfg.KafkaUserInteractedPartitions = userInteractedPartitions
	if raw, ok := source.Get("KAFKA_AUTH"); ok {
		auth := strings.ToLower(strings.TrimSpace(raw))
		if auth != "" {
			if auth != kafkaAuthPlain && auth != kafkaAuthIAM {
				return fmt.Errorf("config: KAFKA_AUTH must be %q or %q; got %q", kafkaAuthPlain, kafkaAuthIAM, raw)
			}
			cfg.KafkaAuth = auth
		}
	}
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
