CREATE TABLE IF NOT EXISTS payment_methods (
    environment       text NOT NULL CHECK (environment IN ('sandbox', 'production')),
    payment_method_id text NOT NULL,
    customer_id       text NOT NULL,
    address_id        text,
    type              text NOT NULL,
    brand             text,
    last4             text,
    expiry_month      integer,
    expiry_year       integer,
    paypal_email      text,
    origin            text,
    status            text NOT NULL DEFAULT 'active',
    saved_at          timestamptz,
    last_event_id     text NOT NULL,
    last_occurred_at  timestamptz NOT NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (environment, payment_method_id)
);

CREATE INDEX IF NOT EXISTS payment_methods_customer_idx
    ON payment_methods (environment, customer_id, saved_at DESC NULLS LAST);

CREATE OR REPLACE FUNCTION payment_methods_upsert(
    p_environment text,
    p_payment_method_id text,
    p_customer_id text,
    p_address_id text,
    p_type text,
    p_brand text,
    p_last4 text,
    p_expiry_month integer,
    p_expiry_year integer,
    p_paypal_email text,
    p_origin text,
    p_status text,
    p_saved_at timestamptz,
    p_last_event_id text,
    p_last_occurred_at timestamptz
) RETURNS void LANGUAGE sql AS $$
    INSERT INTO payment_methods (
        environment, payment_method_id, customer_id, address_id, type, brand, last4,
        expiry_month, expiry_year, paypal_email, origin, status, saved_at,
        last_event_id, last_occurred_at
    )
    VALUES (
        p_environment, p_payment_method_id, p_customer_id, p_address_id, p_type, p_brand,
        p_last4, p_expiry_month, p_expiry_year, p_paypal_email, p_origin, p_status,
        p_saved_at, p_last_event_id, p_last_occurred_at
    )
    ON CONFLICT (environment, payment_method_id) DO UPDATE
    SET customer_id = excluded.customer_id,
        address_id = excluded.address_id,
        type = excluded.type,
        brand = excluded.brand,
        last4 = excluded.last4,
        expiry_month = excluded.expiry_month,
        expiry_year = excluded.expiry_year,
        paypal_email = excluded.paypal_email,
        origin = excluded.origin,
        status = excluded.status,
        saved_at = excluded.saved_at,
        last_event_id = excluded.last_event_id,
        last_occurred_at = excluded.last_occurred_at,
        updated_at = now()
    WHERE excluded.last_occurred_at > payment_methods.last_occurred_at
       OR excluded.last_event_id = payment_methods.last_event_id;
$$;

CREATE OR REPLACE FUNCTION payment_methods_get(p_environment text, p_payment_method_id text)
RETURNS TABLE (
    environment text,
    payment_method_id text,
    customer_id text,
    address_id text,
    type text,
    brand text,
    last4 text,
    expiry_month integer,
    expiry_year integer,
    paypal_email text,
    origin text,
    status text,
    saved_at timestamptz,
    last_event_id text,
    last_occurred_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT m.environment, m.payment_method_id, m.customer_id, m.address_id, m.type,
           m.brand, m.last4, m.expiry_month, m.expiry_year, m.paypal_email, m.origin,
           m.status, m.saved_at, m.last_event_id, m.last_occurred_at, m.created_at, m.updated_at
    FROM payment_methods m
    WHERE m.environment = p_environment AND m.payment_method_id = p_payment_method_id;
$$;

CREATE OR REPLACE FUNCTION payment_methods_for_user(p_user_id uuid, p_environment text)
RETURNS TABLE (
    environment text,
    payment_method_id text,
    customer_id text,
    address_id text,
    type text,
    brand text,
    last4 text,
    expiry_month integer,
    expiry_year integer,
    paypal_email text,
    origin text,
    status text,
    saved_at timestamptz,
    last_event_id text,
    last_occurred_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT m.environment, m.payment_method_id, m.customer_id, m.address_id, m.type,
           m.brand, m.last4, m.expiry_month, m.expiry_year, m.paypal_email, m.origin,
           m.status, m.saved_at, m.last_event_id, m.last_occurred_at, m.created_at, m.updated_at
    FROM payment_methods m
    JOIN payment_customers c
      ON c.environment = m.environment AND c.customer_id = m.customer_id
    WHERE c.user_id = p_user_id
      AND (p_environment IS NULL OR p_environment = '' OR m.environment = p_environment)
      AND m.status <> 'deleted'
    ORDER BY m.saved_at DESC NULLS LAST, m.payment_method_id DESC;
$$;
