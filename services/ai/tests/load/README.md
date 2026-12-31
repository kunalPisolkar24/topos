# Load + e2e testing

k6 suites for the ai service. One `infra/environments/.env.load` (copy the template
`infra/environments/.env.load.example`) drives both commands; the tests only send traffic
and assert responses — the service under test is responsible for its own observability.

**Local-machine sizing is deliberate.** Template defaults are a 20-second ramp peaking at
2 arrivals/s with 5 VUs. The load scenario hard-caps VUs at 10, so careless `STAGES` edits
drop iterations (`dropped_iterations` in the summary) instead of spawning more work on the
host. Indexing an arrival pays a FastEmbed embed (dense + sparse) and a Qdrant upsert, so
arrivals are heavier than the users/content suites' — keep local stages small.

## Commands

| Command | What it does |
|---|---|
| `make load-test` | Provisions the container rig (`infra/compose/compose.load.yml`: ai + k6 on an isolated network, no service host ports) and runs the scenario against it; `db-up`, `migrate-up`, `vector-up`, and the root `infra-floci-ensure` bring postgres, qdrant, and the Floci Bedrock emulator into shape first |
| `make load-e2e` | Runs the k6 container only (`run --rm --no-deps`) against whatever `infra/environments/.env.load`'s `API_URL` names — `make run`, a docker stack, prod |
| `make load-down` | Removes the rig and any e2e-run leftovers |

Everything is configured in `infra/environments/.env.load` — `SCENARIO` included: edit the
file's `SCENARIO` line to pick the script, edit its other lines to change any knob, then
rerun. There are no CLI or shell overrides; compose injects the file wholesale into the k6
container, so one edit re-arms the runner, while the service plane keeps booting from
`infra/environments/.env` exactly as `make up` boots it — with one rig-only addition:
`compose.load.yml` overrides `AWS_ENDPOINT_URL` to `http://host.docker.internal:4566` so
the container reaches the host's Floci (the `.env` value, `localhost:4566`, is meaningless
inside a container). Postgres, Qdrant, and Floci are never part of the rig: they are the
running local stacks, reached over the host gateway on whatever
`infra/environments/.env` says.

`API_KEY` spans both files by nature: the service authenticates with
`infra/environments/.env`'s value and k6 presents `.env.load`'s — they must match. The
defaults agree (`change-me-min-16-chars`); an edited target needs its mirrored half in
`.env.load`.

The FastEmbed model cache is the bind-mounted `.cache/fastembed` shared with `make up`. A
cold cache downloads the dense, sparse, and rerank models on first use — the first smoke
run on a fresh checkout is slower for that reason alone, not service latency.

## The wire

One transport: plain REST/JSON under `/api/v1`. Generation, posts, chat, and users live
under `/ai` (`/api/v1/ai/…`) behind the `x-api-key` middleware; the probes
(`GET /api/v1/health`, `GET /api/v1/ready`) are open. Mutations carry an
`Idempotency-Key` header (required, max 255 chars): post index/delete and interaction
recording.

