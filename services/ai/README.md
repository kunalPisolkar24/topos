# AI

Stateless FastAPI service. Config resolves once at boot from the dev (dotenv) or prod (AWS SSM/Secrets Manager) plane; observability emits traces, metrics, and logs. No database, queue, or cache.

- `GET /api/v1/health`, `GET /api/v1/ready` — open probes.

## Run locally

```sh
make install
make env
```

Edit `API_KEY` in `infra/environments/.env` (minimum 16 characters), then:

```sh
make run
```

The dev plane reads `infra/environments/.env` by default (`DOTENV_PATH` overrides it). Docker passes the same file as container env.

```sh
curl http://localhost:8000/api/v1/health
curl http://localhost:8000/api/v1/ready
```

## Docker

```sh
make build
PORT=8000 make up
make down
```

## Test

```sh
make test
make typecheck
make help
```

## Project structure

```text
services/ai/
├── app/                    the service
│   ├── main.py             FastAPI app: mounts the versioned router
│   ├── boot/               lifespan + wiring: config, observability, shutdown flush
│   ├── api/                pure versioned routes (v1/routes)
│   ├── handlers/           controllers by domain (generation/, posts/, chat/, users/, probes/); middlewares/ key guard and request telemetry; utils/ llm provider accessor
│   ├── models/             request/response DTOs by domain (generation/, posts/, chat/, users/)
│   ├── config/             config planes, typed settings, factories
│   └── platform/           llm/ Bedrock provider, prompts, output handling · observability/ OTel facade: traces, metrics, logs
├── infra/                  env files (environments/) and compose files
├── mk/                     make command groups (local, docker, tests)
└── tests/                  unit + integration
```
