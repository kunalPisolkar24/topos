CREATE TABLE IF NOT EXISTS payment_subscriptions (
    environment            text NOT NULL CHECK (environment IN ('sandbox', 'production')),
    subscription_id        text NOT NULL,
    user_id                uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    customer_id            text,
    address_id             text,
    status                 text NOT NULL,
    price_id               text,
    currency_code          text,
    scheduled_action       text CHECK (scheduled_action IN ('cancel', 'pause', 'resume')),
    scheduled_effective_at timestamptz,
    scheduled_resume_at    timestamptz,
    cancel_requested_at    timestamptz,
    current_period_start   timestamptz,
    current_period_end     timestamptz,
    next_billed_at         timestamptz,
    canceled_at            timestamptz,
    paused_at              timestamptz,
    started_at             timestamptz,
    last_event_id          text NOT NULL,
    last_occurred_at       timestamptz NOT NULL,
    created_at             timestamptz NOT NULL DEFAULT now(),
    updated_at             timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (environment, subscription_id)
);

CREATE INDEX IF NOT EXISTS payment_subscriptions_user_idx
    ON payment_subscriptions (user_id, last_occurred_at DESC);

CREATE INDEX IF NOT EXISTS payment_subscriptions_sweep_idx
    ON payment_subscriptions (environment, status, current_period_end);

CREATE OR REPLACE FUNCTION payment_subscriptions_upsert(
    p_environment text,
    p_subscription_id text,
    p_user_id uuid,
    p_customer_id text,
    p_address_id text,
    p_status text,
    p_price_id text,
    p_currency_code text,
    p_scheduled_action text,
    p_scheduled_effective_at timestamptz,
    p_scheduled_resume_at timestamptz,
    p_cancel_requested_at timestamptz,
    p_current_period_start timestamptz,
    p_current_period_end timestamptz,
    p_next_billed_at timestamptz,
    p_canceled_at timestamptz,
    p_paused_at timestamptz,
    p_started_at timestamptz,
    p_last_event_id text,
    p_last_occurred_at timestamptz
) RETURNS void LANGUAGE sql AS $$
    INSERT INTO payment_subscriptions (
        environment, subscription_id, user_id, customer_id, address_id, status, price_id,
        currency_code, scheduled_action, scheduled_effective_at, scheduled_resume_at,
        cancel_requested_at, current_period_start, current_period_end, next_billed_at,
        canceled_at, paused_at, started_at, last_event_id, last_occurred_at
    )
    VALUES (
        p_environment, p_subscription_id, p_user_id, p_customer_id, p_address_id, p_status,
        p_price_id, p_currency_code, p_scheduled_action, p_scheduled_effective_at,
        p_scheduled_resume_at, p_cancel_requested_at, p_current_period_start, p_current_period_end,
        p_next_billed_at, p_canceled_at, p_paused_at, p_started_at, p_last_event_id, p_last_occurred_at
    )
    ON CONFLICT (environment, subscription_id) DO UPDATE
    SET customer_id = excluded.customer_id,
        address_id = excluded.address_id,
        status = excluded.status,
        price_id = excluded.price_id,
        currency_code = excluded.currency_code,
        scheduled_action = excluded.scheduled_action,
        scheduled_effective_at = excluded.scheduled_effective_at,
        scheduled_resume_at = excluded.scheduled_resume_at,
        cancel_requested_at = excluded.cancel_requested_at,
        current_period_start = excluded.current_period_start,
        current_period_end = excluded.current_period_end,
        next_billed_at = excluded.next_billed_at,
        canceled_at = excluded.canceled_at,
        paused_at = excluded.paused_at,
        started_at = excluded.started_at,
        last_event_id = excluded.last_event_id,
        last_occurred_at = excluded.last_occurred_at,
        updated_at = now()
    WHERE excluded.last_occurred_at > payment_subscriptions.last_occurred_at
       OR excluded.last_event_id = payment_subscriptions.last_event_id;
$$;

