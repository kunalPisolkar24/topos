# Users

ConnectRPC identity, session, usage, and payment service. Postgres is the source of truth; Redis is a disposable cache/limiter/lock overlay. Thirty-five RPCs (`users.v1`, six services) on one HTTP/1.1 port: a session, a user, a payment view, a claimed-event outcome, a chats/inference pass-through, or a typed Connect code comes out. No cron, queue consumer, or worker pool of its own — payment ticks and session cleanup arrive as RPCs.

Contract: [proto/users/](proto/users/) plus vendored [proto/chats/](proto/chats/) and [proto/inference/](proto/inference/) types. Run it: [Quick Start](docs/getting-started/quickstart.md).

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

First RPC — register, then call with the returned session id:

```sh
curl -s -X POST http://localhost:8090/users.v1.AuthService/Register \
  -H "Content-Type: application/json" -H "Connect-Protocol-Version: 1" \
  -H "x-api-key: local-dev-api-key-16-chars" \
  -d '{"email":"ada@example.com","password":"correct horse battery staple","first_name":"Ada","last_name":"Lovelace"}'
# {"session_id":"...","user":{...}}

curl -s -X POST http://localhost:8090/users.v1.UserService/GetMe \
  -H "Content-Type: application/json" -H "Connect-Protocol-Version: 1" \
  -H "x-api-key: local-dev-api-key-16-chars" -H "X-Session-Id: <session_id>" -d '{}'
```

Docker: `make build && make up` (schema, Postgres, and Redis come up first), `make down` stops the service stack. Tests: `make test` (integration skips without Docker), `make vet`. Load: `make load-env && make load-test`. `make help` prints every target.

## The request path

```mermaid
graph LR
    START(["start: an RPC arrives"]) --> GUARD["interceptors<br/>telemetry · x-api-key · client info · session · activity · rate limit"]
    GUARD --> CORE["services<br/>auth · payments · usage · chats/inference facades"]
    CORE --> STORE["repository → Postgres<br/>cache-aside → Redis"]
    STORE --> RESP["200: a resource, session, or outcome counts"]
    RESP --> END(["end: 200 or a typed refusal"])
    GUARD -.->|"unauthenticated · resource_exhausted"| END
    CFG["config<br/>boot only, frozen"] -.->|resolves settings| GUARD
    OBS["observability<br/>signals out"] -.->|instruments| GUARD
```

Identity rides headers only: `x-api-key` on every RPC, `X-Session-Id` on the 27 session procedures; identity is never in the body. Postgres writes first — Redis fills, invalidations, locks, and the limiter are best-effort, and a cache fault never fails an RPC. Config resolves once at boot and freezes.

## Documentation

| Document | What it covers |
|----------|----------------|
| [Quick Start](docs/getting-started/quickstart.md) | install, configure, migrate, run, first RPC |
| [Configuration](docs/getting-started/configuration.md) | dev/prod planes, every env key, fail-fast rules |
| [Architecture](docs/concepts/architecture.md) | module map, boot/shutdown lifecycle |
| [Request Flow](docs/concepts/request-flow.md) | interceptor chain, auth, rate limiting, error mapping |
| [Auth and Sessions](docs/concepts/auth-and-sessions.md) | register/login/OAuth, session lifecycle, tokens |
| [Payments and Usage](docs/concepts/payments-and-usage.md) | ingest/process/sweep, Paddle mutations, usage gate |
| [Data Model](docs/concepts/data-model.md) | Postgres tables, SQL functions, indexes, migrations |
| [Cache](docs/concepts/cache.md) | Redis keys, TTLs, invalidation, fail-open semantics |
| [Downstream Facades](docs/concepts/downstream-facades.md) | chats + inference pass-throughs, headers, `Null` clients |
| [Observability](docs/concepts/observability.md) | OTel gate, fourteen instruments, recording sites |
| [RPC API](docs/reference/rpc-api.md) | all 35 RPCs, auth per method, codes, rate scopes |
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
│   ├── router               gin engine: probes, six Connect mounts, interceptor wiring
│   ├── handlers/            auth+user, payments+worker, chats, inference RPCs; probes, apierrors, interceptors/
│   ├── services/            shared contracts; auth/ (+cache/), payments/ (+cache/), usage/, chats/, inference/
│   ├── repository/          sqlc-backed Postgres stores (auth/, payments/, usage/), transactions, pgutil
│   ├── platform/            db+sqlc · cache (client/keys/store/lock/limiter/coalescer/setup) · client (chats/inference/paddle/geo/device/transport) · auth (oauth/password) · observability
│   ├── config/              typed Config, Resolve, dev/prod planes (adapters/, planes/, factories/)
│   └── models/              sentinel errors; auth/, payments/, usage/ shapes and rules
├── database/                migrations/ (paired SQL functions) + queries/ (sqlc) + sqlc.yaml
├── proto/                   users.v1 contract (.proto) + generated Go; vendored chats/ + inference/
├── infra/                   compose/ stacks, environments/ env templates
└── tests/                   unit/ + integration/ + load/ (k6)
```

## Quick reference

| | |
|---|---|
| Port | `8090` (`PORT`, HTTP/1.1 only; no reflection) |
| Contract | `users.v1` — AuthService (3), UserService (10), PaymentService (8), PaymentWorkerService (4), ChatService facade (8), InferenceService facade (2) |
| Auth carrier | `x-api-key` always; `X-Session-Id` on 27 procedures — [RPC API](docs/reference/rpc-api.md) |
| Stores | Postgres (truth) · Redis (cache/lock/limiter overlay) |
| Downstream | chats + inference facades, Paddle Billing API, Google/GitHub OAuth, IPGeolocation (optional) |
| Probes | `GET /api/v1/health` (static), `GET /api/v1/ready` (Postgres ping, 2s) |
