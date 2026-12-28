package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/config"
)

type source map[string]string

func (s source) Get(key string) (string, bool) {
	value, ok := s[key]
	return value, ok
}

func valid() source {
	return source{
		"USERS_BASE_URL":   "http://localhost:8090/",
		"USERS_API_KEY":    "local-dev-api-key-16-chars",
		"CONTENT_BASE_URL": "http://localhost:8091/",
		"CONTENT_API_KEY":  "local-dev-api-key-16-chars",
		"AI_BASE_URL":      "http://localhost:8000/",
		"AI_API_KEY":       "local-dev-api-key-16-chars",
		"KAFKA_BROKERS":    "localhost:9092",
	}
}

func TestResolveDefaults(t *testing.T) {
	cfg, err := config.Resolve(valid())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 8095 || cfg.DrainTimeout != 5*time.Second {
		t.Fatalf("unexpected server defaults: %+v", cfg)
	}
	if cfg.JobTimeout != 30*time.Second {
		t.Fatalf("unexpected timeout defaults: %+v", cfg)
	}
	if cfg.UsersBaseURL != "http://localhost:8090" {
		t.Fatalf("trailing slash not trimmed: %q", cfg.UsersBaseURL)
	}
	if cfg.ContentBaseURL != "http://localhost:8091" {
		t.Fatalf("content trailing slash not trimmed: %q", cfg.ContentBaseURL)
	}
	if cfg.AIBaseURL != "http://localhost:8000" {
		t.Fatalf("ai trailing slash not trimmed: %q", cfg.AIBaseURL)
	}
	if cfg.SessionCleanupBatchLimit != 1000 || cfg.OutboxBatchLimit != 100 || cfg.OutboxClaimLease != 2*time.Minute {
		t.Fatalf("unexpected job defaults: %+v", cfg)
	}
	if cfg.PostIndexCleanupBatchLimit != 1000 || cfg.PostIndexCleanupRetentionDays != 30 {
		t.Fatalf("unexpected post index cleanup defaults: %+v", cfg)
	}
	if cfg.InteractionCleanupBatchLimit != 1000 || cfg.InteractionCleanupRetentionDays != 30 {
		t.Fatalf("unexpected interaction cleanup defaults: %+v", cfg)
	}
	if len(cfg.KafkaBrokers) != 1 || cfg.KafkaBrokers[0] != "localhost:9092" {
		t.Fatalf("unexpected kafka brokers: %v", cfg.KafkaBrokers)
	}
	if cfg.KafkaPostsPartitions != 2 || cfg.KafkaUserInteractedPartitions != 4 {
		t.Fatalf("unexpected kafka partitions: %d/%d", cfg.KafkaPostsPartitions, cfg.KafkaUserInteractedPartitions)
	}
	if cfg.KafkaAuth != "plain" {
		t.Fatalf("unexpected kafka auth default: %q", cfg.KafkaAuth)
	}
	if cfg.OTelName != "" || cfg.OTelVersion != "" || cfg.OTelSampleRatio != 0 {
		t.Fatalf("unexpected telemetry defaults: %+v", cfg)
	}
	if cfg.DeploymentEnvironment != "" {
		t.Fatalf("Resolve must not stamp the deployment environment: %q", cfg.DeploymentEnvironment)
	}
	if cfg.SessionCleanupSpec != "" || cfg.OutboxRelaySpec != "" || cfg.PostIndexCleanupSpec != "" || cfg.InteractionCleanupSpec != "" {
		t.Fatal("unset specs must not be scheduled")
	}
	if cfg.LogLevel != "info" {
		t.Fatalf("unset LOG_LEVEL = %q, want info default", cfg.LogLevel)
	}
}

