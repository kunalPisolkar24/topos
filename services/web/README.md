# Web

Next.js 16 (App Router) frontend, BFF, and auth. BFF = backend-for-frontend: the browser only calls this service's own `/api/*` routes; those routes hold the server credentials and call downstream services. Auth is NextAuth v5 with a JWT session; server state is TanStack Query, shared UI state is Zustand.

## Run locally

```sh
pnpm install                  # once per clone
cp .env.example .env          # then fill in the keys — Configuration: docs/getting-started/configuration.md
pnpm dev                      # http://localhost:3000
```

Downstream services must already be running for sign-in and chat to work (defaults: users `:8090`, document-parser `:8000` — linked, not covered here): [users quickstart](../users/docs/getting-started/quickstart.md) · [document-parser quickstart](../document-parser/docs/getting-started/quickstart.md).

Verify (no code changes needed):

```sh
pnpm lint && pnpm test:run && pnpm build
```

## The request path

```mermaid
graph LR
    START(["start: browser navigates"]) --> PROXY["proxy.ts<br/>public page? signed-in?"]
    PROXY -->|no token, protected page| LOGIN["redirect /login?callbackUrl=…"] --> END(["end: login page"])
    PROXY --> PAGE["app/ page → feature<br/>component (props only) → hook"]
    PAGE --> SVC["feature service<br/>fetch /api/* (browser)"]
    SVC --> BFF["app/api route<br/>withAuth → lib/users/client"]
    BFF --> DOWN["downstream service<br/>(users · document-parser)"]
    DOWN --> RESP["JSON / NDJSON stream"]
    RESP --> END2(["end: rendered result or mapped error"])
```

Config resolves once at module import and freezes ([Configuration](docs/getting-started/configuration.md)). Observability only emits signals ([Observability](docs/concepts/observability.md)). Neither serves a request directly.

## Documentation

| Document | Covers |
|----------|--------|
| [Quick Start](docs/getting-started/quickstart.md) | install, env, run, first sign-in |
| [Configuration](docs/getting-started/configuration.md) | every env key, defaults, fail-fast rules |
| [Architecture](docs/concepts/architecture.md) | module map, dependency direction, seams |
| [Auth and Sessions](docs/concepts/auth-and-sessions.md) | providers, JWT callbacks, proxy gate, OAuth linking |
| [Request Flow](docs/concepts/request-flow.md) | one BFF call end to end, error mapping |
| [Chat and Analysis](docs/concepts/chat-and-analysis.md) | text analysis stream, document extract, cancel/failure states |
| [State and UI](docs/concepts/state-and-ui.md) | where components, hooks, stores, and queries live |
| [Observability](docs/concepts/observability.md) | OTel gate, the six instrument names, recording sites |
| [HTTP API](docs/reference/http-api.md) | every page and `/api/*` route, auth per route |
| [Commands](docs/reference/commands.md) | every pnpm script |
| [Secrets](docs/guides/secrets.md) | where credentials live, public vs server keys, rotation |
| [Testing](docs/guides/testing.md) | Vitest layers, folders, coverage gate |

## Project structure

```text
services/web/
├── app/                     routes + layouts: (landing) (auth) (main), api/ = BFF routes
├── features/                auth · chat · landing · settings · upgrade
│   └── <feature>/           components/ hooks/ services/ (+ utils/ stores/ schemas/ in some)
├── components/              ui/ (shadcn primitives) · layout/ · motion/
├── lib/                     auth/ · config/ · connect/ · users/ (client) · observability/
├── providers/               query · session · theme · motion (client context, app/layout.tsx)
├── hooks/                   app-wide hooks only
├── auth.ts                  NextAuth composition (providers + callbacks)
├── proxy.ts                 route gate (Next.js middleware)
├── instrumentation.ts       OTel boot + onRequestError hook
└── docs/                    documentation (this README is the index)
```

## Quick reference

| | |
|---|---|
| Port | `3000` (`pnpm dev` / `pnpm start`) |
| Stack | Next.js 16.4.6 · React 19 · TypeScript · shadcn/ui · TanStack Query · Zustand |
| Auth | NextAuth v5, JWT strategy — [Auth and Sessions](docs/concepts/auth-and-sessions.md) |
| Browser → backend | `/api/*` routes only; downstream API keys never reach the browser |
| Downstream | users service (`USERS_SERVICE_URL`) · document-parser (`DOCUMENT_PARSER_URL`) |
| Tests | Vitest + Testing Library — [Testing](docs/guides/testing.md) |
