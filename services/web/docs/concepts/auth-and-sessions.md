# Auth and Sessions

NextAuth v5, JWT strategy (`auth.ts`). The JWT carries the users-service session id as `sessionId`; identity for downstream calls always comes from that claim, never from request bodies.

## Providers

| Provider | Entry | Goes through users service? |
|----------|-------|------------------------------|
| Credentials (email + password, sign-up intent, Turnstile token) | `/login`, `/signup` → `lib/auth/providers.ts` `authorize` | yes — `features/auth/services/credentials` |
| Google OAuth | `/api/auth/*` | yes — `authenticateOAuth` in the jwt callback |
| GitHub OAuth | `/api/auth/*` | yes — `authenticateOAuth` in the jwt callback |

## Callbacks (`lib/auth/callbacks/`)

| Callback | Job |
|----------|-----|
| `signIn` | OAuth only: when a link-intent cookie matches the provider **and** an existing session token is present, link the account instead of signing in; redirect to `/settings?link=linked…` or `?link_error=…` |
| `jwt` | On OAuth/credentials sign-in, store `sessionId`, `usersCheckedAt`, `sub`, `name`, `email`, `picture`. On later requests, revalidate the users session at most hourly (below) |
| `session` | Exposes the token claims to client `useSession()` |

## Session revalidation

| Rule | Detail |
|------|--------|
| Interval | `SESSION_CHECK_INTERVAL_SECONDS` = 3600 (`lib/auth/constants.ts`) |
| Due check | `validateUsersSessionIfDue` — skips when `usersCheckedAt` is recent |
| Users says `unauthenticated` | jwt returns a null token → local session invalidated |
| Any other failure | session kept, retried next window (transient faults never sign the user out) |
| Side effect | the users-side `GetMe` validation slides that session's expiry server-side |

## The proxy gate (`proxy.ts`)

Matcher-scoped middleware over: `/`, `/login`, `/signup`, `/about`, `/contact`, `/privacy`, `/support`, `/terms`, `/chat`, `/settings`.

| Token | Path | Result |
|-------|------|--------|
| present | any public page | redirect `/chat` |
| present | anything else | pass |
| absent | `/chat`, `/settings` | redirect `/login?callbackUrl=<path>` |
| absent | public page | pass |
| absent | not in matcher (e.g. `/upgrade`, `/api/*`) | proxy does not run — the route itself guards |

`/api/*` routes are **not** behind the proxy; each BFF route enforces auth itself via `withAuth` ([Request Flow](request-flow.md)).

## Sign-in and the gate

```mermaid
graph TB
    START(["start: user opens a page"]) --> TOKEN{"valid JWT?"}
    TOKEN -->|"present"| PUB{"public page?<br/>(landing · login · signup · legal)"}
    PUB -->|"yes"| REDIR["redirect /chat"] --> END(["end: signed-in home"])
    PUB -->|"no"| PASS["page renders"]
    PASS --> END
    TOKEN -->|"absent"| PROT{"protected?<br/>(/chat · /settings)"}
    PROT -->|"yes"| LOGIN["redirect /login?callbackUrl=<path>"] --> END
    PROT -->|"no"| PUBLIC["public page renders"] --> END
```

```mermaid
graph TB
    START(["start: sign-in submitted"]) --> KIND{"provider?"}
    KIND -->|"credentials"| TURN{"Turnstile token<br/>verifies server-side?"}
    TURN -->|"rejected / unavailable"| REFUSE["auth failure recorded:<br/>turnstile_rejected · turnstile_unavailable"] --> ENDF(["end: sign-in refused, no session"])
    TURN -->|"ok"| FLOW{"intent = sign-up?"}
    FLOW -->|"sign-up"| REG["users Register/Login RPC<br/>via credentials service"]
    FLOW -->|"sign-in"| REG
    KIND -->|"Google / GitHub"| OAUTH["provider redirect → /api/auth callback"]
    OAUTH --> LINK{"link-intent cookie<br/>matches provider?"}
    LINK -->|"yes, with existing session"| LINKIT["link account to existing user<br/>instead of signing in"] --> SETTINGS["/settings?link=linked|link_error=…"] --> END(["end: linked, back in settings"])
    LINK -->|"no"| AUTHN["authenticateOAuth<br/>against users service"]
    REG --> JWT["jwt callback stores<br/>sessionId + usersCheckedAt"]
    AUTHN --> JWT
    JWT --> END
```

## OAuth link flow (from Settings)

```mermaid
sequenceDiagram
    autonumber
    participant U as user (settings page)
    participant L as GET /api/linked-accounts/link
    participant N as NextAuth (signIn helper)
    participant P as OAuth provider
    participant C as signIn callback
    participant S as users service

    U->>L: ?provider=google|github
    L->>L: valid sessionId in JWT? else redirect /login
    L->>L: set detectai-oauth-link cookie (600s, httpOnly)
    L->>N: signIn(provider, redirectTo=/settings)
    N->>P: provider initiation (POST-only in Auth.js)
    P->>C: OAuth callback request (cookie + moment arrives here)
    C->>C: intent matches provider + existing session token?
    C->>S: link OAuth account to existing sessionId
    S-->>C: ok / typed error
    C-->>U: redirect /settings?link=linked|link_error=<key>
    note over C,S: linking is never a sign-in - no existing session, no link
```

## See also

- [Request Flow](request-flow.md) — `withAuth` on BFF routes
- [Configuration](../getting-started/configuration.md) — auth keys · [Secrets](../guides/secrets.md)
