CREATE TABLE IF NOT EXISTS payment_events (
    event_id        text PRIMARY KEY,
    environment     text NOT NULL CHECK (environment IN ('sandbox', 'production')),
    event_type      text NOT NULL,
    occurred_at     timestamptz NOT NULL,
    notification_id text,
    source          text NOT NULL DEFAULT 'paddle',
    user_id         uuid REFERENCES users(id) ON DELETE SET NULL,
    customer_id     text,
    subscription_id text,
    transaction_id  text,
    payload         jsonb NOT NULL,
    status          text NOT NULL CHECK (status IN
                        ('received', 'orphan', 'failed', 'applied', 'stale', 'ignored')),
    attempts        integer NOT NULL DEFAULT 0,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    claimed_at      timestamptz,
    last_error      text,
    applied_at      timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS payment_events_sweep_idx
    ON payment_events (status, next_attempt_at)
    WHERE status IN ('received', 'orphan', 'failed');

CREATE INDEX IF NOT EXISTS payment_events_retention_idx
    ON payment_events (created_at)
    WHERE status IN ('applied', 'stale', 'ignored');

CREATE OR REPLACE FUNCTION payment_events_create(
    p_event_id text,
    p_environment text,
    p_event_type text,
    p_occurred_at timestamptz,
    p_notification_id text,
    p_source text,
    p_status text,
    p_user_id uuid,
    p_customer_id text,
    p_subscription_id text,
    p_transaction_id text,
    p_payload jsonb
) RETURNS boolean LANGUAGE sql AS $$
    WITH inserted AS (
        INSERT INTO payment_events (
            event_id, environment, event_type, occurred_at, notification_id, source,
            status, user_id, customer_id, subscription_id, transaction_id, payload
        )
        VALUES (
            p_event_id, p_environment, p_event_type, p_occurred_at, p_notification_id,
            coalesce(p_source, 'paddle'), p_status, p_user_id, p_customer_id,
            p_subscription_id, p_transaction_id, p_payload
        )
        ON CONFLICT (event_id) DO NOTHING
        RETURNING payment_events.event_id
    )
    SELECT EXISTS (SELECT 1 FROM inserted);
$$;

CREATE OR REPLACE FUNCTION payment_events_get(p_event_id text)
RETURNS TABLE (
    event_id text,
    environment text,
    event_type text,
    occurred_at timestamptz,
    notification_id text,
    source text,
    user_id uuid,
    customer_id text,
    subscription_id text,
    transaction_id text,
    payload jsonb,
    status text,
    attempts integer,
    next_attempt_at timestamptz,
    claimed_at timestamptz,
    last_error text,
    applied_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT e.event_id, e.environment, e.event_type, e.occurred_at, e.notification_id,
           e.source, e.user_id, e.customer_id, e.subscription_id, e.transaction_id,
           e.payload, e.status, e.attempts, e.next_attempt_at, e.claimed_at,
           e.last_error, e.applied_at, e.created_at, e.updated_at
    FROM payment_events e
    WHERE e.event_id = p_event_id;
$$;

CREATE OR REPLACE FUNCTION payment_events_claim(p_limit integer, p_lease interval)
RETURNS TABLE (
    event_id text,
    environment text,
    event_type text,
    occurred_at timestamptz,
    notification_id text,
    source text,
    user_id uuid,
    customer_id text,
    subscription_id text,
    transaction_id text,
    payload jsonb,
    status text,
    attempts integer,
    next_attempt_at timestamptz,
    claimed_at timestamptz,
    last_error text,
    applied_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    WITH picked AS (
        SELECT pe.event_id
        FROM payment_events pe
        WHERE pe.status IN ('received', 'orphan', 'failed')
          AND pe.next_attempt_at <= now()
          AND (pe.claimed_at IS NULL OR pe.claimed_at < now() - p_lease)
        ORDER BY pe.next_attempt_at, pe.occurred_at
        LIMIT LEAST(GREATEST(COALESCE(p_limit, 1), 1), 10000)
        FOR UPDATE OF pe SKIP LOCKED
    ),
    claimed AS (
        UPDATE payment_events e
        SET claimed_at = now(),
            attempts = e.attempts + 1,
            updated_at = now()
        FROM picked
        WHERE e.event_id = picked.event_id
        RETURNING e.event_id, e.environment, e.event_type, e.occurred_at, e.notification_id,
                  e.source, e.user_id, e.customer_id, e.subscription_id, e.transaction_id,
                  e.payload, e.status, e.attempts, e.next_attempt_at, e.claimed_at,
                  e.last_error, e.applied_at, e.created_at, e.updated_at
    )
    SELECT c.event_id, c.environment, c.event_type, c.occurred_at, c.notification_id,
           c.source, c.user_id, c.customer_id, c.subscription_id, c.transaction_id,
           c.payload, c.status, c.attempts, c.next_attempt_at, c.claimed_at,
           c.last_error, c.applied_at, c.created_at, c.updated_at
    FROM claimed c;
$$;

CREATE OR REPLACE FUNCTION payment_events_mark_applied(p_event_id text, p_applied_at timestamptz)
RETURNS void LANGUAGE sql AS $$
    UPDATE payment_events e
    SET status = 'applied',
        applied_at = p_applied_at,
        claimed_at = NULL,
        updated_at = now()
    WHERE e.event_id = p_event_id;
$$;

CREATE OR REPLACE FUNCTION payment_events_mark_failed(
    p_event_id text,
    p_error text,
    p_next_attempt_at timestamptz
) RETURNS void LANGUAGE sql AS $$
    UPDATE payment_events e
    SET status = 'failed',
        last_error = p_error,
        next_attempt_at = p_next_attempt_at,
        claimed_at = NULL,
        updated_at = now()
    WHERE e.event_id = p_event_id;
$$;

CREATE OR REPLACE FUNCTION payment_events_set_status(p_event_id text, p_status text, p_reason text)
RETURNS void LANGUAGE sql AS $$
    UPDATE payment_events e
    SET status = p_status,
        last_error = NULLIF(p_reason, ''),
        claimed_at = NULL,
        updated_at = now()
    WHERE e.event_id = p_event_id;
$$;

CREATE OR REPLACE FUNCTION payment_events_release(p_event_id text)
RETURNS void LANGUAGE sql AS $$
    UPDATE payment_events e
    SET claimed_at = NULL, updated_at = now()
    WHERE e.event_id = p_event_id;
$$;

CREATE OR REPLACE FUNCTION payment_events_cleanup(p_older_than interval, p_limit integer)
RETURNS integer LANGUAGE sql AS $$
    WITH stale AS (
        SELECT e.event_id
        FROM payment_events e
        WHERE (e.status IN ('applied', 'stale') AND e.created_at < now() - p_older_than)
           OR (e.status = 'ignored' AND e.created_at < now() - GREATEST(p_older_than, interval '14 days'))
        ORDER BY e.created_at
        LIMIT LEAST(GREATEST(COALESCE(p_limit, 1000), 1), 10000)
        FOR UPDATE OF e SKIP LOCKED
    ),
    deleted AS (
        DELETE FROM payment_events e USING stale WHERE e.event_id = stale.event_id
        RETURNING e.event_id
    )
    SELECT count(*)::integer FROM deleted;
$$;
