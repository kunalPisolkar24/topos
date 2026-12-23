// Package support holds the shared container fixtures for the integration
// tree: one Postgres (migrated) and one Redis per test binary, skipped
// when no Docker daemon is reachable.
package support

import (
	"context"
	"database/sql"
	"fmt"
	"go.uber.org/zap"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/kunalPisolkar24/detectAI/services/users/graph"
	activity "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/activity"
	ratelimit "github.com/kunalPisolkar24/detectAI/services/users/internal/handlers/middlewares/ratelimit"
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/oauth"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/auth/password"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/client"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/cache/setup"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/client/geo"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/db/sqlc"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/platform/observability"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/repository"
	"github.com/kunalPisolkar24/detectAI/services/users/internal/router"
	authsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/auth"
	svccache "github.com/kunalPisolkar24/detectAI/services/users/internal/services/cache"
	sessionsvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/sessions"
	usersvc "github.com/kunalPisolkar24/detectAI/services/users/internal/services/users"
)

const (
	PostgresImage = "postgres:16-alpine"
	RedisImage    = "redis:8-alpine"

	TestAPIKey = "integration-test-api-key-16"

	startBudget = 2 * time.Minute
	stopBudget  = 30 * time.Second
)

type PostgresFixture struct {
	Container *tcpostgres.PostgresContainer
	DSN       string
	Client    *db.Client
	Pool      *pgxpool.Pool
}

type RedisFixture struct {
	Container *tcredis.RedisContainer
	Endpoint  string
	Plane     setup.Plane
	Client    *redis.Client
}

var (
	dockerOnce sync.Once
	dockerUp   bool

	pgOnce   sync.Once
	pgShared *PostgresFixture
	pgErr    error

	redisOnce   sync.Once
	redisShared *RedisFixture
	redisErr    error
)

func Main(m *testing.M) {
	code := m.Run()
	shutdown()
	os.Exit(code)
}

func shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), stopBudget)
	defer cancel()
	if pgShared != nil {
		terminate(ctx, pgShared.Container)
		pgShared = nil
	}
	if redisShared != nil {
		terminate(ctx, redisShared.Container)
		redisShared = nil
	}
}

func terminate(ctx context.Context, container interface {
	Terminate(context.Context, ...testcontainers.TerminateOption) error
}) {
	_ = container.Terminate(ctx)
}

func DockerUp() bool {
	dockerOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		provider, err := testcontainers.NewDockerProvider()
		if err != nil {
			return
		}
		dockerUp = provider.Health(ctx) == nil
	})
	return dockerUp
}

func Postgres(t testing.TB) *PostgresFixture {
	t.Helper()
	if !DockerUp() {
		t.Skip("docker daemon unreachable; the container-backed layer needs it")
	}

	pgOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), startBudget)
		defer cancel()

		scripts, err := migrationFiles()
		if err != nil {
			pgErr = err
			return
		}
		container, err := tcpostgres.Run(ctx, PostgresImage,
			tcpostgres.WithDatabase("users_db"),
			tcpostgres.WithUsername("users"),
			tcpostgres.WithPassword("local-dev-password-16-chars"),
			tcpostgres.WithInitScripts(scripts...),
			testcontainers.WithWaitStrategy(
				wait.ForLog("database system is ready to accept connections").WithOccurrence(2),
			),
		)
		if err != nil {
			pgErr = err
			return
		}
		dsn, err := container.ConnectionString(ctx, "sslmode=disable")
		if err != nil {
			pgErr = err
			return
		}
		client, err := db.Connect(ctx, dsn, db.PoolConfig{}, nil)
		if err != nil {
			pgErr = err
			return
		}
		pgShared = &PostgresFixture{Container: container, DSN: dsn, Client: client, Pool: client.Pool()}
	})
	if pgErr != nil {
		t.Fatalf("start the postgres container: %v", pgErr)
	}
	return pgShared
}

func Redis(t testing.TB) *RedisFixture {
	t.Helper()
	if !DockerUp() {
		t.Skip("docker daemon unreachable; the container-backed layer needs it")
	}

	redisOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), startBudget)
		defer cancel()

		container, err := tcredis.Run(ctx, RedisImage)
		if err != nil {
			redisErr = err
			return
		}
		endpoint, err := container.ConnectionString(ctx)
		if err != nil {
			redisErr = err
			return
		}
		plane, _, err := setup.New(ctx, endpoint, client.PoolConfig{}, zap.NewNop())
		if err != nil {
			redisErr = err
			return
		}
		redisShared = &RedisFixture{
			Container: container,
			Endpoint:  endpoint,
			Plane:     plane,
			Client:    redis.NewClient(&redis.Options{Addr: strings.TrimPrefix(endpoint, "redis://")}),
		}
	})
	if redisErr != nil {
		t.Fatalf("start the redis container: %v", redisErr)
	}
	return redisShared
}

func migrationFiles() ([]string, error) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		return nil, fmt.Errorf("support: locate support.go")
	}
	dir := filepath.Join(filepath.Dir(thisFile), "..", "..", "..", "database", "migrations")
	files, err := filepath.Glob(filepath.Join(dir, "*.up.sql"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("support: no migrations found in %s", dir)
	}
	return files, nil
}

