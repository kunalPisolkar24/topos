# Load + e2e testing

k6 suites for the users service. One `infra/environments/.env.load` (copy the template
`infra/environments/.env.load.example`) drives both commands; the tests only send traffic
and assert responses — the service under test is responsible for its own observability.

**Local-machine sizing is deliberate.** Template defaults are a 20-second ramp peaking at
2 arrivals/s with 5 VUs (~22 account lifecycles per load run). The load scenario hard-caps
VUs at 10, so careless `STAGES` edits drop iterations (`dropped_iterations` in the summary)
instead of spawning more work on the host. Containers in the rig carry CPU/memory limits.

## Commands

| Command | What it does |
|---|---|
| `make load-test` | Provisions the container rig (`infra/compose/compose.load.yml`: users + k6 on an isolated network, no service host ports) and runs the scenario against it; `db-up`, `cache-up`, and `migrate-up` bring the local postgres and redis into shape first |
| `make load-e2e` | Runs the k6 container only (`run --rm --no-deps`) against whatever `infra/environments/.env.load`'s `API_URL` names — `make run`, a docker stack, prod |
| `make load-down` | Removes the rig and any e2e-run leftovers |

Everything is configured in `infra/environments/.env.load` — `SCENARIO` and
`DOWNSTREAM_SERVICES` included: edit the file's lines to pick the script and rig shape,
edit its other lines to change any knob, then rerun. There are no CLI or shell overrides;
compose injects the file wholesale into the k6 container, so one edit re-arms the runner,
while the service plane keeps booting from `infra/environments/.env` exactly as `make up`
boots it. The file defines only what k6 needs — postgres, redis (and mongo, when
downstream is on) are never part of the rig: the local stacks stay external, and the
service reaches them over the host gateway on whatever `infra/environments/.env` says.

`API_KEY` spans both files by nature: the service authenticates with
`infra/environments/.env`'s value and k6 presents `.env.load`'s — they must match. The
defaults agree; an edited target needs its mirrored half in `.env.load`.

The rig boots the dev plane (`ENV_TYPE=dev`) with rig-only rate ceilings
(`RATE_LIMIT_READ_MAX`/`RATE_LIMIT_WRITE_MAX` = 120 in `compose.load.yml`), so the rig
never reaches for the secrets plane. `USERS_LOAD_WRITE_LIMIT` mirrors the write ceiling
for the smoke's budget row; for `load-e2e`, set it to the target's real write max.

## The wire

One transport: Connect over HTTP/1.1 (`POST {base_url}/{service}/{Procedure}`,
`Content-Type: application/json`, `Connect-Protocol-Version: 1`). The users server is
HTTP/1.1-only — there is no h2c/reflection listener, so unlike the chats rig there is no
native-gRPC mode. Six services share the port: `users.v1.AuthService`, `UserService`,
`PaymentService`, `PaymentWorkerService`, `ChatService` (facade), `InferenceService` (facade).

Auth is two headers: `x-api-key` on every call, plus `X-Session-Id` (the session id
returned by Register/Login) on the authenticated procedures. The user id is derived
server-side from the session — k6 never sends `x-user-id` to users. Refusals answer with
the Connect code's HTTP status and a `{"code": "...", "message": "..."}` body:

| Guard | Status | Code |
|---|---|---|
| missing/wrong `x-api-key`, missing/invalid/revoked `X-Session-Id` | 401 | `unauthenticated` |
| invalid input (empty email/password, oversized password, malformed uuids, bad payment payloads, zero batch limits) | 400 | `invalid_argument` |
| duplicate register, duplicate-linked provider | 409 | `already_exists` |
| burst budget spent | 429 | `resource_exhausted` |
| downstream not configured / unreachable | 503 | `unavailable` |

`AnalyzeDocument` is server-streaming `application/connect+json`: the request is one
Connect frame (flags + uint32 length + JSON), and k6's HTTP client buffers the whole
response (requested binary — k6's default string decoding mangles frame length bytes
≥ 0x80), which `lib/streaming.js` then parses frame by frame (data frames are events;
the `0x02` trailer frame carries the end-stream error). Total duration and event order
are measured faithfully; per-event timing is not available through the facade. Refusals
before the first event may arrive as a plain HTTP error body instead of a trailer — the
parser maps both to the same code.

