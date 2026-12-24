package boot

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/config"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/client"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/cache/setup"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/db"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability"
	otelobs "github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability/otel"
	chatrepo "github.com/kunalPisolkar24/detectAI/services/chats/internal/repository/chat"
)

type Dependencies struct {
	DBClient *db.Client
	Repo     *chatrepo.Mongo
	Plane    setup.Plane
	Obs      observability.Telemetry
	Logger   *zap.Logger
}

func NewDependencies(ctx context.Context, cfg config.Config, flick string, lifecycle *Lifecycle) (*Dependencies, error) {
	obs, logger, err := BootObservability(cfg, flick, lifecycle)
	if err != nil {
		return nil, err
	}

	dbClient, err := ConnectDatabase(ctx, cfg, lifecycle)
	if err != nil {
		return nil, err
	}
	repo, err := NewRepository(ctx, dbClient, obs)
	if err != nil {
		return nil, err
	}
	plane, err := ConnectCache(cfg, lifecycle, logger)
	if err != nil {
		return nil, err
	}

	return &Dependencies{DBClient: dbClient, Repo: repo, Plane: plane, Obs: obs, Logger: logger}, nil
}

func BootObservability(cfg config.Config, flick string, lifecycle *Lifecycle) (observability.Telemetry, *zap.Logger, error) {
	obs, logger, err := otelobs.Boot(otelobs.Config{
		Endpoint:       cfg.OTelEndpoint,
		LicenseKey:     cfg.NewRelicKey,
		ServiceName:    cfg.OTelName,
		ServiceVersion: cfg.OTelVersion,
		SampleRatio:    cfg.OTelSampleRatio,
		Level:          cfg.LogLevel,
	}, flick)
	if err != nil {
		return nil, nil, fmt.Errorf("boot: observability: %w", err)
	}
	lifecycle.Add("observability drain incomplete", telemetryBudget, obs.Shutdown)
	return obs, logger, nil
}

func ConnectDatabase(ctx context.Context, cfg config.Config, lifecycle *Lifecycle) (*db.Client, error) {
	dbClient, err := db.ConnectWithRetry(ctx, cfg.MongoURI, cfg.MongoDatabase, db.PoolConfig{
		MaxPoolSize:            uint64(cfg.MongoMaxPoolSize),
		MinPoolSize:            uint64(cfg.MongoMinPoolSize),
		MaxConnIdleTime:        cfg.MongoMaxConnIdleTime,
		ConnectTimeout:         cfg.MongoConnectTimeout,
		ServerSelectionTimeout: cfg.MongoServerSelectionTimeout,
	}, connectRetryInterval)
	if err != nil {
		return nil, fmt.Errorf("boot: connect mongo: %w", err)
	}
	lifecycle.Add("mongo disconnect", disconnectBudget, dbClient.Disconnect)
	return dbClient, nil
}

// ConnectCache gives Redis its own boot budget, independent of the shared
// boot context the Mongo retry and repository setup consume. The budget
// bounds only the diagnostic ping in setup; Redis being down never fails boot.
func ConnectCache(cfg config.Config, lifecycle *Lifecycle, logger *zap.Logger) (setup.Plane, error) {
	ctx, cancel := context.WithTimeout(context.Background(), redisBootBudget)
	defer cancel()

	plane, disconnect, err := setup.New(ctx, cfg.RedisEndpoint, client.PoolConfig{
		PoolSize:        cfg.RedisPoolSize,
		MinIdleConns:    cfg.RedisMinIdleConns,
		PoolTimeout:     cfg.RedisPoolTimeout,
		DialTimeout:     cfg.RedisDialTimeout,
		ReadTimeout:     cfg.RedisReadTimeout,
		WriteTimeout:    cfg.RedisWriteTimeout,
		ConnMaxIdleTime: cfg.RedisConnMaxIdleTime,
	}, logger)
	if err != nil {
		return setup.Plane{}, fmt.Errorf("boot: connect redis: %w", err)
	}
	lifecycle.Add("redis disconnect", disconnectBudget, disconnect)
	return plane, nil
}

func NewRepository(ctx context.Context, dbClient *db.Client, obs observability.Telemetry) (*chatrepo.Mongo, error) {
	repo, err := chatrepo.New(ctx, dbClient.Database(), obs)
	if err != nil {
		return nil, fmt.Errorf("boot: repository: %w", err)
	}
	return repo, nil
}

func NewHTTPServer(cfg config.Config, handler http.Handler) *http.Server {
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)
	return &http.Server{
		Addr:      ":" + strconv.Itoa(cfg.Port),
		Handler:   handler,
		Protocols: protocols,
	}
}
