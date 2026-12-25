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
	Port              int
	DrainTimeout      time.Duration
	UsersBaseURL      string
	UsersAPIKey       string
	PaddleEnvironment string
	PaymentsQueueURL  string
	PaymentsQueueARN  string
	SQSEndpoint       string
	PollWait          time.Duration
	PollBatchSize     int
	IngestTimeout     time.Duration
	OTelEndpoint      string
	NewRelicKey       string
	OTelName          string
	OTelVersion       string
	OTelSampleRatio   float64
	LogLevel          string
}

// Resolve reads one plane source: the users URL, API key and payments queue
// URL are mandatory; malformed durations fail the boot; a set OTel endpoint
// requires the ingest license key.
func Resolve(source Source) (Config, error) {
	cfg := Config{
		Port:            defaultPort,
		DrainTimeout:    defaultDrain,
		PollWait:        defaultPollWait,
		PollBatchSize:   defaultPollBatch,
		IngestTimeout:   defaultIngest,
		OTelName:        defaultOTelName,
		OTelVersion:     defaultOTelVersion,
		OTelSampleRatio: defaultSampleRatio,
		LogLevel:        defaultLogLevel,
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
	if err := resolveDuration(source, "POLL_WAIT", &cfg.PollWait); err != nil {
		return Config{}, err
	}
	if cfg.PollWait > 20*time.Second {
		return Config{}, fmt.Errorf("config: POLL_WAIT must be at most 20s (the SQS long-poll ceiling); got %s", cfg.PollWait)
	}
	if err := resolveDuration(source, "INGEST_TIMEOUT", &cfg.IngestTimeout); err != nil {
		return Config{}, err
	}
	base, err := usersURL(source)
	if err != nil {
		return Config{}, err
	}
	cfg.UsersBaseURL = base
	apiKey, err := credential(source, "USERS_API_KEY", "users API key")
	if err != nil {
		return Config{}, err
	}
	cfg.UsersAPIKey = apiKey
	cfg.PaddleEnvironment = "sandbox"
	if raw, ok := source.Get("PADDLE_ENVIRONMENT"); ok {
		environment := strings.TrimSpace(raw)
		if environment != "" {
			if environment != "sandbox" && environment != "production" {
				return Config{}, fmt.Errorf("config: PADDLE_ENVIRONMENT must be sandbox or production; got %q", raw)
			}
			cfg.PaddleEnvironment = environment
		}
	}
	queueURL, err := queueURL(source, "PAYMENTS_QUEUE_URL")
	if err != nil {
		return Config{}, err
	}
	cfg.PaymentsQueueURL = queueURL
	if raw, ok := source.Get("PAYMENTS_QUEUE_ARN"); ok {
		cfg.PaymentsQueueARN = strings.TrimSpace(raw)
	}
	if raw, ok := source.Get("AWS_ENDPOINT_URL_SQS"); ok && strings.TrimSpace(raw) != "" {
		endpoint, err := httpURL(raw)
		if err != nil {
			return Config{}, fmt.Errorf("config: AWS_ENDPOINT_URL_SQS must be an http(s) URL; got %q", raw)
		}
		cfg.SQSEndpoint = endpoint
	}
	cfg.PollBatchSize = resolvePollBatch(source)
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

func httpURL(raw string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", fmt.Errorf("malformed URL %q", raw)
	}
	return strings.TrimSuffix(parsed.String(), "/"), nil
}

// usersURL accepts local and AWS endpoints alike; a missing or malformed URL fails the boot.
func usersURL(source Source) (string, error) {
	raw, _ := source.Get("USERS_BASE_URL")
	parsed, err := httpURL(raw)
	if err != nil {
		return "", fmt.Errorf("config: USERS_BASE_URL must be an http(s) URL; got %q", raw)
	}
	return parsed, nil
}

// queueURL is mandatory in every plane: the dev poller consumes it and the
// prod plane seeds it alongside the queue ARN the Lambda routes on.
func queueURL(source Source, key string) (string, error) {
	raw, _ := source.Get(key)
	parsed, err := httpURL(raw)
	if err != nil {
		return "", fmt.Errorf("config: %s must be an http(s) queue URL like https://sqs.<region>.amazonaws.com/<account>/<queue>; got %q", key, raw)
	}
	return parsed, nil
}

// credential reads one mandatory secret; failures never echo the attempted value.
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

func resolvePollBatch(source Source) int {
	raw, ok := source.Get("POLL_BATCH_SIZE")
	if !ok || strings.TrimSpace(raw) == "" {
		return defaultPollBatch
	}
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || value < 1 || value > 10 {
		return defaultPollBatch
	}
	return value
}
