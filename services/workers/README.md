# Workers

Go SQS consumer: one queue message in, one call on the users service out — or a deliberate drop, or a failure left queued for redelivery. No database, cache, dedup store, or business rules of its own. Where `scheduler` is the time-triggered caller, `workers` is the queue-triggered one.

## Run

```sh
make env        # create infra/environments/.env from the committed template (if missing)
make run        # service mode on :8096 — probes + long-poll goroutine per queue
```

`make run` sources `infra/environments/.env` and repaints `host.docker.internal`→`localhost` in `USERS_BASE_URL`, `PAYMENTS_QUEUE_URL`, `AWS_ENDPOINT_URL_SQS`, then `go run ./cmd/workers`. A direct `go run ./cmd/workers` from this directory also works (the code reads `infra/environments/.env` itself), but the template URLs are container-shaped. Full walkthrough: [Quick Start](docs/getting-started/quickstart.md).

Verify (probes need no credentials and check nothing):

```sh
curl http://localhost:8096/api/v1/health   # {"status":"ok"}
curl http://localhost:8096/api/v1/ready    # {"status":"ready"}
```

Docker: `make docker-build && make docker-up` (`make docker-down` to stop). End-to-end needs the ElasticMQ twin (`iac/infra/docker/elasticmq`, :9324) and a running users service — see [Infrastructure](docs/guides/infrastructure.md).

## Consumers

| Queue | Consumer | Downstream call | Purpose |
|---|---|---|---|
| `payment_events.fifo` | `payments` | `PaymentWorkerService.IngestEvent` on users | store verified Paddle webhooks for batch processing |

Every call carries `x-api-key` (= the users service `API_KEY`) and `Connect-Protocol-Version: 1`. Events are ingested with the configured `PADDLE_ENVIRONMENT` (`sandbox` default, or `production`); it must match users. Structurally invalid events — unmappable here, or rejected by users as `invalid_argument` — are dropped deliberately (acked, never redelivered); every other failure stays queued and redelivers after the visibility timeout.

## Runtimes

One binary (`cmd/workers`), one amd64 image. The mode is selected by `AWS_LAMBDA_RUNTIME_API` alone:

| Mode | Selected by | Behaviour |
|---|---|---|
| Service | env var unset | Gin probes on `:8096` + one long-poll goroutine per configured queue; poller deletes successes, failures reappear after the visibility timeout and redrive to the DLQ after the receive budget |
| Lambda | env var set (injected by the Lambda runtime) | `aws-lambda-go` handler; nothing polls, nothing serves; one SQS event source mapping per queue returns partial batch failures, so the mapping deletes successes |

Provisioning (ECR, Lambda function, event source mappings, alarms) is IaC-owned, never this service — see [Infrastructure](docs/guides/infrastructure.md).

## The path of one message

```mermaid
graph LR
    START(["start: SQS delivery"]) --> RECV["receive<br/>service: long-poll · Lambda: event source mapping"]
    RECV --> PROC["processor<br/>sequential, in delivery order<br/>one message at a time"]
    PROC --> MAP{"mappable here?<br/>event_id · event_type · occurred_at"}
    MAP -->|"no"| DROP["drop — ack, never redelivered"]
    MAP -->|"yes"| INGEST["IngestEvent<br/>x-api-key · one attempt"]
    INGEST -->|"users: invalid_argument"| DROP
    INGEST -->|"success (inserted verdict discarded)"| ACK["ack — delete / not returned as failure"]
    INGEST -->|"any other error"| RETRY["left queued — redelivery is the retry"]
    DROP --> END(["end"])
    ACK --> END
    RETRY --> END
```

## Documentation

| Document | What it covers |
|----------|----------------|
| [Quick Start](docs/getting-started/quickstart.md) | install, configure, run, verify end-to-end |
| [Configuration](docs/getting-started/configuration.md) | dev/prod planes, every env key, fail-fast rules |
| [Architecture](docs/concepts/architecture.md) | module map, boot/wiring in both modes, shutdown/drain |
| [Consumers and Mapping](docs/concepts/consumers-and-mapping.md) | registry, poller→processor flow, message→users-call mapping, drop-vs-retry |
| [Observability](docs/concepts/observability.md) | OTel gate, five instruments, spans, log rules |
| [Queue and Users Contract](docs/reference/queue-and-users-contract.md) | queues, message shapes, the one downstream RPC, error contract |
| [Make Commands](docs/reference/make.md) | every make target |
| [Secrets](docs/guides/secrets.md) | credential split, Orbit provisioning verbs |
| [Testing](docs/guides/testing.md) | the unit suite, coverage gate |
| [Infrastructure](docs/guides/infrastructure.md) | compose stack, ElasticMQ twin, queue provisioning pointers |

## Project structure

```text
services/workers/
├── cmd/workers/             entry point: AWS_LAMBDA_RUNTIME_API selects the mode
├── cmd/healthcheck/         HTTP ready-probe binary for compose
├── internal/
│   ├── app/boot/            composition root (both modes), Lambda handler, lifecycle drain
│   ├── app/server/          serve until SIGINT/SIGTERM, drain in-flight requests
│   ├── router/              gin engine, probe routes only
│   ├── handlers/probes/     static /health + /ready
│   ├── consumers/           registry + contracts/; payments/ = the one consumer
│   ├── platform/            queue/ (poller, SQS) · processor/ · usersclient/ · observability/
│   └── config/              typed Config, Resolve, dev/prod planes (adapters/, factories/, planes/, utils/)
├── infra/                   compose/ stack, environments/ env templates
├── tests/unit/              the only suite (black-box, faked)
└── docs/                    this documentation
```

## Quick reference

```sh
make env && make run                       # local service mode on :8096
make docker-build && make docker-up        # containerised (needs ElasticMQ + users up)
make test                                  # full Go suite
make coverage-check                        # fails below 95% of ./internal/...
make help                                  # every target
```
