CREATE TABLE IF NOT EXISTS payment_customers (
    environment      text NOT NULL CHECK (environment IN ('sandbox', 'production')),
    customer_id      text NOT NULL,
    user_id          uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    email            text,
    status           text,
    last_event_id    text NOT NULL,
    last_occurred_at timestamptz NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (environment, customer_id)
);

CREATE INDEX IF NOT EXISTS payment_customers_user_idx
    ON payment_customers (user_id, environment);

CREATE OR REPLACE FUNCTION payment_customers_upsert(
    p_environment text,
    p_customer_id text,
    p_user_id uuid,
    p_email text,
    p_status text,
    p_last_event_id text,
    p_last_occurred_at timestamptz
) RETURNS void LANGUAGE sql AS $$
    INSERT INTO payment_customers (
        environment, customer_id, user_id, email, status, last_event_id, last_occurred_at
    )
    VALUES (p_environment, p_customer_id, p_user_id, p_email, p_status, p_last_event_id, p_last_occurred_at)
    ON CONFLICT (environment, customer_id) DO UPDATE
    SET email = excluded.email,
        status = excluded.status,
        last_event_id = excluded.last_event_id,
        last_occurred_at = excluded.last_occurred_at,
        updated_at = now()
    WHERE excluded.last_occurred_at > payment_customers.last_occurred_at
       OR excluded.last_event_id = payment_customers.last_event_id;
$$;

CREATE OR REPLACE FUNCTION payment_customers_get(p_environment text, p_customer_id text)
RETURNS TABLE (
    environment text,
    customer_id text,
    user_id uuid,
    email text,
    status text,
    last_event_id text,
    last_occurred_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT c.environment, c.customer_id, c.user_id, c.email, c.status,
           c.last_event_id, c.last_occurred_at, c.created_at, c.updated_at
    FROM payment_customers c
    WHERE c.environment = p_environment AND c.customer_id = p_customer_id;
$$;