func TestResolveLogLevel(t *testing.T) {
	for raw, want := range map[string]string{
		"debug": "debug", "DEBUG": "debug", " warn ": "warn", "error": "error", "": "info", "  ": "info",
	} {
		input := valid()
		input["LOG_LEVEL"] = raw
		cfg, err := config.Resolve(input)
		if err != nil {
			t.Fatalf("LOG_LEVEL=%q: %v", raw, err)
		}
		if cfg.LogLevel != want {
			t.Fatalf("LOG_LEVEL=%q resolved %q, want %q", raw, cfg.LogLevel, want)
		}
	}
}

func TestResolveRejectsBadMandatoryValues(t *testing.T) {
	cases := map[string]source{
		"missing url":     {"USERS_API_KEY": "local-dev-api-key-16-chars"},
		"bad scheme":      {"USERS_BASE_URL": "ftp://localhost", "USERS_API_KEY": "local-dev-api-key-16-chars"},
		"missing host":    {"USERS_BASE_URL": "http://", "USERS_API_KEY": "local-dev-api-key-16-chars"},
		"missing api key": {"USERS_BASE_URL": "http://localhost:8090"},
		"missing content api key": {
			"USERS_BASE_URL": "http://localhost:8090", "USERS_API_KEY": "local-dev-api-key-16-chars",
			"CONTENT_BASE_URL": "http://localhost:8091",
		},
		"bad content scheme":    validWith("CONTENT_BASE_URL", "ftp://localhost:8091"),
		"bad ai scheme":         validWith("AI_BASE_URL", "ftp://localhost:8000"),
		"short ai api key":      validWith("AI_API_KEY", "short"),
		"short api key":         {"USERS_BASE_URL": "http://localhost:8090", "USERS_API_KEY": "short"},
		"bad port":              validWith("PORT", "not-a-port"),
		"port out of range":     validWith("PORT", "70000"),
		"bad duration":          validWith("JOB_TIMEOUT", "later"),
		"negative duration":     validWith("JOB_TIMEOUT", "-1s"),
		"otlp without license":  validWith("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4318"),
		"bad sample ratio":      validWith("OTEL_TRACE_SAMPLE_RATIO", "NaN"),
		"bad log level":         validWith("LOG_LEVEL", "verbose"),
		"missing kafka brokers": {"USERS_BASE_URL": "http://localhost:8090", "USERS_API_KEY": "local-dev-api-key-16-chars", "CONTENT_BASE_URL": "http://localhost:8091", "CONTENT_API_KEY": "local-dev-api-key-16-chars"},
		"blank kafka brokers":   validWith("KAFKA_BROKERS", " , ,"),
		"bad kafka auth":        validWith("KAFKA_AUTH", "oauth"),
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := config.Resolve(input); err == nil {
				t.Fatal("expected a config error")
			}
		})
	}
}

func TestResolveDoesNotEchoSecrets(t *testing.T) {
	input := valid()
	input["USERS_API_KEY"] = "super-secret-value"
	input["PORT"] = "bad"
	_, err := config.Resolve(input)
	if err == nil || strings.Contains(err.Error(), "super-secret-value") {
		t.Fatalf("error must not echo the credential: %v", err)
	}
}