CREATE OR REPLACE FUNCTION payment_subscriptions_get(p_environment text, p_subscription_id text)
RETURNS TABLE (
    environment text,
    subscription_id text,
    user_id uuid,
    customer_id text,
    address_id text,
    status text,
    price_id text,
    currency_code text,
    scheduled_action text,
    scheduled_effective_at timestamptz,
    scheduled_resume_at timestamptz,
    cancel_requested_at timestamptz,
    current_period_start timestamptz,
    current_period_end timestamptz,
    next_billed_at timestamptz,
    canceled_at timestamptz,
    paused_at timestamptz,
    started_at timestamptz,
    last_event_id text,
    last_occurred_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT s.environment, s.subscription_id, s.user_id, s.customer_id, s.address_id,
           s.status, s.price_id, s.currency_code, s.scheduled_action, s.scheduled_effective_at,
           s.scheduled_resume_at, s.cancel_requested_at, s.current_period_start,
           s.current_period_end, s.next_billed_at, s.canceled_at, s.paused_at, s.started_at,
           s.last_event_id, s.last_occurred_at, s.created_at, s.updated_at
    FROM payment_subscriptions s
    WHERE s.environment = p_environment AND s.subscription_id = p_subscription_id;
$$;

CREATE OR REPLACE FUNCTION payment_subscriptions_for_user(p_user_id uuid)
RETURNS TABLE (
    environment text,
    subscription_id text,
    user_id uuid,
    customer_id text,
    address_id text,
    status text,
    price_id text,
    currency_code text,
    scheduled_action text,
    scheduled_effective_at timestamptz,
    scheduled_resume_at timestamptz,
    cancel_requested_at timestamptz,
    current_period_start timestamptz,
    current_period_end timestamptz,
    next_billed_at timestamptz,
    canceled_at timestamptz,
    paused_at timestamptz,
    started_at timestamptz,
    last_event_id text,
    last_occurred_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT s.environment, s.subscription_id, s.user_id, s.customer_id, s.address_id,
           s.status, s.price_id, s.currency_code, s.scheduled_action, s.scheduled_effective_at,
           s.scheduled_resume_at, s.cancel_requested_at, s.current_period_start,
           s.current_period_end, s.next_billed_at, s.canceled_at, s.paused_at, s.started_at,
           s.last_event_id, s.last_occurred_at, s.created_at, s.updated_at
    FROM payment_subscriptions s
    WHERE s.user_id = p_user_id
    ORDER BY s.last_occurred_at DESC, s.subscription_id DESC;
$$;

CREATE OR REPLACE FUNCTION payment_subscriptions_due(
    p_environment text,
    p_sweep_time timestamptz,
    p_limit integer
)
RETURNS TABLE (
    environment text,
    subscription_id text,
    user_id uuid,
    customer_id text,
    address_id text,
    status text,
    price_id text,
    currency_code text,
    scheduled_action text,
    scheduled_effective_at timestamptz,
    scheduled_resume_at timestamptz,
    cancel_requested_at timestamptz,
    current_period_start timestamptz,
    current_period_end timestamptz,
    next_billed_at timestamptz,
    canceled_at timestamptz,
    paused_at timestamptz,
    started_at timestamptz,
    last_event_id text,
    last_occurred_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT s.environment, s.subscription_id, s.user_id, s.customer_id, s.address_id,
           s.status, s.price_id, s.currency_code, s.scheduled_action, s.scheduled_effective_at,
           s.scheduled_resume_at, s.cancel_requested_at, s.current_period_start,
           s.current_period_end, s.next_billed_at, s.canceled_at, s.paused_at, s.started_at,
           s.last_event_id, s.last_occurred_at, s.created_at, s.updated_at
    FROM payment_subscriptions s
    WHERE s.environment = p_environment
      AND s.status IN ('active', 'trialing', 'past_due')
      AND (s.scheduled_action IS NULL OR s.scheduled_action = 'cancel')
      AND s.current_period_end IS NOT NULL
      AND s.current_period_end < p_sweep_time
    ORDER BY s.current_period_end
    LIMIT LEAST(GREATEST(COALESCE(p_limit, 1), 1), 10000)
    FOR UPDATE OF s SKIP LOCKED;
$$;

CREATE OR REPLACE FUNCTION payment_subscriptions_sweep_cancel(
    p_environment text,
    p_subscription_id text,
    p_sweep_time timestamptz
) RETURNS boolean LANGUAGE sql AS $$
    WITH updated AS (
        UPDATE payment_subscriptions s
        SET status = 'canceled',
            canceled_at = p_sweep_time,
            scheduled_action = NULL,
            scheduled_effective_at = NULL,
            scheduled_resume_at = NULL,
            last_occurred_at = p_sweep_time,
            updated_at = now()
        WHERE s.environment = p_environment
          AND s.subscription_id = p_subscription_id
          AND s.status IN ('active', 'trialing', 'past_due')
          AND (s.scheduled_action IS NULL OR s.scheduled_action = 'cancel')
          AND s.current_period_end IS NOT NULL
          AND s.current_period_end < p_sweep_time
          AND s.last_occurred_at <= p_sweep_time
        RETURNING s.subscription_id
    )
    SELECT EXISTS (SELECT 1 FROM updated);
$$;
