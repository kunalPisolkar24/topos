# Chats

Go/ConnectRPC chat store: chats and messages in MongoDB (source of truth), hot reads from a Redis overlay, OTel telemetry to New Relic when configured. Eight unary RPCs in, a stored resource or a typed Connect code out. No worker pool, no queue, no streaming.

Contract: [proto/](proto/) (`chats.v1`, eight RPCs). Design history: [specification/](specification/README.md).

## Run

```sh
make env                # creates infra/environments/.env from the committed template
make db-up cache-up     # local MongoDB + Redis (iac/infra/docker stacks)
make run                # API on :8091 (H2C + HTTP/1.1), env values repainted to localhost
```

First boot: set `API_KEY` in `infra/environments/.env` to ≥ 16 chars. Full walkthrough: [Quick Start](docs/getting-started/quickstart.md).

Verify (no credentials needed):

```sh
curl http://localhost:8091/api/v1/health   # {"status":"ok"}
curl http://localhost:8091/api/v1/ready    # {"status":"ready"} — pings MongoDB (2s budget)
```

First RPC (reflection mounted, no schema file):

```sh
grpcurl -plaintext \
  -H "x-api-key: local-dev-api-key-16-chars" \
  -H "x-user-id: user-1" \
  -d '{"initial_message":"hello"}' \
  localhost:8091 chats.v1.ChatService/CreateChat
```

Docker: `make build && make up` (datastores via own verbs), `make down` to stop the service stack. Tests: `make test` (full Go suite; integration skips without Docker), `make vet`. Load: `make load-env && make load-test` (k6 rig; see [Testing](docs/guides/testing.md)). `make help` prints every target.

## The request path

```mermaid
graph LR
    START(["start"]) --> REQ["ConnectRPC<br/>+ x-api-key · x-user-id"]

    subgraph PIPE["one RPC through the service"]
        EDGE["router + interceptors<br/>telemetry · timeout · auth · rate limit"] --> CORE["services<br/>validate · cache read-through"]
        CORE --> STORE["repository → MongoDB<br/>cache → Redis"]
    end

    REQ --> EDGE
    STORE --> RES["200: a resource, or a typed code"] --> END(["end"])
    PIPE -.->|"typed codes (see RPC API)"| END
    CFG["config<br/>boot only"] -.->|resolves settings| PIPE
    OBS["observability<br/>signals out"] -.->|instruments| PIPE
```

Config resolves once at boot and freezes; observability emits around the request path. Identity rides headers only (`x-api-key` authenticates, `x-user-id` is the owner); a missing chat and another owner's chat both answer `not_found`. Mongo writes first, Redis invalidation follows best-effort — a cache fault never fails an RPC.

## Documentation

| Document | What it covers |
|----------|----------------|
| [Quick Start](docs/getting-started/quickstart.md) | install, configure, run, first RPC |
| [Configuration](docs/getting-started/configuration.md) | dev/prod planes, every env key, fail-fast rules |
| [Architecture](docs/concepts/architecture.md) | module map, boot/shutdown lifecycle |
| [Request Flow](docs/concepts/request-flow.md) | interceptors, auth, rate limiting, validation |
| [Cache](docs/concepts/cache.md) | keys, TTLs, invalidation, fail-open semantics |
| [Data Model](docs/concepts/data-model.md) | collections, indexes, keyset cursor, analysis state machine |
| [Observability](docs/concepts/observability.md) | OTel gate, nine instruments, recording sites |
| [RPC API](docs/reference/rpc-api.md) | the eight RPCs, headers, codes, pagination, rate limits |
| [Make Commands](docs/reference/make.md) | every make target |
| [Secrets](docs/guides/secrets.md) | credential split, Orbit provisioning verbs |
| [Testing](docs/guides/testing.md) | unit, integration, load layers |

## Project structure

```text
services/chats/
├── cmd/api                  entry point (calls internal/app/boot.Run)
├── cmd/healthcheck          container readiness probe (/api/v1/ready)
├── internal/
│   ├── app/boot             composition root, lifecycle, wiring
│   ├── app/server           HTTP server, SIGINT/SIGTERM drain
│   ├── router               gin engine: probes, grpchealth, reflection, Connect handler
│   ├── handlers/            chat RPCs + mapper, probes, apierrors, interceptors/
│   ├── services/            Service contract; chat/ use cases, cache-aside
│   ├── repository/chat/     MongoDB access, keyset cursor, indexes
│   ├── platform/            db · cache (client/keys/store/entries/limiter/lock/coalescer/setup) · observability
│   ├── config/              typed Config, Resolve, dev/prod planes
│   └── models/              sentinel errors; chat/ shapes, enums, limits, cursor codec
├── proto/chats/             chats.v1 .proto contract + generated Go
├── infra/                   compose/ stacks, environments/ env templates
├── tests/                   unit + integration + load (k6)
├── specification/           design history — cite, do not extend
└── docs/                    this documentation
```

## Quick reference

```sh
make env && make db-up cache-up && make run   # local dev
make build && make up                         # docker
make test                                     # full go suite
make load-env && make load-test               # k6 load rig
```