## Downstream services (`DOWNSTREAM_SERVICES=true`)

Off (default): the rig clears `CHATS_URL`/`INFERENCE_URL`, users installs its null
clients, and the facade rows assert the deterministic `503 unavailable` — including the
streaming trailer error. On: `mk/load.mk` adds `compose.load.downstream.yml` with the
`downstream` profile (chats + inference on the load network, no host ports), users'
`CHATS_URL`/`INFERENCE_URL` point at the rig hostnames, and mongo joins the external
stacks. The rig overrides the downstream API keys to the local-dev template values from
users' own `.env.example` so the wiring is deterministic; inference also mounts
`services/inference/models`. Both facades come together — there is no chats-only mode.
The bool must reflect how the target is actually wired: `load-e2e` with `true` against
a stack missing a downstream fails the facade rows on purpose. Downstream ops record
against their own metric set (`users_*_downstream_*`, `users_*_stream_*`) so inference
latency never owns the users thresholds.

## Scenarios

| Scenario | File | What it is | Pass criteria |
|---|---|---|---|
| `smoke` | `scenarios/smoke.js` | 1 VU, 1 iteration: probes, the auth/session lifecycle, the payments state machine, downstream rows, the rejection matrix, then the read and write budgets | every request asserts its exact answer |
| `load` | `scenarios/load.js` | `ramping-arrival-rate` shaped by `STAGES` (template: 20s peaking at 2 arrivals/s) | `p95 < USERS_LOAD_P95_MS` (500), `p99 < USERS_LOAD_P99_MS` (1000), success `>= 99%` |

The smoke's lifecycle is the contract in one pass: register (plus duplicate and
case-variant duplicate → 409), wrong-password and ghost logins (401), login, `GetMe`,
`GetUsage` self-consistency, `ListSessions` (both sessions, `current` flag), repeated
`GetMe` on the live session, revoke the first session (then 401), `Logout` (then 401), a foreign revoke
pinned to current behavior (the DB row is untouched, but the cache layer negative-marks
the victim session for a minute, so the victim is refused until it expires), and
`LogoutAll` killing both sessions of its
account via the epoch. The payments section drives the state machine through observable
premium flips: an unknown-type event changes nothing and a malformed payload is
rejected at ingest; a
customer-resolved subscription turns premium on; a stale (older `occurred_at`) cancel is
ignored; a fresh cancel turns it off; recreate then `Sweep` turns it off again — with a
duplicate `event_id` ingest asserting `inserted:false` along the way. The rejection
matrix maps the guards one to one, and the run ends with the two budget rows: a dedicated
account exhausting its per-user read scope, then malformed `OAuthSignIn` calls exhausting
the per-IP write scope (rejected before any verifier/Argon2/DB work, so the row is cheap
and needs no account). `fail()` aborts the pass on the first surprise.

## The workload

One arrival is one self-contained account: register a unique tagged email
(`load-<runsuffix>-<iteration>@example.com`, suffix minted once per run in `setup()`),
run one weighted workflow, then log out (or `LogoutAll`). Workflows are chosen by DB-op
profile (`USERS_LOAD_MIX_*`):

- **read** — `GetMe` (cold cache-aside fill), `GetUsage` (two uncached PG reads),
  `ListSessions`, `GetMe` again (warm hit)
- **auth** — `Login` (credentials read + Argon2 verify + session insert), `GetMe`
  (session lookup + touch), `LogoutAll` (bulk revoke + epoch write)
- **session** — second `Login`, `ListSessions`, `RevokeSession` on the second session,
  `GetMe` on the first
- **ingest** — two `IngestEvent` inserts with unique event ids
- **batch** — ingest a due subscription, `ProcessBatch`, `Sweep`, `GetUsage`.
  Assertions are shape-only (200 + integer counts): the payment queues are global, so
  concurrent arrivals legitimately change the counts. Environment is hard-forced to
  `sandbox` in config.
