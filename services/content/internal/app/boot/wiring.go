package boot

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/internal/config"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/client"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/setup"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	chatrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chat"
)

type dependencies struct {
	dbClient  *db.Client
	repo      *chatrepo.Mongo
	plane     setup.Plane
	telemetry observability.Telemetry
	logger    *zap.Logger
}

func newDependencies(ctx context.Context, cfg config.Config, lifecycle *lifecycle, telemetry observability.Telemetry, logger *zap.Logger) (*dependencies, error) {
	dbClient, err := connectDatabase(ctx, cfg, lifecycle)
	if err != nil {
		return nil, err
	}
	repo, err := newRepository(ctx, dbClient, telemetry)
	if err != nil {
		return nil, err
	}
	plane, err := connectCache(cfg, lifecycle, logger)
	if err != nil {
		return nil, err
	}

	return &dependencies{
		dbClient:  dbClient,
		repo:      repo,
		plane:     plane,
		telemetry: telemetry,
		logger:    logger,
	}, nil
}

func connectDatabase(ctx context.Context, cfg config.Config, lifecycle *lifecycle) (*db.Client, error) {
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
	lifecycle.add("mongo", dbClient.Disconnect)
	return dbClient, nil
}

// connectCache gives Redis its own boot budget, independent of the shared
// boot context the Mongo retry and repository setup consume. The budget
// bounds only the diagnostic ping in setup; Redis being down never fails boot.
func connectCache(cfg config.Config, lifecycle *lifecycle, logger *zap.Logger) (setup.Plane, error) {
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
	lifecycle.add("redis", disconnect)
	return plane, nil
}

func newRepository(ctx context.Context, dbClient *db.Client, obs observability.Telemetry) (*chatrepo.Mongo, error) {
	repo, err := chatrepo.New(ctx, dbClient.Database(), obs)
	if err != nil {
		return nil, fmt.Errorf("boot: repository: %w", err)
	}
	return repo, nil
}

func newHTTPServer(cfg config.Config, handler http.Handler) *http.Server {
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)
	return &http.Server{
		Addr:      ":" + strconv.Itoa(cfg.Port),
		Handler:   handler,
		Protocols: protocols,
	}
}
