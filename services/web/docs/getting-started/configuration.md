# Configuration

Resolved once at module import from process env (`.env` locally, deployed env vars in prod), then frozen as the `env` / `publicEnv` objects. No request re-reads config; a change needs a restart/redeploy. Unknown keys are ignored.

## The two objects

| Object | Source | Ships to browser? |
|--------|--------|-------------------|
| `env` (`lib/config/env.ts`) | `parseServerEnv` over `process.env` | no — server only |
| `publicEnv` (`lib/config/public-env.ts`) | `parsePublicEnv` over `NEXT_PUBLIC_*` | yes — client-safe values only |

`NEXT_PUBLIC_ENV_TYPE` (`dev` | `prod`, default `dev`) is read by both and selects the Paddle environment (`sandbox` in dev, `production` in prod) and whether dev defaults apply server-side.

## Server keys (`env`)

| Key | Controls | Default | Bad value behavior |
|-----|----------|---------|--------------------|
| `NEXT_PUBLIC_ENV_TYPE` | dev/prod mode | `dev` | **fails at import** unless `dev` or `prod` |
| `AUTH_SECRET` | NextAuth JWT signing | dev default (below) | **fails** unless ≥ 32 chars; in prod also fails when it equals the known dev secret |
| `AUTH_URL` | canonical app URL | `http://localhost:3000` (dev) | must be a URL when set |
| `AUTH_GITHUB_ID` / `AUTH_GITHUB_SECRET` | GitHub OAuth | dev placeholders (dev only) | **fails** when empty |
| `AUTH_GOOGLE_ID` / `AUTH_GOOGLE_SECRET` | Google OAuth | dev placeholders (dev only) | **fails** when empty |
| `TURNSTILE_SECRET_KEY` | Turnstile bot check (server verify) | — | **fails** when empty (no dev default) |
| `USERS_SERVICE_URL` | users service base URL | `http://localhost:8090` (dev) | **fails** unless a URL |
| `USERS_SERVICE_API_KEY` | `x-api-key` to users service | `local-dev-api-key-16-chars` (dev) | **fails** when empty |
| `DOCUMENT_PARSER_URL` | document-parser base URL | `http://localhost:8000` (dev) | **fails** unless a URL |
| `DOCUMENT_PARSER_API_KEY` | `x-api-key` to document-parser | `change-me-min-16-chars` (dev) | **fails** when empty |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | observability gate | unset → null telemetry | must be a URL when set; demands the license key below |
| `NEW_RELIC_LICENSE_KEY` | OTLP `api-key` header | unset | **fails** when the endpoint is set and it is < 16 chars |
| `OTEL_SERVICE_NAME` | resource `service.name` | `web` | falls back when blank |
| `OTEL_TRACE_SAMPLE_RATIO` | trace sampling | `1` | **fails** outside 0–1 |
| `LOG_LEVEL` | pino level | `info` | **fails** unless `trace\|debug\|info\|warn\|error\|fatal` |

Dev defaults (`lib/config/constants.ts`: `devDefaults`) fill the auth/downstream rows **only** when `NEXT_PUBLIC_ENV_TYPE=dev`. In `prod` every required row must come from the environment.

## Public keys (`publicEnv`, browser-safe)

| Key | Controls | Default | Bad value behavior |
|-----|----------|---------|--------------------|
| `NEXT_PUBLIC_TURNSTILE_SITE_KEY` | Turnstile widget site key | — | **fails at import** when empty; placeholder values (`mock-…`, `dummy`) parse but report `isConfigured: false` |
| `NEXT_PUBLIC_PADDLE_CLIENT_TOKEN` | Paddle.js client token | `""` (Paddle off) | blank allowed |
| `NEXT_PUBLIC_PADDLE_MONTHLY_PRICE_ID` | monthly price id | `""` | blank allowed |
| `NEXT_PUBLIC_PADDLE_YEARLY_PRICE_ID` | yearly price id | `""` | blank allowed |

Paddle reads as configured only when token **and** both price ids are set. Never put a server secret behind a `NEXT_PUBLIC_*` name ([Secrets](../guides/secrets.md)).

## Deployment guards

`assertDeploymentGuards` runs after parsing and throws before anything serves:

| Condition | Verdict |
|-----------|---------|
| `VERCEL_ENV=production` and `NEXT_PUBLIC_ENV_TYPE` is not `prod` | **fails at import** |
| `NEXT_PUBLIC_ENV_TYPE=prod` and `AUTH_SECRET` < 32 chars or equal to the known dev secret | **fails at import** |

## How a boot resolves

```mermaid
graph TB
    START(["start: module import"]) --> MODE{"NEXT_PUBLIC_ENV_TYPE?"}
    MODE -->|"dev"| DEFS["dev defaults fill gaps<br/>auth + downstream rows"]
    MODE -->|"prod"| NONE["no defaults:<br/>environment supplies every key"]
    MODE -->|"other"| FAIL1["import fails:<br/>zod enum"]
    DEFS --> PARSE{"server + public<br/>schemas pass?"}
    NONE --> PARSE
    PARSE -->|"no"| FAIL2["import fails:<br/>named field error"]
    PARSE -->|"yes"| GUARD{"deployment guards pass?<br/>(Vercel prod / real AUTH_SECRET)"}
    GUARD -->|"no"| FAIL3["import fails:<br/>Invalid web configuration"]
    GUARD -->|"yes"| FROZEN["env + publicEnv<br/>frozen for the process"]
    FROZEN --> END(["end: config frozen"])
    FAIL1 --> END
    FAIL2 --> END
    FAIL3 --> END
```

## See also

- [Secrets](../guides/secrets.md) — where values live, rotation
- [Quick Start](quickstart.md) · [Observability](../concepts/observability.md)
