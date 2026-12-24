# Content

Go service for Topos content (posts, tags, chats, reader interactions) backed by MongoDB with a Redis cache overlay and OTel telemetry to New Relic when configured.

**Migration in progress.** This service is being rebuilt as a single binary (`cmd/api`) on the same platform conventions as `services/users` — config planes, observability seam, cache overlay. The legacy implementation (Apollo Federation subgraph plus worker, search-worker, personalizer, and DLQ-replay binaries) is preserved under [`slop/`](slop/) as the source for the domain port; it is not built or run from here. Background workers are intentionally not part of this service yet.

Today the binary still serves the placeholder ConnectRPC chat contract (`proto/chats`, `chats.v1`, eight unary RPCs) copied in as the scaffold. It will be replaced as the `slop/` domain (posts, tags, review workflow, GraphQL subgraph) is ported into the new structure.

## Run

```sh
make env                # creates infra/environments/.env from the committed template
make db-up cache-up     # local MongoDB + Redis (iac/infra/docker stacks)
make run                # API on :8091 (H2C + HTTP/1.1), env values repainted to localhost
```

First boot: set `API_KEY` in `infra/environments/.env` to ≥ 16 chars.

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

Docker: `make build && make up` (datastores via own verbs), `make down` to stop the service stack. Tests: `make test` (full Go suite; integration skips without Docker), `make vet`. Load: `make load-env && make load-test` (k6 rig). `make help` prints every target.

## The request path

Config resolves once at boot and freezes; observability emits around the request path. Identity rides headers only (`x-api-key` authenticates, `x-user-id` is the owner); a missing chat and another owner's chat both answer `not_found`. Mongo writes first, Redis invalidation follows best-effort — a cache fault never fails an RPC.

## Project structure

```text
services/content/
├── cmd/api                  entry point (calls internal/app/boot.Run)
├── cmd/healthcheck          container readiness probe (/api/v1/ready)
├── internal/
│   ├── app/boot             composition root, lifecycle, wiring
│   ├── app/server           HTTP server, SIGINT/SIGTERM drain
│   ├── router               gin engine: probes, grpchealth, reflection, Connect handler
│   ├── handlers/            chats RPCs + mapper (placeholder), probes, apierrors, middlewares/
│   ├── services/            chats/ use cases (ChatService contract), cache/ cache-aside decorator
│   ├── repository/          Mongo aggregator; chats/ MongoDB access, keyset cursor, indexes
│   ├── platform/            db · cache (client/keys/store/decorator/limiter/lock/coalescer/util/setup) · observability
│   ├── config/              typed Config, Resolve, dev/prod planes
│   └── models/              sentinel errors; chats/ shapes, enums, limits, cursor codec
├── proto/chats/             chats.v1 .proto contract + generated Go (placeholder)
├── infra/                   compose/ stacks, environments/ env templates
├── tests/                   unit + integration + load (k6)
└── slop/                    legacy content service — port source, not built
```

## Quick reference

```sh
make env && make db-up cache-up && make run   # local dev
make build && make up                         # docker
make test                                     # full go suite
make load-env && make load-test               # k6 load rig
```