// ResetPostgres truncates every public table so each test starts clean.
func ResetPostgres(t testing.TB, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	rows, err := pool.Query(ctx, "SELECT tablename FROM pg_tables WHERE schemaname = 'public'")
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan table: %v", err)
		}
		tables = append(tables, name)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatalf("list tables: %v", err)
	}
	if len(tables) == 0 {
		return
	}
	if _, err := pool.Exec(ctx, "TRUNCATE "+strings.Join(tables, ", ")+" RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}

// NewRepo returns a repository.Postgres backed by a cleaned shared container.
func NewRepo(t testing.TB) *repository.Postgres {
	t.Helper()
	fixture := Postgres(t)
	ResetPostgres(t, fixture.Pool)
	return repository.New(sqlc.New(fixture.Pool), fixture.Pool)
}

// TestUser builds a user fixture with a derived username.
func TestUser(email string) usersmodels.User {
	username, _, _ := strings.Cut(email, "@")
	return usersmodels.User{
		ID:           uuid.New(),
		Email:        email,
		Username:     username,
		FirstName:    sql.NullString{String: "Test", Valid: true},
		PasswordHash: sql.NullString{String: "hash", Valid: true},
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

// TestSession builds a session fixture for the given user.
func TestSession(userID uuid.UUID, expiresAt time.Time) sessionsmodels.Session {
	return sessionsmodels.Session{
		ID:         uuid.New(),
		UserID:     userID,
		ExpiresAt:  expiresAt,
		CreatedAt:  time.Now(),
		DeviceType: "desktop",
	}
}

// FlushRedis empties the shared Redis so each test starts clean.
func FlushRedis(t testing.TB, client *redis.Client) {
	t.Helper()
	if err := client.FlushAll(context.Background()).Err(); err != nil {
		t.Fatalf("flush redis: %v", err)
	}
}

// Stack is a full users HTTP stack wired against the container fixtures.
type Stack struct {
	BaseURL string
	Repo    *repository.Postgres
	Pool    *pgxpool.Pool
	Plane   setup.Plane
}

func NewStack(t testing.TB) *Stack {
	t.Helper()
	pg := Postgres(t)
	rd := Redis(t)
	ResetPostgres(t, pg.Pool)
	FlushRedis(t, rd.Client)

	repo := repository.New(sqlc.New(pg.Pool), pg.Pool)
	telemetry := observability.NullTelemetry{}
	policy := lock.NewPolicy(10 * time.Second)
	flights := coalescer.NewFlightGroup()
	cachedUsers := svccache.NewCachedUsers(svccache.CachedUsersDependencies{Repo: repo, Store: rd.Plane.Store, Locker: rd.Plane.Locker, Policy: policy, QueryTimeout: 3 * time.Second, Flights: flights, Telemetry: telemetry})
	cachedSessions := svccache.NewCachedSessions(svccache.CachedSessionsDependencies{Repo: repo, Store: rd.Plane.Store, Locker: rd.Plane.Locker, Policy: policy, QueryTimeout: 3 * time.Second, Flights: flights, Telemetry: telemetry})
	cachedRegistrations := svccache.NewCachedRegistrations(svccache.CachedRegistrationsDependencies{Repo: repo, Store: rd.Plane.Store, QueryTimeout: 3 * time.Second})

	verifier, err := oauth.New("integration-google-client-id", zap.NewNop())
	if err != nil {
		t.Fatalf("oauth verifier: %v", err)
	}

	locator := geo.Null{}
	authService := authsvc.NewAuthService(authsvc.Dependencies{Users: cachedUsers, Sessions: cachedSessions, Registrations: cachedRegistrations, Hasher: password.New(), SessionTTL: 7 * 24 * time.Hour, Locator: locator})
	userService := usersvc.NewUserService(usersvc.UserDependencies{Users: cachedUsers})
	sessionService := sessionsvc.NewSessionService(sessionsvc.SessionDependencies{Sessions: cachedSessions, Cache: cachedUsers})
	oauthService := authsvc.NewOAuthService(authsvc.OAuthDependencies{Users: cachedUsers, Identities: repo, Sessions: cachedSessions, Registrations: cachedRegistrations, Verifier: verifier, SessionTTL: 7 * 24 * time.Hour, Locator: locator})
	discard := zap.NewNop()
	rateLimiter := ratelimit.NewRateLimiter(rd.Plane.Limiter, ratelimit.Limits{Read: 100000, Write: 100000}, discard, telemetry)
	toucher := activity.New(activity.Dependencies{Touch: repo, Cache: rd.Plane.Store, Logger: discard, SessionTTL: 7 * 24 * time.Hour, SessionMaxLifetime: 14 * 24 * time.Hour})
	gql := graph.NewServer(graph.NewResolver(authService, userService, sessionService, oauthService), graph.MiddlewareDeps{Sessions: cachedSessions, Activity: toucher, RateLimiter: rateLimiter, Telemetry: telemetry})
	engine := router.New(router.Dependencies{Database: pg.Client, GraphQL: gql, Users: userService, SessionService: sessionService, APIKey: TestAPIKey, Sessions: cachedSessions, RateLimiter: rateLimiter, Activity: toucher, Telemetry: telemetry, Logger: discard})

	server := httptest.NewServer(engine)
	t.Cleanup(server.Close)
	return &Stack{BaseURL: server.URL, Repo: repo, Pool: pg.Pool, Plane: rd.Plane}
}
