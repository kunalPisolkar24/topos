package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/config"
)

func TestResolvePoolDefaults(t *testing.T) {
	cfg, err := config.Resolve(with(nil))
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if cfg.MongoMaxPoolSize != 10 || cfg.MongoMinPoolSize != 2 ||
		cfg.MongoMaxConnIdleTime != 30*time.Minute || cfg.MongoConnectTimeout != 5*time.Second ||
		cfg.MongoServerSelectionTimeout != 5*time.Second {
		t.Fatalf("mongo pool defaults = %+v, want 10/2/30m/5s/5s",
			[]any{cfg.MongoMaxPoolSize, cfg.MongoMinPoolSize, cfg.MongoMaxConnIdleTime, cfg.MongoConnectTimeout, cfg.MongoServerSelectionTimeout})
	}
	if cfg.RedisPoolSize != 10 || cfg.RedisMinIdleConns != 2 ||
		cfg.RedisConnMaxIdleTime != 30*time.Minute || cfg.RedisPoolTimeout != 4*time.Second ||
		cfg.RedisDialTimeout != 5*time.Second || cfg.RedisReadTimeout != 3*time.Second ||
		cfg.RedisWriteTimeout != 3*time.Second {
		t.Fatalf("redis pool defaults = %+v, want 10/2/30m/4s/5s/3s/3s",
			[]any{cfg.RedisPoolSize, cfg.RedisMinIdleConns, cfg.RedisConnMaxIdleTime, cfg.RedisPoolTimeout, cfg.RedisDialTimeout, cfg.RedisReadTimeout, cfg.RedisWriteTimeout})
	}
}

func TestResolvePoolOverrides(t *testing.T) {
	cfg, err := config.Resolve(with(map[string]string{
		"MONGO_MAX_POOL_SIZE":            "25",
		"MONGO_MIN_POOL_SIZE":            "5",
		"MONGO_MAX_CONN_IDLE_TIME":       "10m",
		"MONGO_CONNECT_TIMEOUT":          "2s",
		"MONGO_SERVER_SELECTION_TIMEOUT": "3s",
		"REDIS_POOL_SIZE":                "20",
		"REDIS_MIN_IDLE_CONNS":           "4",
		"REDIS_CONN_MAX_IDLE_TIME":       "15m",
		"REDIS_POOL_TIMEOUT":             "2s",
		"REDIS_DIAL_TIMEOUT":             "3s",
		"REDIS_READ_TIMEOUT":             "2s",
		"REDIS_WRITE_TIMEOUT":            "2s",
	}))
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if cfg.MongoMaxPoolSize != 25 || cfg.MongoMinPoolSize != 5 ||
		cfg.MongoMaxConnIdleTime != 10*time.Minute || cfg.MongoConnectTimeout != 2*time.Second ||
		cfg.MongoServerSelectionTimeout != 3*time.Second {
		t.Fatalf("mongo pool = %+v, want overrides applied",
			[]any{cfg.MongoMaxPoolSize, cfg.MongoMinPoolSize, cfg.MongoMaxConnIdleTime, cfg.MongoConnectTimeout, cfg.MongoServerSelectionTimeout})
	}
	if cfg.RedisPoolSize != 20 || cfg.RedisMinIdleConns != 4 ||
		cfg.RedisConnMaxIdleTime != 15*time.Minute || cfg.RedisPoolTimeout != 2*time.Second ||
		cfg.RedisDialTimeout != 3*time.Second || cfg.RedisReadTimeout != 2*time.Second ||
		cfg.RedisWriteTimeout != 2*time.Second {
		t.Fatalf("redis pool = %+v, want overrides applied",
			[]any{cfg.RedisPoolSize, cfg.RedisMinIdleConns, cfg.RedisConnMaxIdleTime, cfg.RedisPoolTimeout, cfg.RedisDialTimeout, cfg.RedisReadTimeout, cfg.RedisWriteTimeout})
	}
}

func TestResolvePoolBlankCountsFallBackToDefaults(t *testing.T) {
	cfg, err := config.Resolve(with(map[string]string{
		"MONGO_MAX_POOL_SIZE": "   ",
		"REDIS_POOL_SIZE":     "",
	}))
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if cfg.MongoMaxPoolSize != 10 || cfg.RedisPoolSize != 10 {
		t.Fatalf("blank counts = mongo %d redis %d, want defaults 10/10", cfg.MongoMaxPoolSize, cfg.RedisPoolSize)
	}
}

func TestResolvePoolFailures(t *testing.T) {
	cases := []struct {
		name   string
		mutate map[string]string
		want   string
	}{
		{"mongo max zero", map[string]string{"MONGO_MAX_POOL_SIZE": "0"}, "MONGO_MAX_POOL_SIZE"},
		{"mongo max non-numeric", map[string]string{"MONGO_MAX_POOL_SIZE": "many"}, "MONGO_MAX_POOL_SIZE"},
		{"mongo min above max", map[string]string{"MONGO_MAX_POOL_SIZE": "4", "MONGO_MIN_POOL_SIZE": "9"}, "MONGO_MIN_POOL_SIZE"},
		{"mongo idle time bad duration", map[string]string{"MONGO_MAX_CONN_IDLE_TIME": "soon"}, "MONGO_MAX_CONN_IDLE_TIME"},
		{"mongo connect timeout non-positive", map[string]string{"MONGO_CONNECT_TIMEOUT": "-1s"}, "MONGO_CONNECT_TIMEOUT"},
		{"mongo selection timeout bad duration", map[string]string{"MONGO_SERVER_SELECTION_TIMEOUT": "eventually"}, "MONGO_SERVER_SELECTION_TIMEOUT"},
		{"redis pool size negative", map[string]string{"REDIS_POOL_SIZE": "-3"}, "REDIS_POOL_SIZE"},
		{"redis pool size non-numeric", map[string]string{"REDIS_POOL_SIZE": "lots"}, "REDIS_POOL_SIZE"},
		{"redis min idle above pool", map[string]string{"REDIS_POOL_SIZE": "4", "REDIS_MIN_IDLE_CONNS": "9"}, "REDIS_MIN_IDLE_CONNS"},
		{"redis conn max idle bad duration", map[string]string{"REDIS_CONN_MAX_IDLE_TIME": "a while"}, "REDIS_CONN_MAX_IDLE_TIME"},
		{"redis pool timeout bad duration", map[string]string{"REDIS_POOL_TIMEOUT": "eventually"}, "REDIS_POOL_TIMEOUT"},
		{"redis dial timeout bad duration", map[string]string{"REDIS_DIAL_TIMEOUT": "eventually"}, "REDIS_DIAL_TIMEOUT"},
		{"redis read timeout bad duration", map[string]string{"REDIS_READ_TIMEOUT": "eventually"}, "REDIS_READ_TIMEOUT"},
		{"redis write timeout bad duration", map[string]string{"REDIS_WRITE_TIMEOUT": "eventually"}, "REDIS_WRITE_TIMEOUT"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := config.Resolve(with(tc.mutate)); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Resolve error = %v, want substring %q", err, tc.want)
			}
		})
	}
}
