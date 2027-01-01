# Workers

Go Kafka consumer service: one event in, downstream calls out — no database, cache, or business rules of its own. Where `scheduler` is the time-triggered caller, `workers` is the event-triggered one. Brokers come from `KAFKA_BROKERS` (infra Redpanda on the dev plane, MSK on prod); this service bundles no broker of its own.

## Run

```sh
make env        # create infra/environments/.env from the committed template (if missing)
make run        # service mode on :8096 — probes + one Kafka reader per consumer
```

`make run` sources `infra/environments/.env`, repaints `host.docker.internal`→`localhost` in `KAFKA_BROKERS`, then `go run ./cmd/workers`. A direct `go run ./cmd/workers` from this directory also works (the code reads `infra/environments/.env` itself), but the template URLs are container-shaped.

Verify (probes need no credentials and check nothing):

```sh
curl http://localhost:8096/api/v1/health   # {"status":"ok"}
curl http://localhost:8096/api/v1/ready    # {"status":"ready"}
```

Docker: `make docker-build && make docker-up` (`make docker-down` to stop). End-to-end needs a running Kafka broker at `KAFKA_BROKERS` (infra Redpanda, `iac/infra/docker/redpanda`) plus running content and ai services.

## Consumers

| Topic | Consumer | Downstream calls | Purpose |
|---|---|---|---|
| `posts` | `posts` | content `GetPost`, ai summary/index/delete | generate a missing summary, index the post in ai search, or remove it from the index on deletion |
| `user-interacted` | `user-interactions` | ai `RecordInteraction` | record view/like/save interactions against the recommendation profile |

Every call carries `x-api-key` (the target service's `API_KEY`) and an idempotency key derived from the outbox id, falling back to topic-partition-offset. Structurally invalid events fail permanently: no retries, the message is dead-lettered and committed. Transient failures retry with backoff up to `KAFKA_MAX_ATTEMPTS`; a message that still fails is published to `KAFKA_DLQ_TOPIC` and committed, and if that publish fails the offset stays uncommitted for redelivery.

## Runtimes

One binary (`cmd/workers`), one amd64 image. The mode is selected by `AWS_LAMBDA_RUNTIME_API` alone:

| Mode | Selected by | Behaviour |
|---|---|---|
| Service | env var unset | Gin probes on `:8096` + one Kafka reader goroutine per registered consumer; offsets commit only after success or dead-lettering |
| Lambda | env var set (injected by the Lambda runtime) | `aws-lambda-go` Kafka handler; nothing serves; the MSK event source mapping delivers batches through the same consumers and partial batch failures are returned for unprocessed messages |

Provisioning (ECR, Lambda function, event source mappings, alarms) is IaC-owned, never this service.

## The path of one message

```mermaid
graph LR
    START(["start: Kafka delivery"]) --> RECV["receive<br/>service: reader loop · Lambda: event source mapping"]
    RECV --> PROC["consumer<br/>posts · user-interactions"]
    PROC --> MAP{"mappable here?<br/>post id · event_type · payload"}
    MAP -->|"no"| DLQ["dead-letter — publish to DLQ topic, commit"]
    MAP -->|"yes"| CALL["content/ai call<br/>x-api-key · idempotency key"]
    CALL -->|"permanent rejection"| DLQ
    CALL -->|"success"| ACK["commit offset"]
    CALL -->|"transient error"| RETRY["retry with backoff, then dead-letter"]
    DLQ --> END(["end"])
    ACK --> END
    RETRY -->|exhausted| DLQ
```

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
│   ├── consumers/           registry + contracts/; posts/ and userinteractions/ = the consumers
│   ├── platform/            kafka/ (readers, runner, DLQ, MSK IAM auth) · clients/ (content, ai) · observability/
│   └── config/              typed Config, Resolve, dev/prod planes (adapters/, factories/, planes/, utils/)
├── infra/                   compose/ stack, environments/ env templates
└── tests/unit/              the only suite (black-box, faked)
```

## Quick reference

```sh
make env && make run                       # local service mode on :8096
make docker-build && make docker-up        # containerised (needs Redpanda + content/ai up)
make test                                  # full Go suite
make coverage-check                        # fails below 95% of ./internal/...
make help                                  # every target
```
