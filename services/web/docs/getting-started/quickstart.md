# Quick Start

`pnpm install` → `cp .env.example .env` → `pnpm dev`, then sign in. Service root: `services/web/`. Every key: [Configuration](configuration.md).

## Steps

1. **Install** (once per clone, from `services/web/`):

   ```sh
   pnpm install
   ```

2. **Create the env file** (committed template; fill real values before any non-local use):

   ```sh
   cp .env.example .env
   ```

   Template values are localhost-shaped for local runs. Server secrets (`AUTH_SECRET`, provider secrets, `TURNSTILE_SECRET_KEY`, downstream API keys) must never be renamed `NEXT_PUBLIC_*` — that prefix ships the value to the browser ([Secrets](../guides/secrets.md)).

3. **Start the downstreams this app calls** (separate terminals; this app only consumes them):

   ```sh
   # users service on :8090 — ../users quickstart in the repo root README chain:
   # services/users: make env && make db-up cache-up && make migrate-up && make run
   # document-parser on :8000 — services/document-parser quickstart
   ```

   URLs/keys are overridden by `USERS_SERVICE_URL`, `DOCUMENT_PARSER_URL` (+ `*_API_KEY`) in `.env` ([Configuration](configuration.md)).

4. **Run** on `:3000`:

   ```sh
   pnpm dev
   ```

5. **Open** `http://localhost:3000` — redirects to the sign-in page. Sign-in page: `/login`; sign-up: `/signup`. `/chat` and `/settings` redirect to `/login?callbackUrl=…` until signed in ([Auth and Sessions](../concepts/auth-and-sessions.md)).

6. **Verify** before changing code:

   ```sh
   pnpm lint && pnpm test:run && pnpm build
   ```

   No test script in `package.json` beyond Vitest (`test` = watch mode) — `test:run` is the one-shot command ([Testing](../guides/testing.md)).

## First-run path

```mermaid
graph LR
    START(["start: fresh clone"]) --> INSTALL["pnpm install"]
    INSTALL --> ENV["cp .env.example .env<br/>fill required keys"]
    ENV --> DOWN["users + document-parser<br/>already running (their quickstarts)"]
    DOWN --> DEV["pnpm dev<br/>http://localhost:3000"]
    DEV --> OPEN["open / → sign in at /login"]
    OPEN --> CHAT["/chat for a signed-in session"]
    CHAT --> END(["end: app served, sign-in works"])
```

## Handy commands

| Command | What it does |
|---------|--------------|
| `pnpm dev` | dev server on `:3000` |
| `pnpm build && pnpm start` | production build + serve |
| `pnpm lint` | ESLint over the tree |
| `pnpm test:run` | full Vitest suite, one-shot |
| `pnpm test:coverage` | suite + coverage report (`coverage/`) |

Full list: [Commands](../reference/commands.md).

## See also

- [Configuration](configuration.md) — every key, defaults, fail-fast rules
- [Architecture](../concepts/architecture.md) · [HTTP API](../reference/http-api.md)
