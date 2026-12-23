package boot

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/users/internal/config"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/oauth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/client"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/setup"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/chats"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/geo"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/inference"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/paddle"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository"
)

type dependencies struct {
	dbClient        *db.Client
	repo            *repository.Postgres
	plane           setup.Plane
	verifier        *oauth.Verifier
	locator         geo.Locator
	chatsClient     chats.Client
	inferenceClient inference.Client
	paddleClient    paddle.Client
	telemetry       observability.Telemetry
	logger          *zap.Logger
}

func newDependencies(ctx context.Context, cfg config.Config, lifecycle *lifecycle, telemetry observability.Telemetry, logger *zap.Logger) (*dependencies, error) {
	if logger == nil {
		logger = zap.NewNop()
	}
	dbClient, err := connectDatabase(ctx, cfg, lifecycle, telemetry)
	if err != nil {
		return nil, err
	}

	plane, err := connectCache(cfg, lifecycle, logger)
	if err != nil {
		return nil, err
	}

	verifier, err := newOAuthVerifier(cfg, logger)
	if err != nil {
		return nil, err
	}
	locator, err := newGeoLocator(cfg, plane, lifecycle, telemetry, logger)
	if err != nil {
		return nil, err
	}
	chatsClient, err := newChatsClient(cfg, telemetry)
	if err != nil {
		return nil, err
	}
	inferenceClient, err := newInferenceClient(cfg, telemetry)
	if err != nil {
		return nil, err
	}

	paddleClient, err := newPaddleClient(cfg, telemetry)
	if err != nil {
		return nil, err
	}

	return &dependencies{
		dbClient:        dbClient,
		repo:            newRepository(dbClient),
		plane:           plane,
		verifier:        verifier,
		locator:         locator,
		chatsClient:     chatsClient,
		inferenceClient: inferenceClient,
		paddleClient:    paddleClient,
		telemetry:       telemetry,
		logger:          logger,
	}, nil
}

func newChatsClient(cfg config.Config, telemetry observability.Telemetry) (chats.Client, error) {
	if cfg.ChatsURL == "" {
		return chats.Null{}, nil
	}
	client, err := chats.New(cfg.ChatsURL, cfg.ChatsAPIKey, cfg.ChatsTimeout, telemetry)
	if err != nil {
		return nil, fmt.Errorf("boot: chats client: %w", err)
	}
	return client, nil
}

func newInferenceClient(cfg config.Config, telemetry observability.Telemetry) (inference.Client, error) {
	if cfg.InferenceURL == "" {
		return inference.Null{}, nil
	}
	client, err := inference.New(cfg.InferenceURL, cfg.InferenceAPIKey, cfg.InferenceTimeout, telemetry)
	if err != nil {
		return nil, fmt.Errorf("boot: inference client: %w", err)
	}
	return client, nil
}

func newPaddleClient(cfg config.Config, telemetry observability.Telemetry) (paddle.Client, error) {
	if cfg.PaddleAPIKey == "" {
		return paddle.Null{}, nil
	}
	client, err := paddle.New(cfg.PaddleAPIKey, cfg.PaddleTimeout, telemetry)
	if err != nil {
		return nil, fmt.Errorf("boot: paddle client: %w", err)
	}
	return client, nil
}

func newGeoLocator(cfg config.Config, plane setup.Plane, lifecycle *lifecycle, telemetry observability.Telemetry, logger *zap.Logger) (geo.Locator, error) {
	if !cfg.GeoTrackingEnabled {
		return geo.Null{}, nil
	}
	client, err := geo.NewIPGeolocation(cfg.IPGeolocationAPIKey, telemetry)
	if err != nil {
		return nil, fmt.Errorf("boot: ipgeolocation: %w", err)
	}
	lifecycle.add("ipgeolocation", func(context.Context) error {
		client.Close()
		return nil
	})
	return geo.NewCached(client, plane.Store, keys.GeoIPTTL, telemetry, logger), nil
}

func connectDatabase(ctx context.Context, cfg config.Config, lifecycle *lifecycle, telemetry observability.Telemetry) (*db.Client, error) {
	dbClient, err := db.ConnectWithRetry(ctx, cfg.DatabaseURL, db.PoolConfig{
		MaxConns:          int32(cfg.PostgresMaxConns),
		MinIdleConns:      int32(cfg.PostgresMinIdleConns),
		MaxConnIdleTime:   cfg.PostgresMaxConnIdleTime,
		MaxConnLifetime:   cfg.PostgresMaxConnLifetime,
		HealthCheckPeriod: cfg.PostgresHealthCheckPeriod,
		ConnectTimeout:    cfg.PostgresConnectTimeout,
	}, connectRetryInterval, observability.NewPgTracer(telemetry))
	if err != nil {
		return nil, fmt.Errorf("boot: connect postgres: %w", err)
	}
	lifecycle.add("postgres", dbClient.Disconnect)
	return dbClient, nil
}

// connectCache gives Redis its own boot budget, independent of the shared
// boot context the database retry consumes. The budget bounds only the
// diagnostic ping in setup; Redis being down never fails boot.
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

func newOAuthVerifier(cfg config.Config, logger *zap.Logger) (*oauth.Verifier, error) {
	verifier, err := oauth.New(cfg.GoogleClientID, logger)
	if err != nil {
		return nil, fmt.Errorf("boot: oauth verifier: %w", err)
	}
	return verifier, nil
}

func newRepository(dbClient *db.Client) *repository.Postgres {
	return repository.New(sqlc.New(dbClient.Pool()), dbClient.Pool())
}

func newHTTPServer(cfg config.Config, handler http.Handler) *http.Server {
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	return &http.Server{
		Addr:      ":" + strconv.Itoa(cfg.Port),
		Handler:   handler,
		Protocols: protocols,
	}
}
