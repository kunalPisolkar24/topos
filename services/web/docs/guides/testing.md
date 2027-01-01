# Testing

Vitest + Testing Library, jsdom, one suite. Green = exit 0. There is no Playwright/e2e tree in this service today.

| Question | Layer | Command |
|----------|-------|---------|
| Does this function/rule/mapping do the right thing? | unit (`__tests__/**/*.test.{ts,tsx}`) | `pnpm test:run` |
| Does this component/hook behave observably right? | component/hook (RTL, colocated) | `pnpm test:run` |
| Coverage gate (95% thresholds) | v8 report | `pnpm test:coverage` |
| Types / lint / build | static checks | `pnpm exec tsc --noEmit`, `pnpm lint`, `pnpm build` |

`pnpm test` is watch mode; `pnpm test:run` is the one-shot command. Full script list: [Commands](../reference/commands.md).

```mermaid
graph TB
    START(["start: what should this verify?"]) --> CH{"choose the check"}
    CH -->|"a util, service, config,<br/>or mapping rule"| U["Vitest unit<br/>__tests__/, colocated"]
    CH -->|"rendered UI or hook behavior"| C["Vitest + RTL<br/>features/<f>/__tests__/"]
    CH -->|"coverage gate"| V["pnpm test:coverage<br/>95% thresholds"]
    CH -->|"types · lint · build"| S["tsc --noEmit · pnpm lint · pnpm build"]
    U --> G{"exit 0?"}
    C --> G
    V --> G
    S --> G
    G -->|"yes"| PASS["green: move on"] --> END(["end: check verdict"])
    G -->|"no"| FAIL["read the failing case,<br/>fix, rerun"] --> END
```

## Where tests live

Tests are colocated in `__tests__/` beside the code they cover (include pattern: `**/__tests__/**/*.test.{ts,tsx}`).

| Folder | Covers |
|--------|--------|
| `lib/__tests__/config/` | env schemas, dev defaults, deployment guards, public-env variants |
| `lib/__tests__/auth/`, `lib/__tests__/users/`, `lib/__tests__/connect/` | callbacks, users client/session/link-intent, Connect transport |
| `lib/__tests__/observability/` | boot wiring, null vs OTel realization, adapters, logger, resource |
| `features/<f>/__tests__/` (auth · chat · landing · settings · upgrade) | feature hooks, services, utils, components |
| `app/__tests__/`, `app/api/__tests__/`, `components/__tests__/`, `hooks/__tests__/`, `providers/__tests__/` | routes/layouts, BFF handlers, shared UI, app-wide hooks, providers |
| `__tests__/support/`, `__mocks__/` | shared fixtures and module mocks |

## Test environment

`vitest.config.mts` pins the env so suites need no `.env` and emit no telemetry: `NEXT_PUBLIC_ENV_TYPE=dev`, dummy Turnstile keys, empty Paddle values, `OTEL_EXPORTER_OTLP_ENDPOINT=""`, `NEW_RELIC_LICENSE_KEY=""`. `vitest.setup.ts` installs the jest-dom matchers. Downstream services are faked at the client seam (`lib/users/client`, `lib/connect`) — no live users/document-parser needed for a green run.

## Coverage

`pnpm test:coverage` writes text/html/lcov/json-summary to `coverage/`. Thresholds are **95%** (statements · branches · functions · lines) over the include list in `vitest.config.mts` (features hooks/services/utils/stores, `lib/{auth,users,connect,config,observability}`, `app/api`, `proxy.ts`, `auth.ts`, `instrumentation.ts`, selected components); `*.d.ts`, `types.ts`, `interfaces.ts`, `constants.ts`, `index.ts`, tests, and mocks are excluded. A red coverage run fails the command even when every test passes.

## Rules

- Test observable behavior and user outcomes, not implementation details.
- Behavior changes update existing tests or add focused new ones — no failing or skipped tests left behind.
- Docs-only changes skip the suite; verify links/fences instead ([Commands](../reference/commands.md)).

## See also

- [Commands](../reference/commands.md) — every script
- [Configuration](../getting-started/configuration.md) — keys the test env overrides