- **downstream** (only when on) — chat lifecycle, `Detect`, or streaming
  `AnalyzeDocument` (share via `USERS_LOAD_MIX_STREAM`); a streaming arrival holds its
  VU for the whole stream, so `MAX_VUs` must cover `rate × stream_duration`. Streams
  shed by downstream admission control (`resource_exhausted` trailer, zero events) are
  counted separately as backpressure rather than failures — at forced-stream rates on
  a small local inference container most concurrent streams shed, which is the
  downstream capacity signal, not malformed-stream breakage. The smoke stays strict.

Every arrival also pays, on its first authenticated call, the cold session lookup
(PG read + lock + cache fill) and the session-activity touch update. The unauthenticated
budget is counted per client IP (Register/Login): with the rig ceiling of 120/min the
runner tops out at 2 registrations/s, which is exactly the template's peak. A harsher
target needs `RATE_LIMIT_WRITE_MAX` raised on the service side and
`USERS_LOAD_WRITE_LIMIT` mirrored here. A run that hits 429s outside the smoke budget
rows counts them (`users_load_rate_limited`) and fails — a load test that measures the
limiter measures nothing. Readiness is sampled every 10th arrival; a `503` is recorded
as backpressure, not a failure.

Rows left behind: one user + identity and one or two sessions per arrival (revoked, not
deleted — there is no delete-user RPC), plus payment events/subscriptions from ingest
and batch workflows. Purge in FK order when the local stack gets noisy:

```sql
DELETE FROM payment_events WHERE event_id LIKE 'evt_load-%';
DELETE FROM payment_transactions WHERE user_id IN (SELECT id FROM users WHERE email LIKE 'load-%@%');
DELETE FROM payment_subscriptions WHERE user_id IN (SELECT id FROM users WHERE email LIKE 'load-%@%');
DELETE FROM payment_customers WHERE user_id IN (SELECT id FROM users WHERE email LIKE 'load-%@%');
DELETE FROM users WHERE email LIKE 'load-%@%';
```

## Knobs

Each knob is one env key read by its consumer with a built-in default
(`lib/config.js`): `SCENARIO` picks the script; `DOWNSTREAM_SERVICES` picks the rig
profile and facade rows; `STAGES` and `MAX_VUS` shape the run (VU ceiling hard-capped
at 10); the `USERS_LOAD_MIX_*` weights shape the workload; `USERS_LOAD_PASSWORD` is the
per-account password; `USERS_LOAD_WRITE_LIMIT` mirrors the target's write ceiling for
the smoke budget row; `USERS_LOAD_READ_BUDGET_ATTEMPTS` caps the read-budget loop;
`USERS_LOAD_PAYMENT_BATCH_LIMIT` and `USERS_LOAD_SMOKE_ATTEMPTS` bound the payments
processing loops; `USERS_LOAD_CONTENT_BYTES`, `USERS_LOAD_ANALYZE_CHARS`, and
`USERS_LOAD_MODEL_ID` size/shape downstream payloads;
`USERS_LOAD_REQUEST_TIMEOUT`/`USERS_LOAD_STREAM_TIMEOUT` bound unary/streaming calls;
`API_URL`/`API_KEY` aim and arm the runner; and the
`USERS_LOAD_P95_MS`/`P99_MS`/`MIN_SUCCESS_RATE` trio carries the budget. See
`infra/environments/.env.load.example` for the full list.

## Deliberate exclusions

- `OAuthSignIn` success paths — real Google/GitHub verification is an external network
  call, not a DB op; validation refusals are covered (and drive the write-budget row).
- Daily usage-limit refusal — reaching it needs 100 charges on one account, which
  contradicts the tiny local sizing; it is unit-tested.
- Session expiry — the 168h TTL (336h max lifetime) cannot be constructed in a run; the
  revoked-session path exercises the same interceptor branch.
- DB-down failure injection — destabilizes the local stacks the rig shares.

Threshold breaches make k6 exit non-zero, and both commands propagate that to the shell
(`docker compose run` returns the k6 container's exit code) — a green run is exit 0.
If a run is interrupted, `make load-down` removes the rig containers.
