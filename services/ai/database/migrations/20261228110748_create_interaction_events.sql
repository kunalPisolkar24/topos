-- migrate:up
CREATE TABLE IF NOT EXISTS interaction_events (
    consumer     text NOT NULL DEFAULT 'user-interactions',
    event_id     text NOT NULL,
    user_id      text NOT NULL,
    post_id      text NOT NULL,
    kind         text NOT NULL CHECK (kind IN ('view', 'like', 'save')),
    status       text NOT NULL DEFAULT 'PROCESSING'
                 CHECK (status IN ('PROCESSING', 'COMPLETED', 'FAILED')),
    attempts     integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    claim_token  uuid NOT NULL,
    claimed_at   timestamptz NOT NULL DEFAULT now(),
    completed_at timestamptz,
    last_error   text NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (consumer, event_id)
);

CREATE INDEX IF NOT EXISTS interaction_events_completed_idx
    ON interaction_events (completed_at) WHERE status = 'COMPLETED';

CREATE INDEX IF NOT EXISTS interaction_events_failed_idx
    ON interaction_events (updated_at) WHERE status = 'FAILED';

CREATE INDEX IF NOT EXISTS interaction_events_processing_idx
    ON interaction_events (claimed_at) WHERE status = 'PROCESSING';

CREATE OR REPLACE FUNCTION interaction_events_create(
    p_consumer text,
    p_event_id text,
    p_user_id text,
    p_post_id text,
    p_kind text,
    p_claim_token uuid
) RETURNS boolean LANGUAGE sql AS $$
    WITH inserted AS (
        INSERT INTO interaction_events (
            consumer, event_id, user_id, post_id, kind, status, attempts, claim_token, claimed_at
        )
        VALUES (
            p_consumer, p_event_id, p_user_id, p_post_id, p_kind, 'PROCESSING', 1, p_claim_token, now()
        )
        ON CONFLICT (consumer, event_id) DO NOTHING
        RETURNING claim_token
    )
    SELECT EXISTS (SELECT 1 FROM inserted);
$$;

CREATE OR REPLACE FUNCTION interaction_events_get(
    p_consumer text,
    p_event_id text
) RETURNS TABLE (
    consumer text,
    event_id text,
    user_id text,
    post_id text,
    kind text,
    status text,
    attempts integer,
    claim_token uuid,
    claimed_at timestamptz,
    completed_at timestamptz,
    last_error text,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql STABLE AS $$
    SELECT e.consumer, e.event_id, e.user_id, e.post_id, e.kind, e.status,
           e.attempts, e.claim_token, e.claimed_at, e.completed_at,
           e.last_error, e.created_at, e.updated_at
    FROM interaction_events e
    WHERE e.consumer = p_consumer AND e.event_id = p_event_id;
$$;

CREATE OR REPLACE FUNCTION interaction_events_reclaim(
    p_consumer text,
    p_event_id text,
    p_expected_token uuid,
    p_new_token uuid
) RETURNS boolean LANGUAGE sql AS $$
    WITH updated AS (
        UPDATE interaction_events e
        SET status = 'PROCESSING',
            claim_token = p_new_token,
            claimed_at = now(),
            attempts = e.attempts + 1,
            completed_at = NULL,
            last_error = '',
            updated_at = now()
        WHERE e.consumer = p_consumer
          AND e.event_id = p_event_id
          AND e.claim_token = p_expected_token
          AND e.status IN ('PROCESSING', 'FAILED')
        RETURNING e.claim_token
    )
    SELECT EXISTS (SELECT 1 FROM updated);
$$;

CREATE OR REPLACE FUNCTION interaction_events_complete(
    p_consumer text,
    p_event_id text,
    p_claim_token uuid
) RETURNS boolean LANGUAGE sql AS $$
    WITH updated AS (
        UPDATE interaction_events e
        SET status = 'COMPLETED',
            completed_at = now(),
            last_error = '',
            updated_at = now()
        WHERE e.consumer = p_consumer
          AND e.event_id = p_event_id
          AND e.claim_token = p_claim_token
          AND e.status = 'PROCESSING'
        RETURNING e.claim_token
    )
    SELECT EXISTS (SELECT 1 FROM updated);
$$;

CREATE OR REPLACE FUNCTION interaction_events_fail(
    p_consumer text,
    p_event_id text,
    p_claim_token uuid,
    p_error text
) RETURNS boolean LANGUAGE sql AS $$
    WITH updated AS (
        UPDATE interaction_events e
        SET status = 'FAILED',
            last_error = p_error,
            updated_at = now()
        WHERE e.consumer = p_consumer
          AND e.event_id = p_event_id
          AND e.claim_token = p_claim_token
          AND e.status = 'PROCESSING'
        RETURNING e.claim_token
    )
    SELECT EXISTS (SELECT 1 FROM updated);
$$;

CREATE OR REPLACE FUNCTION interaction_events_cleanup(
    p_batch_limit integer,
    p_cutoff timestamptz
) RETURNS integer LANGUAGE sql AS $$
    WITH stale AS (
        SELECT consumer, event_id
        FROM interaction_events
        WHERE (status = 'COMPLETED' AND completed_at < p_cutoff)
           OR (status = 'FAILED' AND updated_at < p_cutoff)
           OR (status = 'PROCESSING' AND claimed_at < p_cutoff)
        LIMIT LEAST(GREATEST(COALESCE(p_batch_limit, 1000), 1), 10000)
        FOR UPDATE SKIP LOCKED
    ),
    deleted AS (
        DELETE FROM interaction_events e
        USING stale
        WHERE e.consumer = stale.consumer AND e.event_id = stale.event_id
        RETURNING e.event_id
    )
    SELECT count(*)::integer FROM deleted;
$$;

-- migrate:down
DROP FUNCTION IF EXISTS interaction_events_create(text, text, text, text, text, uuid);
DROP FUNCTION IF EXISTS interaction_events_get(text, text);
DROP FUNCTION IF EXISTS interaction_events_reclaim(text, text, uuid, uuid);
DROP FUNCTION IF EXISTS interaction_events_complete(text, text, uuid);
DROP FUNCTION IF EXISTS interaction_events_fail(text, text, uuid, text);
DROP FUNCTION IF EXISTS interaction_events_cleanup(integer, timestamptz);
DROP TABLE IF EXISTS interaction_events;