Refusals answer with a real HTTP status and a `{"detail": "…"}` body (validation details
are FastAPI's list form, so only the status is pinned for those rows):

| Guard | Status | Detail |
|---|---|---|
| missing or wrong `x-api-key` | 401 | `invalid or missing API key` |
| missing/oversized `Idempotency-Key`, pydantic validation (empty/oversized fields, bad enum, `limit` out of range, malformed JSON) | 422 | varies |
| HTML-only summary/tags text (nothing readable after cleaning) | 422 | `… has no readable content` |
| interaction on a post that is not indexed | 409 | `post not indexed yet` |
| embedding failed / model returned unusable output | 502 | `embedding failed` / `model returned unusable output` |
| vector/profile/idempotency store unavailable, model unavailable | 503 | varies |
| model timed out | 504 | `model timed out` |
| unknown route | 404 | `Not Found` |

There is **no rate limiter in the ai service**, so unlike the users/content suites there
is no burst-budget row; a `429` in a run is a genuine surprise and fails the checks.

## Floci and generation

The rig's Bedrock is the Floci emulator, whose Converse stub answers every call with the
same plain text (`Floci stub response for model=…`). Consequences, measured live:

- `summary` and `chat` accept any non-empty text → happy paths hold.
- `tags` (needs a JSON array) and `posts/generate` (needs post JSON) fail the service's
  output parsing on every attempt → `502 model returned unusable output`.

The smoke pins that 502 behind `AI_LOAD_GENERATION_STUB=true` (the rig default). For
`load-e2e` against a target backed by real Bedrock, set it to `false` and the same rows
assert the full happy shapes. The load scenario's generate workflow calls `summary` only,
which is honest under both targets.

## Scenarios

| Scenario | File | What it is | Pass criteria |
|---|---|---|---|
| `smoke` | `scenarios/smoke.js` | 1 VU, 1 iteration: probes, index → search → related, interactions + feed, summary/chat/stream, delete, idempotent replay, both cleanups, then the rejection matrix | every request asserts its exact answer (`checks rate==1`, `fail()` aborts on the first surprise) |
| `load` | `scenarios/load.js` | `ramping-arrival-rate` shaped by `STAGES` (template: 20s peaking at 2 arrivals/s, VUs hard-capped at 10) | `p95 < AI_LOAD_P95_MS` (7000), `p99 < AI_LOAD_P99_MS` (10000), success `>= AI_LOAD_MIN_SUCCESS_RATE` (0.99) |

The latency defaults are sized for the rig's 4-CPU/1G `ai` container (see `compose.load.yml`):
measured at the template stages, aggregate p95/p99 land near 5.5s/7.5s — indexing and chat
dominate, everything else is sub-second. At the peak arrival rate some iterations drop
(`dropped_iterations`) because a full arrival takes ~5–10s; checks only score completed
calls, so a drop is visible in the summary but does not fail the run.

The smoke's lifecycle is the contract in one pass: index post A, prove search finds it,
index a sibling B and prove `related(A)` carries B, record `view` + `save` interactions
for a fresh user and read their feed, summarize, chat (answer + stream), delete A and
prove it leaves the index, replay B's index with the same idempotency key, then run both
cleanup endpoints with `retention_days: 365` (only rows older than a year are deletable,
so the row is safe against the shared database). The rejection matrix maps the guards one
to one — missing/wrong key, missing/oversized idempotency key, empty title, oversized
tag, empty/over-limit search, empty and HTML-only generation text, empty chat query,
interaction on an unindexed post, bad interaction kind, feed `limit=0`, zero-batch
cleanup, over-long retention, malformed JSON, unknown route.

## The workload

One arrival is one self-contained post: index `load-<runsuffix>-<iteration>` (unique
idempotency key, body sized by `AI_LOAD_POST_BODY_BYTES`), run one weighted workflow
(`AI_LOAD_MIX_*`), then delete the post again — so Qdrant stays the size it was.
Workflows:

- **search** — `POST /ai/search` with the run-token query, `GET /ai/posts/{id}/related`
- **interact** — record one interaction (`view`/`like`/`save` rotating) against the
  just-indexed post, then read the user's feed
- **generate** — `POST /ai/summary` over a fresh body (the one generation call whose
  happy path is identical under the Floci stub and real Bedrock)
- **chat** — `POST /ai/chat` plus `POST /ai/chat/stream` over the run-token query

Readiness is sampled every 10th arrival; a `503` is recorded as backpressure, not a
failure.

Rows left behind: one interaction event and taste-profile state per interact arrival in
Postgres (posts are deleted; post-index events remain until retention cleanup). Purge
when the local stack gets noisy:

```sql
DELETE FROM interaction_events WHERE user_id LIKE 'load-%-%';
DELETE FROM user_taste_profiles WHERE user_id LIKE 'load-%-%';
```

## Knobs

Each knob is one env key read by its consumer with a built-in default
(`lib/config.js`): `SCENARIO` picks the script; `STAGES` and `MAX_VUS` shape the run (VU
ceiling hard-capped at 10); the `AI_LOAD_MIX_*` weights shape the workload;
`AI_LOAD_GENERATION_STUB` pins the tags/generate rows to the Floci 502 (set `false` only
against real Bedrock); `AI_LOAD_POST_BODY_BYTES` sizes indexed/summarized payloads;
`AI_LOAD_REQUEST_TIMEOUT` bounds operations (30s: first embeds and model loads are slow);
`API_URL`/`API_KEY` aim and arm the runner; and the `AI_LOAD_P95_MS`/`P99_MS`/
`MIN_SUCCESS_RATE` trio carries the budget. See `infra/environments/.env.load.example`
for the full list.

## Deliberate exclusions

- `tags`/`posts/generate` success shapes under Floci — the stub's canned text cannot
  satisfy the parsers (see above); the 502 pin or the `AI_LOAD_GENERATION_STUB=false`
  happy path covers both targets.
- `409 … already in progress` rows (duplicate idempotency key / claim lease still live)
  — constructing them deterministically needs concurrent duplicate submissions, which a
  single-arrival smoke cannot do honestly.
- Chat streaming in the load mix — covered as a smoke row; arrival-rate load keeps the
  non-streaming chat call.
- Real Bedrock latency, cost, and output quality — `load-e2e` against a real target is
  the instrument for those; thresholds there are yours to loosen.
- DB/Qdrant-down failure injection — destabilizes the local stacks the rig shares.

Threshold breaches make k6 exit non-zero, and both commands propagate that to the shell
(`docker compose run` returns the k6 container's exit code) — a green run is exit 0.
If a run is interrupted, `make load-down` removes the rig containers.