func TestResolveCustomValues(t *testing.T) {
	input := valid()
	input["PORT"] = "9095"
	input["DRAIN_TIMEOUT"] = "7s"
	input["JOB_TIMEOUT"] = "12s"
	input["SESSION_CLEANUP_BATCH_LIMIT"] = "2500"
	input["OUTBOX_BATCH_LIMIT"] = "250"
	input["OUTBOX_CLAIM_LEASE"] = "45s"
	input["KAFKA_BROKERS"] = " kafka-1:9092, kafka-2:9092 ,"
	input["KAFKA_POSTS_TOPIC_PARTITIONS"] = "6"
	input["KAFKA_USER_INTERACTED_TOPIC_PARTITIONS"] = "12"
	input["KAFKA_AUTH"] = " IAM "
	input["SESSION_CLEANUP_SPEC"] = " 0 * * * * "
	input["OUTBOX_RELAY_SPEC"] = " @every 10s "
	input["POST_INDEX_CLEANUP_BATCH_LIMIT"] = "2500"
	input["POST_INDEX_CLEANUP_RETENTION_DAYS"] = "7"
	input["POST_INDEX_CLEANUP_SPEC"] = " 0 3 * * * "
	input["INTERACTION_CLEANUP_BATCH_LIMIT"] = "750"
	input["INTERACTION_CLEANUP_RETENTION_DAYS"] = "21"
	input["INTERACTION_CLEANUP_SPEC"] = " 30 3 * * * "
	input["OTEL_EXPORTER_OTLP_ENDPOINT"] = "http://localhost:4318"
	input["NEW_RELIC_LICENSE_KEY"] = "license-key-16-chars"
	input["OTEL_SERVICE_NAME"] = "custom"
	input["OTEL_SERVICE_VERSION"] = "v2"
	input["OTEL_TRACE_SAMPLE_RATIO"] = "0.25"

	cfg, err := config.Resolve(input)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 9095 || cfg.DrainTimeout != 7*time.Second || cfg.JobTimeout != 12*time.Second {
		t.Fatalf("unexpected server values: %+v", cfg)
	}
	if cfg.SessionCleanupBatchLimit != 2500 || cfg.OutboxBatchLimit != 250 || cfg.OutboxClaimLease != 45*time.Second {
		t.Fatalf("unexpected batch limits: %+v", cfg)
	}
	if cfg.ContentBaseURL != "http://localhost:8091" {
		t.Fatalf("unexpected content url: %q", cfg.ContentBaseURL)
	}
	if len(cfg.KafkaBrokers) != 2 || cfg.KafkaBrokers[0] != "kafka-1:9092" || cfg.KafkaBrokers[1] != "kafka-2:9092" {
		t.Fatalf("unexpected kafka brokers: %v", cfg.KafkaBrokers)
	}
	if cfg.KafkaPostsPartitions != 6 || cfg.KafkaUserInteractedPartitions != 12 {
		t.Fatalf("unexpected kafka partitions: %d/%d", cfg.KafkaPostsPartitions, cfg.KafkaUserInteractedPartitions)
	}
	if cfg.KafkaAuth != "iam" {
		t.Fatalf("unexpected kafka auth: %q", cfg.KafkaAuth)
	}
	if cfg.InteractionCleanupBatchLimit != 750 || cfg.InteractionCleanupRetentionDays != 21 {
		t.Fatalf("unexpected interaction cleanup values: %+v", cfg)
	}
	if cfg.PostIndexCleanupBatchLimit != 2500 || cfg.PostIndexCleanupRetentionDays != 7 {
		t.Fatalf("unexpected post index cleanup values: %+v", cfg)
	}
	if cfg.SessionCleanupSpec != "0 * * * *" || cfg.OutboxRelaySpec != "@every 10s" || cfg.PostIndexCleanupSpec != "0 3 * * *" || cfg.InteractionCleanupSpec != "30 3 * * *" {
		t.Fatalf("unexpected specs: %+v", cfg)
	}
	if cfg.OTelEndpoint != "http://localhost:4318" || cfg.NewRelicKey != "license-key-16-chars" ||
		cfg.OTelName != "custom" || cfg.OTelVersion != "v2" || cfg.OTelSampleRatio != 0.25 {
		t.Fatalf("unexpected telemetry values: %+v", cfg)
	}
}

