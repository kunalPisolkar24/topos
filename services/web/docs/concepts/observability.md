# Observability

One seam, two realizations (`lib/observability/`): the OTel service (`otel/`) or `NullTelemetry` (every method a no-op). The gate is the endpoint: unset `OTEL_EXPORTER_OTLP_ENDPOINT` → null; set (with a ≥16-char `NEW_RELIC_LICENSE_KEY`, enforced at config) → traces, metrics, and logs export over OTLP/HTTP to `{endpoint}/v1/traces|metrics|logs`. Boot runs once from `instrumentation.ts` `register()` (nodejs runtime only); `onRequestError` logs unhandled server errors with route context.

## Instruments (frozen names)

Names live in `lib/observability/otel/constants.ts` — dashboards query these names; a rename is a dashboard migration.

| Instrument | Kind | Labels | Recorded at |
|------------|------|--------|-------------|
| `users_service_calls_total` | counter | `target`, `procedure`, `status` | Connect client (`lib/connect/client.ts`) |
| `users_service_call_duration_seconds` | histogram | `target`, `procedure`, `status` | same |
| `document_parser_calls_total` | counter | `target`, `procedure`, `status` | `app/api/chat/extract/route.ts` |
| `document_parser_duration_seconds` | histogram | `target`, `procedure`, `status` | same |
| `auth_failures_total` | counter | `reason` | Turnstile verdicts + auth error mapping |
| `analysis_duration_seconds` | histogram | `model`, `status` | inference client (`lib/users/client/inference.ts`) |

`status` ∈ `success` · `error`. `reason` ∈ `turnstile_rejected` · `turnstile_unavailable` · `service_unavailable` (the `AuthFailureReason` vocabulary in `lib/observability/constants.ts`).

## Seam methods

| Method | Feeds |
|--------|-------|
| `startDownstreamSpan(name, attributes)` → span handle | extract route span (child of the request span) |
| `recordDownstreamCall(target, procedure, status, durationMs)` | both `*_calls_total` + duration pairs |
| `recordAuthFailure(reason)` | `auth_failures_total` |
| `recordAnalysis(model, status, durationMs)` | `analysis_duration_seconds` |
| `shutdown()` | drains spans/metrics/logs; export leftovers never fail the process |

## Boot gate

```mermaid
graph TB
    START(["start: instrumentation register()"]) --> RUNTIME{"NEXT_RUNTIME<br/>is nodejs?"}
    RUNTIME -->|"no"| SKIP["skip boot"] --> ENDN(["end: dark"])
    RUNTIME -->|"yes"| GATE{"OTEL_EXPORTER_OTLP_ENDPOINT<br/>set? (config demanded<br/>a ≥16-char license key)"}
    GATE -->|"unset"| NULL["NullTelemetry<br/>every method a no-op"] --> ENDN
    GATE -->|"set"| WIRE["OTel service:<br/>trace + metric + log exporters,<br/>runtime instrumentation, log bridge"] --> REC{"a signal fires"}
    REC --> CALLS["downstream call counters<br/>users · document-parser"]
    REC --> AUTH["auth failure counter<br/>by reason"]
    REC --> ANALYSIS["analysis duration<br/>by model · status"]
    CALLS --> OUT["OTLP/HTTP<br/>api-key: New Relic license"]
    AUTH --> OUT
    ANALYSIS --> OUT
    OUT --> ENDW(["end: exported batch-wise; never blocks a request"])
```

## Traces, logs, resource

- **Spans**: Next.js built-in spans flow through the global OTel API once the providers register globally (`otel/boot.ts`) + `RuntimeNodeInstrumentation`. The extract route adds a named downstream span.
- **Logs**: pino via `getLogger({ module })`; when wired, a bridge also forwards to OTLP logs. Unhandled route errors log at error with `digest`, `path` (query stripped), `method`, `routePath`, `routeType`, `routerKind`.
- **Resource**: `service.name` (`OTEL_SERVICE_NAME`, default `web`), `service.version` (package.json version), `deployment.environment` = `NEXT_PUBLIC_ENV_TYPE`. Sample ratio applies to traces only.
- **Never logged**: secrets, downstream API keys, `sessionId`, passwords, or request bodies. Chat logs carry stage + code only (e.g. `stage: stream`, `code: resource_exhausted`).

Telemetry faults never fail a request: recording is fire-and-forget and the null realization is the default when the gate is off.

## See also

- [Configuration](../getting-started/configuration.md) — the gate keys
- [Architecture](architecture.md) · [Chat and Analysis](chat-and-analysis.md)
