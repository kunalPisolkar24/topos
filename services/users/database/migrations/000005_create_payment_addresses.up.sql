CREATE TABLE IF NOT EXISTS payment_addresses (
    environment      text NOT NULL CHECK (environment IN ('sandbox', 'production')),
    address_id       text NOT NULL,
    customer_id      text NOT NULL,
    country_code     text NOT NULL,
    first_line       text,
    second_line      text,
    region           text,
    city             text,
    postal_code      text,
    description      text,
    status           text,
    last_event_id    text NOT NULL,
    last_occurred_at timestamptz NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (environment, address_id)
);

CREATE OR REPLACE FUNCTION payment_addresses_upsert(
    p_environment text,
    p_address_id text,
    p_customer_id text,
    p_country_code text,
    p_first_line text,
    p_second_line text,
    p_region text,
    p_city text,
    p_postal_code text,
    p_description text,
    p_status text,
    p_last_event_id text,
    p_last_occurred_at timestamptz
) RETURNS void LANGUAGE sql AS $$
    INSERT INTO payment_addresses (
        environment, address_id, customer_id, country_code, first_line, second_line,
        region, city, postal_code, description, status, last_event_id, last_occurred_at
    )
    VALUES (
        p_environment, p_address_id, p_customer_id, p_country_code, p_first_line, p_second_line,
        p_region, p_city, p_postal_code, p_description, p_status, p_last_event_id, p_last_occurred_at
    )
    ON CONFLICT (environment, address_id) DO UPDATE
    SET customer_id = excluded.customer_id,
        country_code = excluded.country_code,
        first_line = excluded.first_line,
        second_line = excluded.second_line,
        region = excluded.region,
        city = excluded.city,
        postal_code = excluded.postal_code,
        description = excluded.description,
        status = excluded.status,
        last_event_id = excluded.last_event_id,
        last_occurred_at = excluded.last_occurred_at,
        updated_at = now()
    WHERE excluded.last_occurred_at > payment_addresses.last_occurred_at
       OR excluded.last_event_id = payment_addresses.last_event_id;
$$;

CREATE OR REPLACE FUNCTION payment_addresses_get(p_environment text, p_address_id text)
RETURNS TABLE (
    environment text,
    address_id text,
    customer_id text,
    country_code text,
    first_line text,
    second_line text,
    region text,
    city text,
    postal_code text,
    description text,
    status text,
    last_event_id text,
    last_occurred_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT a.environment, a.address_id, a.customer_id, a.country_code, a.first_line, a.second_line,
           a.region, a.city, a.postal_code, a.description, a.status,
           a.last_event_id, a.last_occurred_at, a.created_at, a.updated_at
    FROM payment_addresses a
    WHERE a.environment = p_environment AND a.address_id = p_address_id;
$$;
