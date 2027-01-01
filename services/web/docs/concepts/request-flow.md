# Request Flow

Every browser→backend call takes one path: feature hook → feature service → `app/api/*` route → `withAuth` → `lib/users/client` → users service. The browser never holds a downstream credential.

## Admission

```mermaid
graph TB
    START(["start: fetch /api/* from the browser"]) --> HOOK{"hook inputs<br/>valid?"}
    HOOK -->|"no"| LOCAL["form/schema error<br/>no request sent"] --> ENDL(["end: local refusal"])
    HOOK -->|"yes"| ROUTE["app/api route handler"]
    ROUTE --> AUTH{"withAuth: JWT carries<br/>a sessionId?"}
    AUTH -->|"no"| E401["401 {error: Unauthorized}"] --> ENDU(["end: unauthenticated"])
    AUTH -->|"yes"| VALID{"route payload<br/>valid?"}
    VALID -->|"no"| EVAL["400 / 413<br/>route-specific {error}"] --> ENDV(["end: refused before upstream"])
    VALID -->|"yes"| CALL["lib/users/client call<br/>x-api-key + X-Session-Id headers"]
    CALL --> UP{"upstream result?"}
    UP -->|"ok"| OK["JSON result"] --> ENDOK(["end: 200 / route success"])
    UP -->|"UsersServiceError<br/>bare unauthenticated"| E401
    UP -->|"other UsersServiceError<br/>or transport failure"| E502["502 {error: Bad Gateway}<br/>(route may map its own errors first)"] --> ENDB(["end: bad gateway"])
```

## One call, end to end

```mermaid
sequenceDiagram
    autonumber
    participant C as component (props only)
    participant H as feature hook
    participant S as feature service
    participant R as app/api route
    participant W as withAuth
    participant L as lib/users/client
    participant U as users service

    C->>H: user action (parent owns the single feature hook)
    H->>H: TanStack Query mutation/query, derived state
    H->>S: typed input
    S->>R: fetch /api/* (session cookie)
    R->>W: withAuth(request, handler)
    W->>W: getToken → sessionId claim
    W->>R: handler(sessionId) — or 401
    R->>L: validated payload + sessionId
    L->>U: Connect JSON, x-api-key (env) + X-Session-Id
    U-->>L: result or Connect code
    L-->>R: typed value or UsersServiceError
    R-->>S: JSON (route-shaped errors win over the default)
    S-->>H: parsed result
    H-->>C: cache update / derived props
    note over W,U: headers are built server-side - the browser sends only the session cookie
```

## Error mapping (`withAuth`)

| Condition | Answer |
|-----------|--------|
| No JWT, or JWT without a string `sessionId` | `401 {"error":"Unauthorized"}` |
| Upstream `unauthenticated` (no `oauthError` meta) | `401 {"error":"Unauthorized"}` — the users session is gone |
| Upstream other `UsersServiceError` | route `onUsersError` mapping when provided, else `502 {"error":"Bad Gateway"}` (logged at warn with code) |
| Transport `TypeError` (users unreachable) | `502 {"error":"Bad Gateway"}` (logged at error) |
| Anything else | rethrown to Next.js (`instrumentation.ts` `onRequestError` logs it) |

Routes map their own domain errors before the default applies — e.g. the chat analyze stream turns upstream codes into stream events ([Chat and Analysis](chat-and-analysis.md)), and the document extract route passes the parser's status through ([HTTP API](../reference/http-api.md)).

## See also

- [Auth and Sessions](auth-and-sessions.md) — where `sessionId` comes from
- [Chat and Analysis](chat-and-analysis.md) — the streaming variant · [HTTP API](../reference/http-api.md)
