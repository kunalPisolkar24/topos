# Architecture

One Next.js app: pages render features, features call `/api/*`, `/api/*` calls downstream services with server-held credentials. Wire contract: [HTTP API](../reference/http-api.md). Run it first: [Quick Start](../getting-started/quickstart.md).

## Module map

```text
services/web/
├── app/                        routes + layouts only: (landing) (auth) (main) · api/ = BFF routes
├── features/                   auth · chat · landing · settings · upgrade
│   └── <feature>/              components/ (props-only UI) · hooks/ · services/ (IO) · utils/
│                               stores/ (chat) · schemas/ (auth, settings) · actions/ (auth)
├── components/                 ui/ shadcn primitives · common/ · layout/ shell · motion/
├── lib/
│   ├── config/                 env + publicEnv (zod), dev defaults, deployment guards
│   ├── auth/                   providers, sign-in/jwt/session callbacks, session revalidation
│   ├── connect/                Connect-JSON client transport + typed errors
│   ├── users/                  client/ (auth·user·payments·chats·inference) · session gate · mappers
│   └── observability/          Telemetry seam (null|OTel), logger, adapters/, otel/
├── providers/                  query (TanStack) · session (NextAuth) · theme · motion
├── hooks/                      app-wide hooks only
├── types/                      app-wide types only
├── auth.ts                     composition root: NextAuth({ providers, callbacks, jwt strategy })
├── proxy.ts                    route gate (Next.js middleware, matcher-scoped)
└── instrumentation.ts          register() boots observability (nodejs runtime only)
```

## Dependency direction

- `app/` composes pages/layouts and owns metadata; substantial UI/behavior lives in `features/`.
- Feature components are props-only; the parent owns the feature hook; hooks call feature `services/`.
- Browser-side services fetch `/api/*` only. Server-side routes use `lib/users/client` directly.
- `lib/` never imports from `features/` components; feature services are the one downward exception the auth callbacks use (OAuth authenticate/link).
- Downstream API keys exist only in server `env` — the browser bundle never sees them.

| Seam | Declared in | Used by |
|------|-------------|---------|
| `withAuth(request, handler)` | `lib/users/session.ts` | every BFF route except the NextAuth handler and the OAuth-link start |
| `lib/users/client/*` (`call`, typed `UsersServiceError`) | `lib/users/client/` + `lib/connect/` | BFF routes, auth services |
| `Telemetry` (null or OTel) | `lib/observability/` | Connect client, document-parser route, auth failure sites, inference client |
| `env` / `publicEnv` | `lib/config/` | everywhere; `publicEnv` is the only config client code may read |

## One signed-in page load

```mermaid
sequenceDiagram
    autonumber
    participant B as browser
    participant P as proxy.ts
    participant A as app/ page
    participant H as feature hook
    participant S as feature service
    participant R as app/api route (BFF)
    participant U as users service

    B->>P: GET /chat (or /settings)
    P->>P: JWT present? public/protected sets
    P-->>B: redirect /login?callbackUrl=… when signed out
    P->>A: pass
    A->>H: render with the feature facade hook
    H->>S: query/mutation
    S->>R: fetch /api/* (session cookie rides along)
    R->>R: withAuth — read sessionId from JWT
    R->>U: Connect call, x-api-key + X-Session-Id (server env)
    U-->>R: result or typed Connect code
    R-->>S: JSON (errors mapped once in withAuth)
    S-->>B: TanStack Query cache → rendered UI
    note over P,R: no downstream credential ever reaches the browser
```

## Runtime model

- **Server Components by default.** `"use client"` sits as low as interactivity forces; `app/` stays composition + metadata.
- **The proxy is matcher-scoped**, not global: it runs only on the paths in its `config.matcher` ([Auth and Sessions](auth-and-sessions.md)).
- **Streaming stays server-side.** The chat NDJSON stream lives in the BFF route; the browser consumes `application/x-ndjson` ([Chat and Analysis](chat-and-analysis.md)).
- **Config freezes at import** ([Configuration](../getting-started/configuration.md)); observability boots once via `instrumentation.ts` `register()` ([Observability](observability.md)).

## See also

- [Request Flow](request-flow.md) — admission, `withAuth`, error mapping
- [Auth and Sessions](auth-and-sessions.md) · [State and UI](state-and-ui.md) · [HTTP API](../reference/http-api.md)
