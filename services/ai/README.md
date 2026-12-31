# AI

FastAPI service backed by Postgres (local Docker Postgres in dev, Aurora behind RDS Proxy in prod; migrations run through the direct writer endpoint). Config resolves once at boot from the dev (dotenv) or prod (AWS SSM/Secrets Manager) plane; observability emits traces, metrics, and logs. Post embeddings are indexed in Qdrant: locally via FastEmbed (model cache on a Docker volume), in prod via Qdrant Cloud inference.

- `GET /api/v1/health`, `GET /api/v1/ready` — open probes.

## Run locally

```sh
make install
make env
```

Edit `API_KEY` in `infra/environments/.env` (minimum 16 characters), then:

```sh
make dbmate-install   # once: pinned dbmate CLI into .bin/
make db-up            # shared local postgres (iac stack) + ensures the ai_db database and ai role
make migrate-up       # apply database/migrations (DATABASE_URL_MIGRATE, direct endpoint)
make run
```

The dev plane reads `infra/environments/.env` by default (`DOTENV_PATH` overrides it). Docker passes the same file as container env.

```sh
curl http://localhost:8000/api/v1/health
curl http://localhost:8000/api/v1/ready
```

## Docker

Qdrant runs independently from its iac stack (same pattern as the user/content DBs) — start it first, then the ai stack reaches it at `host.docker.internal:6333`:

```sh
docker compose -f ../../iac/infra/docker/qdrant/compose.yml up -d
make build
PORT=8000 make up
make down
```

The FastEmbed model cache is bind-mounted from `services/ai/.cache/fastembed` (shared with non-Docker runs; delete the directory to force a re-download). `make up` creates it with write access for the container user.

In prod the embedding mode is seeded as `inference` (Qdrant Cloud embeds server-side). If FastEmbed is ever seeded instead, the deployment must mount persistent storage (volume/EFS) at `EMBEDDING_CACHE_DIR` — the image pre-creates `/cache/fastembed` for that mount.

## Test

```sh
make test
make typecheck
make help
```

Load: `make load-env && make load-test` (k6 rig; see `tests/load/README.md`).

## Project structure

```text
services/ai/
├── app/                    the service
│   ├── main.py             FastAPI app: mounts the versioned router
│   ├── boot/               lifespan (lifecycle.py) + BootState (state.py): wiring.py platform builders, services.py service builders, constants.py budgets, utils/ logging, closers, db wait, settings helpers
│   ├── api/                pure versioned routes (v1/routes)
│   ├── handlers/           controllers by domain (generation/, posts/, post_index_events/, interaction_events/, chat/, users/, probes/) with dto.py wire types per domain; middlewares/ key guard and request telemetry; utils/ shared provider accessors, HTTP error factories, idempotency-key validation
│   ├── models/             domain types by domain (feed/, user_taste/, users/ enums, interaction_events/, post_index_events/); methods.py/validations.py/errors.py/constants.py split out where present, shared ValidationError in models/errors.py
│   ├── config/             config planes, typed settings, factories
│   └── platform/           llm/ Bedrock provider, prompts, output handling · embedding/ strategies+adapters · vector/ Qdrant post index · db/ psycopg pool · observability/ OTel facade: traces, metrics, logs
├── database/               dbmate migrations (SQL functions)
├── infra/                  env files (environments/) and compose files
├── mk/                     make command groups (local, docker, migrate, tests)
└── tests/                  unit + integration
```