func TestResolveOptionalBranches(t *testing.T) {
	for _, key := range []string{"JOB_TIMEOUT", "OUTBOX_CLAIM_LEASE"} {
		input := valid()
		input[key] = "not-a-duration"
		if _, err := config.Resolve(input); err == nil {
			t.Fatalf("%s: a malformed duration must fail the resolve", key)
		}
	}

	for _, tc := range []struct {
		key   string
		value string
	}{
		{"SESSION_CLEANUP_BATCH_LIMIT", "not-a-number"},
		{"OUTBOX_BATCH_LIMIT", "not-a-number"},
		{"KAFKA_POSTS_TOPIC_PARTITIONS", "not-a-number"},
		{"KAFKA_USER_INTERACTED_TOPIC_PARTITIONS", "0"},
		{"SESSION_CLEANUP_BATCH_LIMIT", "10001"},
		{"OUTBOX_BATCH_LIMIT", "-1"},
		{"POST_INDEX_CLEANUP_BATCH_LIMIT", "10001"},
		{"POST_INDEX_CLEANUP_BATCH_LIMIT", "not-a-number"},
		{"POST_INDEX_CLEANUP_RETENTION_DAYS", "366"},
		{"POST_INDEX_CLEANUP_RETENTION_DAYS", "0"},
		{"INTERACTION_CLEANUP_BATCH_LIMIT", "10001"},
		{"INTERACTION_CLEANUP_BATCH_LIMIT", "not-a-number"},
		{"INTERACTION_CLEANUP_RETENTION_DAYS", "366"},
		{"INTERACTION_CLEANUP_RETENTION_DAYS", "0"},
		{"KAFKA_POSTS_TOPIC_PARTITIONS", "10001"},
	} {
		input := valid()
		input[tc.key] = tc.value
		if _, err := config.Resolve(input); err == nil {
			t.Fatalf("%s=%q must fail the resolve", tc.key, tc.value)
		}
	}

	input := valid()
	input["DRAIN_TIMEOUT"] = "not-a-duration"
	input["JOB_TIMEOUT"] = "  "
	input["OUTBOX_CLAIM_LEASE"] = ""
	input["SESSION_CLEANUP_BATCH_LIMIT"] = " "
	input["OUTBOX_BATCH_LIMIT"] = ""
	input["KAFKA_POSTS_TOPIC_PARTITIONS"] = "  "
	input["KAFKA_USER_INTERACTED_TOPIC_PARTITIONS"] = ""
	input["OTEL_SERVICE_NAME"] = "   "
	input["OTEL_SERVICE_VERSION"] = "   "
	input["SESSION_CLEANUP_SPEC"] = "   "
	input["POST_INDEX_CLEANUP_BATCH_LIMIT"] = " "
	input["POST_INDEX_CLEANUP_RETENTION_DAYS"] = ""
	input["POST_INDEX_CLEANUP_SPEC"] = "   "
	input["INTERACTION_CLEANUP_BATCH_LIMIT"] = " "
	input["INTERACTION_CLEANUP_RETENTION_DAYS"] = ""
	input["INTERACTION_CLEANUP_SPEC"] = "   "
	cfg, err := config.Resolve(input)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.InteractionCleanupBatchLimit != 1000 || cfg.InteractionCleanupRetentionDays != 30 || cfg.InteractionCleanupSpec != "" {
		t.Fatalf("unexpected interaction cleanup fallbacks: %+v", cfg)
	}
	if cfg.PostIndexCleanupBatchLimit != 1000 || cfg.PostIndexCleanupRetentionDays != 30 || cfg.PostIndexCleanupSpec != "" {
		t.Fatalf("unexpected post index cleanup fallbacks: %+v", cfg)
	}
	if cfg.DrainTimeout != 5*time.Second || cfg.JobTimeout != 30*time.Second ||
		cfg.SessionCleanupBatchLimit != 1000 || cfg.OutboxBatchLimit != 100 || cfg.OutboxClaimLease != 2*time.Minute ||
		cfg.KafkaPostsPartitions != 2 || cfg.KafkaUserInteractedPartitions != 4 ||
		cfg.SessionCleanupSpec != "" || cfg.OTelName != "" {
		t.Fatalf("unexpected fallbacks: %+v", cfg)
	}
}

func validWith(key, value string) source {
	s := valid()
	s[key] = value
	return s
}
