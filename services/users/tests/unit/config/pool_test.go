package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/config"
)

func TestResolvePoolDefaults(t *testing.T) {
	cfg, err := config.Resolve(baseSource())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if cfg.PostgresMaxConns != 10 || cfg.PostgresMinIdleConns != 2 ||
		cfg.PostgresMaxConnIdleTime != 30*time.Minute || cfg.PostgresMaxConnLifetime != time.Hour ||
		cfg.PostgresHealthCheckPeriod != time.Minute || cfg.PostgresConnectTimeout != 5*time.Second {
		t.Fatalf("postgres pool defaults = %+v, want 10/2/30m/1h/1m/5s",
			[]any{cfg.PostgresMaxConns, cfg.PostgresMinIdleConns, cfg.PostgresMaxConnIdleTime, cfg.PostgresMaxConnLifetime, cfg.PostgresHealthCheckPeriod, cfg.PostgresConnectTimeout})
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
	source := baseSource()
	source["POSTGRES_MAX_CONNS"] = "25"
	source["POSTGRES_MIN_IDLE_CONNS"] = "5"
	source["POSTGRES_MAX_CONN_IDLE_TIME"] = "10m"
	source["POSTGRES_MAX_CONN_LIFETIME"] = "2h"
	source["POSTGRES_HEALTH_CHECK_PERIOD"] = "30s"
	source["POSTGRES_CONNECT_TIMEOUT"] = "2s"
	source["REDIS_POOL_SIZE"] = "20"
	source["REDIS_MIN_IDLE_CONNS"] = "4"
	source["REDIS_CONN_MAX_IDLE_TIME"] = "15m"
	source["REDIS_POOL_TIMEOUT"] = "2s"
	source["REDIS_DIAL_TIMEOUT"] = "3s"
	source["REDIS_READ_TIMEOUT"] = "2s"
	source["REDIS_WRITE_TIMEOUT"] = "2s"

	cfg, err := config.Resolve(source)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if cfg.PostgresMaxConns != 25 || cfg.PostgresMinIdleConns != 5 ||
		cfg.PostgresMaxConnIdleTime != 10*time.Minute || cfg.PostgresMaxConnLifetime != 2*time.Hour ||
		cfg.PostgresHealthCheckPeriod != 30*time.Second || cfg.PostgresConnectTimeout != 2*time.Second {
		t.Fatalf("postgres pool = %+v, want overrides applied",
			[]any{cfg.PostgresMaxConns, cfg.PostgresMinIdleConns, cfg.PostgresMaxConnIdleTime, cfg.PostgresMaxConnLifetime, cfg.PostgresHealthCheckPeriod, cfg.PostgresConnectTimeout})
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
	source := baseSource()
	source["POSTGRES_MAX_CONNS"] = "   "
	source["REDIS_POOL_SIZE"] = ""

	cfg, err := config.Resolve(source)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if cfg.PostgresMaxConns != 10 || cfg.RedisPoolSize != 10 {
		t.Fatalf("blank counts = postgres %d redis %d, want defaults 10/10", cfg.PostgresMaxConns, cfg.RedisPoolSize)
	}
}

func TestResolvePoolFailures(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(mapSource)
		want   string
	}{
		{"postgres max zero", func(m mapSource) { m["POSTGRES_MAX_CONNS"] = "0" }, "POSTGRES_MAX_CONNS"},
		{"postgres max non-numeric", func(m mapSource) { m["POSTGRES_MAX_CONNS"] = "many" }, "POSTGRES_MAX_CONNS"},
		{"postgres min idle above max", func(m mapSource) {
			m["POSTGRES_MAX_CONNS"] = "4"
			m["POSTGRES_MIN_IDLE_CONNS"] = "9"
		}, "POSTGRES_MIN_IDLE_CONNS"},
		{"postgres idle time bad duration", func(m mapSource) { m["POSTGRES_MAX_CONN_IDLE_TIME"] = "soon" }, "POSTGRES_MAX_CONN_IDLE_TIME"},
		{"postgres lifetime non-positive", func(m mapSource) { m["POSTGRES_MAX_CONN_LIFETIME"] = "-1h" }, "POSTGRES_MAX_CONN_LIFETIME"},
		{"postgres health check bad duration", func(m mapSource) { m["POSTGRES_HEALTH_CHECK_PERIOD"] = "often" }, "POSTGRES_HEALTH_CHECK_PERIOD"},
		{"postgres connect timeout bad duration", func(m mapSource) { m["POSTGRES_CONNECT_TIMEOUT"] = "eventually" }, "POSTGRES_CONNECT_TIMEOUT"},
		{"redis pool size negative", func(m mapSource) { m["REDIS_POOL_SIZE"] = "-3" }, "REDIS_POOL_SIZE"},
		{"redis pool size non-numeric", func(m mapSource) { m["REDIS_POOL_SIZE"] = "lots" }, "REDIS_POOL_SIZE"},
		{"redis min idle above pool", func(m mapSource) {
			m["REDIS_POOL_SIZE"] = "4"
			m["REDIS_MIN_IDLE_CONNS"] = "9"
		}, "REDIS_MIN_IDLE_CONNS"},
		{"redis conn max idle bad duration", func(m mapSource) { m["REDIS_CONN_MAX_IDLE_TIME"] = "a while" }, "REDIS_CONN_MAX_IDLE_TIME"},
		{"redis pool timeout bad duration", func(m mapSource) { m["REDIS_POOL_TIMEOUT"] = "eventually" }, "REDIS_POOL_TIMEOUT"},
		{"redis dial timeout bad duration", func(m mapSource) { m["REDIS_DIAL_TIMEOUT"] = "eventually" }, "REDIS_DIAL_TIMEOUT"},
		{"redis read timeout bad duration", func(m mapSource) { m["REDIS_READ_TIMEOUT"] = "eventually" }, "REDIS_READ_TIMEOUT"},
		{"redis write timeout bad duration", func(m mapSource) { m["REDIS_WRITE_TIMEOUT"] = "eventually" }, "REDIS_WRITE_TIMEOUT"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := baseSource()
			tc.mutate(source)
			if _, err := config.Resolve(source); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Resolve error = %v, want substring %q", err, tc.want)
			}
		})
	}
}
