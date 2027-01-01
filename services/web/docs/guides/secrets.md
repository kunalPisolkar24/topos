# Secrets

Two classes: **server secrets** (never leave the server) and **public values** (safe in the browser bundle by design). Real values live only in the local `.env` (dev) or the deployed environment (prod) — never in committed files; `.env.example` is the template.

## Where each value lives

| Value | Class | Dev | Prod |
|-------|-------|-----|------|
| `AUTH_SECRET` | server secret | `.env` (dev default fills locally) | deployed env; must be real, ≥ 32 chars |
| `AUTH_GITHUB_SECRET` · `AUTH_GOOGLE_SECRET` | server secret | `.env` (dev placeholders) | deployed env |
| `TURNSTILE_SECRET_KEY` | server secret | `.env` | deployed env |
| `USERS_SERVICE_API_KEY` · `DOCUMENT_PARSER_API_KEY` | server secret | `.env` (dev defaults) | deployed env |
| `NEW_RELIC_LICENSE_KEY` | server secret | `.env` / unset | deployed env, only when OTLP is on |
| `NEXT_PUBLIC_TURNSTILE_SITE_KEY` | public | `.env` | deployed env — safe to expose |
| `NEXT_PUBLIC_PADDLE_CLIENT_TOKEN` · `*_PRICE_ID` | public | `.env` / blank | deployed env — safe to expose |

`NEXT_PUBLIC_*` is a publishing decision, not a naming convenience: anything under that prefix is inlined into the client bundle. Server secrets keep their bare names and are read only via `env` (`lib/config/env.ts`); client code reads only `publicEnv`.

## Boot resolution

```mermaid
graph TB
    START(["start: module import"]) --> PARSE{"schemas + guards pass?<br/>(lengths, URL shapes,<br/>prod AUTH_SECRET real)"}
    PARSE -->|"no"| DIE["import fails:<br/>named error, value never echoed"] --> END(["end: nothing serves"])
    PARSE -->|"yes"| FREEZE["env frozen:<br/>server secrets stay server-side"] --> END
```

Full key table and fail-fast rules: [Configuration](../getting-started/configuration.md).

## Rules

| Rule | Why |
|------|-----|
| Never rename a secret `NEXT_PUBLIC_*` | it would ship to every browser |
| Never log a secret, API key, or `sessionId` | logs outlive the request |
| Downstream keys ride server-side headers only (`x-api-key`) | the browser holds only the session cookie |
| Probes/pages needing health are public; `/api/*` stays behind `withAuth` | monitoring works without handing out credentials |

## Rotation

1. Update the value: local `.env` for dev, deployed environment for prod.
2. Restart/redeploy — config is parsed once at import and frozen.
3. Downstream keys rotate with their owning service: change both sides, then restart this app.
4. `AUTH_SECRET` rotation invalidates existing JWT sessions (users sign in again) — schedule accordingly.

## Hygiene

- [ ] Real values only in gitignored `.env` / deployed env, never in templates or code
- [ ] `AUTH_SECRET` ≥ 32 chars and never the known dev secret outside local dev
- [ ] No secret under a `NEXT_PUBLIC_*` name
- [ ] No credential in logs (app never logs them; keep tooling quiet too)

## See also

- [Configuration](../getting-started/configuration.md) — validation table and guard rules
- [Quick Start](../getting-started/quickstart.md) — local secret in the first-run flow
