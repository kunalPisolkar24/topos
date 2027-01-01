# HTTP API

Pages and BFF routes. Everything downstream of the BFF is one labelled call — contracts live in the downstream services' docs, not here. Auth model: [Auth and Sessions](../concepts/auth-and-sessions.md) · error model: [Request Flow](../concepts/request-flow.md).

## Pages (`app/`)

| Route | Group | Access |
|-------|-------|--------|
| `/` | (landing) | public |
| `/about` · `/contact` · `/privacy` · `/support` · `/terms` | (landing) | public |
| `/login` · `/signup` | (auth) | public; signed-in visitors redirect to `/chat` (proxy) |
| `/chat` | (main) | protected (proxy → `/login?callbackUrl=/chat`) |
| `/chat/[chatId]` | (main) | chat page (client-side session drives the BFF calls) |
| `/settings` | (main) | protected (proxy → `/login?callbackUrl=/settings`) |
| `/upgrade` | (main) | not in the proxy matcher — the page's own client session state applies |

## BFF routes (`app/api/`)

`withAuth` = requires a JWT carrying `sessionId`, else `401 {"error":"Unauthorized"}` ([Request Flow](../concepts/request-flow.md)).

### Auth and session

| Route | Method | Auth | Upstream |
|-------|--------|------|----------|
| `/api/auth/[...nextauth]` | GET, POST | NextAuth handlers | OAuth providers + users (via auth callbacks) |
| `/api/session/logout` | POST | `withAuth` | users session end |
| `/api/session/logout-all` | POST | `withAuth` | users: end all sessions |
| `/api/sessions` | GET | `withAuth` | users: list sessions |
| `/api/sessions/revoke` | POST | `withAuth` | users: revoke one session |
| `/api/linked-accounts` | GET | `withAuth` | users: linked OAuth accounts |
| `/api/linked-accounts/link?provider=` | GET | existing session (else `/login` redirect) | sets link-intent cookie → NextAuth OAuth start |

### Profile, usage, billing

| Route | Method | Auth | Upstream |
|-------|--------|------|----------|
| `/api/me` | GET, PATCH | `withAuth` | users profile |
| `/api/usage` | GET | `withAuth` | users usage counts |
| `/api/subscription` | GET | `withAuth` | users subscription view |
| `/api/subscription/manage` | POST | `withAuth` | users: cancel / pause / resume / clear scheduled change |
| `/api/subscription/address` | PATCH | `withAuth` | users: billing address |
| `/api/payment-methods` | GET, POST | `withAuth` | users payment methods |
| `/api/transactions` | GET | `withAuth` | users transactions |
| `/api/transactions/[transactionId]/invoice` | GET | `withAuth` | users: invoice URL |

### Chat

| Route | Method | Auth | Upstream / answer |
|-------|--------|------|-------------------|
| `/api/chat` | GET | `withAuth` | users: chat list |
| `/api/chat/[chatId]` | GET, PATCH, DELETE | `withAuth` | users: chat read / rename / delete |
| `/api/chat/analyze/stream` | POST | `withAuth` | NDJSON stream events — [Chat and Analysis](../concepts/chat-and-analysis.md) |
| `/api/chat/extract` | POST (multipart `file`) | `withAuth` | document-parser → `{text, truncated}` |

## Errors shared by BFF routes

| Answer | When |
|--------|------|
| `401 {"error":"Unauthorized"}` | no session, or upstream says the users session is gone |
| `400` / `413` `{error}` | route payload invalid / text over 1,000,000 chars (chat routes) |
| `502 {"error":"Bad Gateway"}` | upstream `UsersServiceError` with no route mapping, or users unreachable |
| route-specific `{error}` | the route maps the upstream code itself first (analyze stream events, extract passthrough) |

Successful answers are route-shaped JSON (or the NDJSON stream); the mapping layer is `lib/users/utils/to-*.ts` + `features/*/utils/mappers`.
