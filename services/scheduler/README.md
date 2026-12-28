# Scheduler

Go maintenance runner: four jobs — session cleanup via one REST call to the users service, post index cleanup and interaction cleanup via one REST call each to the ai service, and the outbox relay, which claims events from the content service, publishes each to its Kafka topic, and marks it published or failed back in content. No database or cache client. One binary, two runtimes — a persistent cron service (dev) or a Lambda handler (EventBridge).

## Run

```sh
make env        # create infra/environments/.env from the committed template
make run        # dev service on :8095 (sources .env, repaints host.docker.internal → localhost)
```

| | Service mode | Lambda mode |
|---|---|---|
| Selected by | `AWS_LAMBDA_RUNTIME_API` unset | `AWS_LAMBDA_RUNTIME_API` set (injected by the Lambda runtime) |
| Trigger | `robfig/cron` ticks for jobs with a `*_SPEC` set | EventBridge event `{"job":"<name>"}` |
| HTTP | Gin probes only: `GET /api/v1/health`, `GET /api/v1/ready` | none |
| On failure | log + record, discard; next tick is a fresh attempt | return the error to Lambda/EventBridge |
| Telemetry out | drain at shutdown (15 s budget) | flush after every invocation |

Full walkthrough: [Quick Start](docs/getting-started/quickstart.md).

Docker: `make docker-build && make docker-up` (distroless image, compose healthcheck via `/app/healthcheck`). Verify: `make vet`, `make test`, `make coverage-check` (95% gate). `make help` prints every target.

## Jobs

| Name | Users call | Purpose |
|---|---|---|
| `session-cleanup` | `POST /api/v1/sessions/cleanup` (users) | delete expired and long-revoked sessions |
| `post-index-cleanup` | `POST /api/v1/ai/post-index-events/cleanup` (ai) | delete stale post index events (completed/failed/stuck processing beyond retention) |
| `interaction-cleanup` | `POST /api/v1/ai/interaction-events/cleanup` (ai) | delete stale interaction events (completed/failed/stuck processing beyond retention) |
| `outbox-relay` | `POST /api/v1/outbox/claim`, mark-published/mark-failed (content) + Kafka publish | claim a batch of pending outbox events, publish each to its topic (`posts`, `user-interacted`; key = aggregate id), then mark it published or failed. Topics are ensured at boot (`KAFKA_POSTS_TOPIC_PARTITIONS`, `KAFKA_USER_INTERACTED_TOPIC_PARTITIONS`). Set `KAFKA_AUTH=iam` for MSK Serverless SASL-IAM brokers (the `AWS_MSK_IAM` mechanism signs with the ambient AWS credentials; `plain` is the local/Redpanda/Floci mode) |

Every call carries header `x-api-key`. `USERS_API_KEY` must equal the users service `API_KEY`; `CONTENT_API_KEY` must equal the content service `API_KEY`; `AI_API_KEY` must equal the ai service `API_KEY`. No HTTP endpoint triggers a job. Detail: [Jobs and Users Contract](docs/reference/jobs-and-users-contract.md).

## Documentation

| Document | What it covers |
|----------|----------------|
| [Quick Start](docs/getting-started/quickstart.md) | install, configure, run, fire a job, probes |
| [Configuration](docs/getting-started/configuration.md) | dev/prod planes, every env key, fail-fast rules |
| [Architecture](docs/concepts/architecture.md) | module map, dual-mode wiring, boot/shutdown lifecycle |
| [Jobs and Scheduling](docs/concepts/jobs-and-scheduling.md) | registry, runner, cron + EventBridge triggers, failure rules |
| [Observability](docs/concepts/observability.md) | OTel gate, five instruments, per-job logging |
| [Jobs and Users Contract](docs/reference/jobs-and-users-contract.md) | per-job trigger, request/response, timeout, failure semantics |
| [Make Commands](docs/reference/make.md) | every make target |
| [Secrets](docs/guides/secrets.md) | credential split, Orbit provisioning, rotation |
| [Testing](docs/guides/testing.md) | unit suites, fakes, coverage gate |

## One job run

```mermaid
graph LR
    START(["start: cron tick or Lambda event"]) --> RUN["runner: lookup job,<br/>apply its timeout, open the span"]
    RUN --> JOB["job: build one request"]
    JOB --> POST["clients/users: POST JSON<br/>+ x-api-key"]
    POST --> OUT{"users answers?"}
    OUT -->|"2xx + counters"| OK["log job completed,<br/>record success"]
    OUT -->|"error"| FAIL["log job failed,<br/>record failure"]
    OK --> END(["end: cron discards · Lambda returns nil"])
    FAIL --> END2(["end: cron discards · Lambda returns the error"])
```

Config resolves once at boot and freezes. There is no retry loop in this service.

## Project structure

```text
services/scheduler/
├── cmd/scheduler          dual-runtime entry point (service or Lambda)
├── cmd/healthcheck        HTTP ready-probe binary for compose
├── internal/
│   ├── app/boot           composition root, cron wiring, Lambda handler, lifecycle
│   ├── app/server         HTTP server, SIGINT/SIGTERM drain
│   ├── router             gin engine, probe routes only
│   ├── handlers/probes    /api/v1/health, /api/v1/ready (static 200s)
│   ├── jobs               registry, contracts; sessions/, outbox/, postindex/ and interactionevents/ job packages, utils/ helpers
│   ├── platform/runner    the one execution seam (timeout, span, logs, metrics)
│   ├── platform/clients    outbound seams to users/content/ai (plain JSON POST); content/, users/ and ai/ extend the core client, utils/ helpers
│   ├── platform/kafkaproducer  Kafka publish seam + topic ensure (posts, user-interacted); utils/ helpers
│   ├── platform/observability  Telemetry seam; otel/ wired build, adapters/ providers
│   └── config             typed Config, Resolve, dev/prod planes (adapters/, factories/, planes/)
├── infra/                 compose/compose.yml, environments/ env templates
├── tests/unit/            unit suites (fakes + httptest); integration suites (Redpanda testcontainers, Docker)
└── docs/                  this documentation
```

## Quick reference

```sh
make env && make run                 # local dev service on :8095
make docker-build && make docker-up  # container run
make vet && make test                # verify
make coverage-check                  # 95% unit-coverage gate (CI)
```
