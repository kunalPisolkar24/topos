# Chat and Analysis

Two BFF routes: text analysis streams NDJSON from `/api/chat/analyze/stream`; document upload extracts text via `/api/chat/extract` and hands the text to the same flow. Limits: `MIN_TEXT_LENGTH` 300, `MAX_TEXT_LENGTH` 1,000,000 chars (`features/chat/constants.ts`).

## Text analysis stream

Request: `POST /api/chat/analyze/stream` `{ text, model: "spark"|"flare", chatId?, userMessageId?, assistantMessageId? }` → `application/x-ndjson`, one JSON event per line.

| Event | Fields | When |
|-------|--------|------|
| `accepted` | `chatId`, `userMessageId` | chat resolved + user message saved |
| `started` | `totalChars`, `totalChunks` | upstream stream opened |
| `progress` | `processedChunks`, `totalChunks` | per chunk |
| `final` | `result` | stream complete; terminal state saved first |
| `error` | `message`, `kind?` (`rate_limited` · `usage_limit_exceeded`) | refusal after the stream opened |

Terminal message states saved upstream: `ANALYSIS_STATE_RUNNING` → `COMPLETED` | `FAILED` | `CANCELLED`.

## Stream lifecycle

```mermaid
graph TB
    START(["start: POST text + model"]) --> VALID{"payload + length<br/>300 … 1,000,000 chars?"}
    VALID -->|"no"| E400["400 too short / bad payload<br/>413 too large"] --> ENDF(["end: refused before streaming"])
    VALID -->|"yes"| CHAT{"chatId supplied?"}
    CHAT -->|"no"| CREATE["create chat (initial user<br/>message adopted by id)"]
    CHAT -->|"yes"| SAVEU["save user message<br/>(skip when adopting)"]
    CREATE --> SAVEU
    SAVEU --> RUN["save assistant message<br/>state RUNNING"]
    RUN --> ACCEPT["send accepted"] --> STREAM["analyze stream:<br/>started → progress…"]
    STREAM --> ABORT{"client aborted?"}
    ABORT -->|"yes"| CANCEL["save terminal CANCELLED<br/>'Analysis cancelled by user.'"] --> ENDC(["end: cancelled"])
    ABORT -->|"no"| DONE{"stream finished?"}
    DONE -->|"result"| SAVEOK["save terminal COMPLETED"] --> FINAL["send final"] --> ENDOK(["end: result shown + saved"])
    DONE -->|"upstream error"| SAVEF["save terminal FAILED"] --> ERR["send error<br/>(kind when rate/usage limited)"] --> ENDE(["end: error shown, state saved"])
```

## Rate-limit absorption

| Call | Behavior |
|------|----------|
| create/save calls inside the route | `callWithRateLimitRetry` — retries `resource_exhausted` at 500 / 1500 / 3000 / 4000 ms, abort-aware |
| Why safe | limiter refusals happen before the handler runs (no side effects); save RPCs are idempotent by message id |
| Analyze call itself | no retry — mapped to an `error` event (`kind: rate_limited`, or `usage_limit_exceeded` when the upstream message is exactly `usage limit exceeded`) |
| Terminal save failure | logged (warn when rate-limited), never masks the user-visible outcome |

## Stream conversation

```mermaid
sequenceDiagram
    autonumber
    participant H as chat hook/service
    participant R as /api/chat/analyze/stream
    participant U as users service
    participant I as inference (behind users)

    H->>R: POST {text, model, ids?}
    R->>R: withAuth + payload/length gate (else 400/413 JSON)
    R->>U: create chat if needed / save user message
    R->>U: save assistant message (RUNNING)
    R-->>H: {"type":"accepted",…}
    R->>U: analyzeDocument stream
    U->>I: (downstream, not web's concern)
    loop chunks
        R-->>H: {"type":"started"|"progress",…}
    end
    alt result
        R->>U: save terminal COMPLETED
        R-->>H: {"type":"final","result":…}
    else client abort
        R->>U: save terminal CANCELLED
    else upstream error
        R->>U: save terminal FAILED
        R-->>H: {"type":"error","message":…,"kind"?}
    end
    note over H,R: stream closes in all branches — finally block, no dangling response
```

## Document extract

`POST /api/chat/extract` (multipart `file`, `withAuth`) → forwards the file to the document-parser (`POST /api/v1/extract`, `x-api-key` header) → returns `{ text, truncated }`. Only the `text`/`truncated` fields are read back; a parser rejection passes its status and `detail` through; a fetch failure answers `502` with a generic message. The extracted text then enters the normal text flow above — parsing depth lives in the parser service, not here.

## See also

- [Request Flow](request-flow.md) — `withAuth` and default error mapping
- [HTTP API](../reference/http-api.md) — chat routes · [Observability](observability.md)
