# Document Parser

Stateless FastAPI service: PDF, DOCX, or TXT upload in, extracted text (JSON) out. No database, queue, or cache.

- `POST /api/v1/extract` — requires `x-api-key` header.
- `GET /api/v1/health`, `GET /api/v1/ready` — open probes.

## Run locally

```sh
make install
make env   # creates infra/environments/.env from .env.example if missing
```

Edit `API_KEY` in `infra/environments/.env` (minimum 16 characters), then:

```sh
make run   # uvicorn --reload on :8000
```

The dev plane reads `infra/environments/.env` by default (`DOTENV_PATH` overrides it). Docker passes the same file as container env. See [Configuration](docs/getting-started/configuration.md).

```sh
curl http://localhost:8000/api/v1/health   # {"status":"ok"}
curl http://localhost:8000/api/v1/ready    # {"status":"ready"}
curl -X POST http://localhost:8000/api/v1/extract \
  -H "x-api-key: <API_KEY>" \
  -F "file=@./a-document.pdf"
# {"filename":"a-document.pdf","content_type":"application/pdf",
#  "text_length":15234,"text":"…","truncated":false}
```

## Docker

```sh
make build
PORT=8000 make up   # shell PORT wins over the env file
make down
```

## Test and load

```sh
make test        # unit + integration, 95% coverage gate
make typecheck   # basedpyright over app/ and tests/
make load-env    # creates infra/environments/.env.load if missing
make load-fixtures && make load-test   # container rig: parser + k6, isolated network
make load-e2e    # k6 only, against API_URL in .env.load
make load-down
```

`make help` prints the full command index. Load scenarios, corpus, and thresholds: [tests/load/README.md](tests/load/README.md) and [Testing](docs/guides/testing.md).

## Request path

```mermaid
graph LR
    START(["start"]) --> REQ["multipart upload<br/>+ x-api-key"]

    subgraph PIPE["one request through the pipeline"]
        API["routes + middlewares + handlers<br/>guard · bracket · bounded read · multipart part"] --> PROC["processing<br/>DocumentProcessingService"]
        PROC --> VAL["validation<br/>magic sniff · bounds"]
        VAL --> EXT["extraction<br/>deadline · strategy · cleaning · cap"]
    end

    REQ --> API
    EXT --> RES["200: text + metadata"] --> END(["end"])
    PIPE -.->|"typed error verdicts<br/>401 · 413 · 415 · 422 · 504"| END
    CFG["config<br/>boot only"] -.->|resolves settings| PIPE
    OBS["observability<br/>signals out"] -.->|instruments| PIPE
```

Config resolves once at boot. Observability only emits signals. The key guard runs before the telemetry bracket, so 401s are not recorded.

## Docs

| Doc | Read it for |
|-----|-------------|
| [Quick Start](docs/getting-started/quickstart.md) | install → run → first request |
| [Configuration](docs/getting-started/configuration.md) | config planes, every env key, defaults, fail-fast rules |
| [Architecture](docs/concepts/architecture.md) | module map, request lifecycle, boot model |
| [Validation](docs/concepts/validation.md) | admission gate: sniffing, container checks, bounds |
| [Extraction](docs/concepts/extraction.md) | strategies, deadline, cleaning, output cap |
| [Observability](docs/concepts/observability.md) | OTel gate, signals, metric inventory |
| [HTTP API](docs/reference/http-api.md) | endpoints, payloads, status codes |
| [Make Commands](docs/reference/make.md) | every make target |
| [Testing](docs/guides/testing.md) | unit, integration, and k6 load suites |
| [Secrets](docs/guides/secrets.md) | where `API_KEY` lives, resolves, and is checked |
| [Infrastructure](docs/guides/infrastructure.md) | provisioning the AWS secrets/SSM planes via Orbit |

Design history: [specification/](specification/).

## Project structure

```text
services/document-parser/
├── app/                    the service
│   ├── main.py             FastAPI app: mounts the versioned router
│   ├── boot/               lifespan + wiring: config, pipeline, shutdown flush
│   ├── api/                pure versioned routes (v1/routes)
│   ├── middlewares/        key guard and request telemetry
│   ├── handlers/           controllers and their helpers
│   ├── processing/         DocumentProcessingService: validation + extraction
│   ├── config/             config planes, typed settings, factories
│   └── observability/      OTel facade: traces, metrics, logs
├── infra/                  env files (environments/) and compose files
├── tests/                  unit + integration + load (k6)
├── specification/          design history
└── docs/                   this documentation
```
