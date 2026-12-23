# Users

GraphQL identity and session service (Apollo Federation subgraph; `User` is the owned entity). Postgres is the source of truth; Redis is a disposable cache/limiter/lock overlay. One HTTP/1.1 port: schema in [graph/schema.graphqls](graph/schema.graphqls), plus two plain-REST routes (`GET /api/v1/me`, `POST /api/v1/sessions/cleanup`) kept off GraphQL for the hot profile read and the cleanup sweep. No cron, queue consumer, or worker pool of its own — session cleanup arrives as an HTTP call.

Run it: [Quick Start](docs/getting-started/quickstart.md).

## Run

```sh
make env                 # create infra/environments/.env from the committed template
make db-up cache-up      # local Postgres + Redis (iac/infra/docker stacks)
make migrate-install     # once: pinned golang-migrate CLI (v4.20.1, mk/migrate.mk)
make migrate-up          # apply database/migrations against infra/environments/.env
make run                 # API on :8090 (HTTP/1.1), template values are localhost-shaped
```

Verify (no credentials needed):

```sh
curl http://localhost:8090/api/v1/health   # {"status":"ok"}
curl http://localhost:8090/api/v1/ready    # {"status":"ready"} — pings Postgres (2s budget)
```

First call — register over GraphQL, then read the profile over REST with the returned session id:

```sh
curl -s -X POST http://localhost:8090/graphql \
  -H "Content-Type: application/json" \
  -H "x-api-key: local-dev-api-key-16-chars" \
  -d '{"query":"mutation { register(input: {email: \"ada@example.com\", password: \"correct horse battery staple\", username: \"ada_lovelace\", firstName: \"Ada\", lastName: \"Lovelace\"}) { sessionId user { id email } } }"}'
# {"data":{"register":{"sessionId":"...","user":{...}}}}

curl -s http://localhost:8090/api/v1/me \
  -H "x-api-key: local-dev-api-key-16-chars" -H "X-Session-Id: <session_id>"
```

Docker: `make build && make up` (schema, Postgres, and Redis come up first), `make down` stops the service stack. Tests: `make test` (integration skips without Docker), `make vet`. Quality gates: `make lint` (golangci-lint, needs the binary on PATH), `make deadcode` (unreachable production code). Load: `make load-env && make load-test`. `make help` prints every target.

## The request path

```mermaid
graph LR
    START(["start: a request arrives"]) --> GUARD["middleware<br/>telemetry · x-api-key · client info · session · activity · rate limit"]
    GUARD --> CORE["services<br/>auth"]
    CORE --> STORE["repository → Postgres<br/>cache-aside → Redis"]
    STORE --> RESP["200: a resource, session, or outcome counts"]
    RESP --> END(["end: 200 or a typed refusal"])
    GUARD -.->|"unauthenticated · rate_limited"| END
    CFG["config<br/>boot only, frozen"] -.->|resolves settings| GUARD
    OBS["observability<br/>signals out"] -.->|instruments| GUARD
```

Identity rides headers only: `x-api-key` on every non-probe route, `X-Session-Id` on the protected GraphQL fields and `GET /api/v1/me`; identity is never in the body. Postgres writes first — Redis fills, invalidations, locks, and the limiter are best-effort, and a cache fault never fails a request. Config resolves once at boot and freezes.

## Documentation

| Document | What it covers |
|----------|----------------|
| [Quick Start](docs/getting-started/quickstart.md) | install, configure, migrate, run, first call |
| [Configuration](docs/getting-started/configuration.md) | dev/prod planes, every env key, fail-fast rules |
| [Architecture](docs/concepts/architecture.md) | module map, boot/shutdown lifecycle |
| [Request Flow](docs/concepts/request-flow.md) | middleware chain, auth, rate limiting, error mapping |
| [Auth and Sessions](docs/concepts/auth-and-sessions.md) | register/login/OAuth, session lifecycle, tokens |
| [Data Model](docs/concepts/data-model.md) | Postgres tables, SQL functions, indexes, migrations |
| [Cache](docs/concepts/cache.md) | Redis keys, TTLs, invalidation, fail-open semantics |
| [Observability](docs/concepts/observability.md) | OTel gate, fourteen instruments, recording sites |
| [GraphQL API](docs/reference/rpc-api.md) | all operations, auth per field, codes, rate scopes |
| [Make Commands](docs/reference/make.md) | every make target |
| [Secrets](docs/guides/secrets.md) | credential split, Orbit provisioning verbs |
| [Testing](docs/guides/testing.md) | unit, integration, load layers |
| [Infrastructure](docs/guides/infrastructure.md) | compose stacks, datastore twins, Orbit deployment |

## Project structure

```text
services/users/
├── cmd/api                  entry point (calls internal/app/boot.Run)
├── cmd/healthcheck          container readiness probe (/api/v1/ready)
├── internal/
│   ├── app/boot             composition root: config → telemetry → Postgres → Redis plane → clients → router
│   ├── app/server           HTTP server, SIGINT/SIGTERM drain
│   ├── router               gin engine: probes, /graphql mount, REST session routes, middleware wiring
│   ├── handlers/            REST handlers by domain (users/, sessions/), shared dto/, probes, apierrors, middlewares/
│   ├── services/            shared errors; auth/, users/, sessions/ use cases; cache/ decorators
│   ├── repository/          sqlc-backed Postgres stores (auth/, users/, sessions/), transactions, utils
│   ├── platform/            db+sqlc · cache (client/keys/store/lock/limiter/coalescer/setup/decorator/util) · client (geo/device) · auth (oauth/password) · observability
│   ├── config/              typed Config, Resolve, dev/prod planes (adapters/, planes/, factories/)
│   └── models/              sentinel errors; auth/, users/, sessions/ shapes and rules
├── database/                migrations/ (paired SQL functions) + queries/ (sqlc) + sqlc.yaml
├── graph/                   GraphQL schema (schema.graphqls) + gqlgen federation server + resolvers
├── infra/                   compose/ stacks, environments/ env templates
└── tests/                   unit/ + integration/ + load/ (k6)
```

## Quick reference

| | |
|---|---|
| Port | `8090` (`PORT`, HTTP/1.1 only; no reflection) |
| Contract | GraphQL subgraph (`POST /graphql`, `User @key`) + REST `GET /api/v1/me`, `POST /api/v1/sessions/cleanup` |
| Auth carrier | `x-api-key` always; `X-Session-Id` on protected fields and `GET /api/v1/me` |
| Stores | Postgres (truth) · Redis (cache/lock/limiter overlay) |
| Downstream | Google/GitHub OAuth, IPGeolocation (optional) |
| Probes | `GET /api/v1/health` (static), `GET /api/v1/ready` (Postgres ping, 2s) |
