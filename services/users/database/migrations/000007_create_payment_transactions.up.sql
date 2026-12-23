CREATE TABLE IF NOT EXISTS payment_transactions (
    environment      text NOT NULL CHECK (environment IN ('sandbox', 'production')),
    transaction_id   text NOT NULL,
    user_id          uuid REFERENCES users(id) ON DELETE RESTRICT,
    subscription_id  text,
    customer_id      text,
    address_id       text,
    status           text NOT NULL,
    origin           text,
    invoice_number   text,
    currency_code    text NOT NULL,
    subtotal_minor   bigint NOT NULL,
    discount_minor   bigint NOT NULL,
    tax_minor        bigint NOT NULL,
    total_minor      bigint NOT NULL,
    billed_at        timestamptz,
    last_event_id    text NOT NULL,
    last_occurred_at timestamptz NOT NULL,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (environment, transaction_id)
);

CREATE INDEX IF NOT EXISTS payment_transactions_user_idx
    ON payment_transactions (user_id, billed_at DESC NULLS LAST, transaction_id DESC);

CREATE OR REPLACE FUNCTION payment_transactions_upsert(
    p_environment text,
    p_transaction_id text,
    p_user_id uuid,
    p_subscription_id text,
    p_customer_id text,
    p_address_id text,
    p_status text,
    p_origin text,
    p_invoice_number text,
    p_currency_code text,
    p_subtotal_minor bigint,
    p_discount_minor bigint,
    p_tax_minor bigint,
    p_total_minor bigint,
    p_billed_at timestamptz,
    p_last_event_id text,
    p_last_occurred_at timestamptz
) RETURNS void LANGUAGE sql AS $$
    INSERT INTO payment_transactions (
        environment, transaction_id, user_id, subscription_id, customer_id, address_id,
        status, origin, invoice_number, currency_code, subtotal_minor, discount_minor,
        tax_minor, total_minor, billed_at, last_event_id, last_occurred_at
    )
    VALUES (
        p_environment, p_transaction_id, p_user_id, p_subscription_id, p_customer_id,
        p_address_id, p_status, p_origin, p_invoice_number, p_currency_code,
        p_subtotal_minor, p_discount_minor, p_tax_minor, p_total_minor, p_billed_at,
        p_last_event_id, p_last_occurred_at
    )
    ON CONFLICT (environment, transaction_id) DO UPDATE
    SET user_id = coalesce(payment_transactions.user_id, excluded.user_id),
        subscription_id = excluded.subscription_id,
        customer_id = excluded.customer_id,
        address_id = excluded.address_id,
        status = excluded.status,
        origin = excluded.origin,
        invoice_number = excluded.invoice_number,
        currency_code = excluded.currency_code,
        subtotal_minor = excluded.subtotal_minor,
        discount_minor = excluded.discount_minor,
        tax_minor = excluded.tax_minor,
        total_minor = excluded.total_minor,
        billed_at = excluded.billed_at,
        last_event_id = excluded.last_event_id,
        last_occurred_at = excluded.last_occurred_at,
        updated_at = now()
    WHERE excluded.last_occurred_at > payment_transactions.last_occurred_at
       OR excluded.last_event_id = payment_transactions.last_event_id;
$$;

CREATE OR REPLACE FUNCTION payment_transactions_get(p_environment text, p_transaction_id text)
RETURNS TABLE (
    environment text,
    transaction_id text,
    user_id uuid,
    subscription_id text,
    customer_id text,
    address_id text,
    status text,
    origin text,
    invoice_number text,
    currency_code text,
    subtotal_minor bigint,
    discount_minor bigint,
    tax_minor bigint,
    total_minor bigint,
    billed_at timestamptz,
    last_event_id text,
    last_occurred_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT t.environment, t.transaction_id, t.user_id, t.subscription_id, t.customer_id,
           t.address_id, t.status, t.origin, t.invoice_number, t.currency_code,
           t.subtotal_minor, t.discount_minor, t.tax_minor, t.total_minor, t.billed_at,
           t.last_event_id, t.last_occurred_at, t.created_at, t.updated_at
    FROM payment_transactions t
    WHERE t.environment = p_environment AND t.transaction_id = p_transaction_id;
$$;

CREATE OR REPLACE FUNCTION payment_transactions_list(
    p_user_id uuid,
    p_environment text,
    p_statuses text[],
    p_billed_from timestamptz,
    p_billed_to timestamptz,
    p_invoice_contains text,
    p_offset integer,
    p_limit integer
)
RETURNS TABLE (
    environment text,
    transaction_id text,
    user_id uuid,
    subscription_id text,
    customer_id text,
    address_id text,
    status text,
    origin text,
    invoice_number text,
    currency_code text,
    subtotal_minor bigint,
    discount_minor bigint,
    tax_minor bigint,
    total_minor bigint,
    billed_at timestamptz,
    last_event_id text,
    last_occurred_at timestamptz,
    created_at timestamptz,
    updated_at timestamptz
) LANGUAGE sql AS $$
    SELECT t.environment, t.transaction_id, t.user_id, t.subscription_id, t.customer_id,
           t.address_id, t.status, t.origin, t.invoice_number, t.currency_code,
           t.subtotal_minor, t.discount_minor, t.tax_minor, t.total_minor, t.billed_at,
           t.last_event_id, t.last_occurred_at, t.created_at, t.updated_at
    FROM payment_transactions t
    WHERE t.user_id = p_user_id
      AND (t.origin IS NULL OR t.origin <> 'subscription_payment_method_change')
      AND (p_environment IS NULL OR p_environment = '' OR t.environment = p_environment)
      AND (p_statuses IS NULL OR cardinality(p_statuses) = 0 OR t.status = ANY (p_statuses))
      AND (p_billed_from IS NULL OR t.billed_at >= p_billed_from)
      AND (p_billed_to IS NULL OR t.billed_at < p_billed_to)
      AND (p_invoice_contains IS NULL OR p_invoice_contains = ''
           OR t.invoice_number ILIKE '%' || p_invoice_contains || '%')
    ORDER BY t.billed_at DESC NULLS LAST, t.transaction_id DESC
    LIMIT LEAST(GREATEST(COALESCE(p_limit, 20), 1), 100)
    OFFSET GREATEST(COALESCE(p_offset, 0), 0);
$$;

CREATE OR REPLACE FUNCTION payment_transactions_count(
    p_user_id uuid,
    p_environment text,
    p_statuses text[],
    p_billed_from timestamptz,
    p_billed_to timestamptz,
    p_invoice_contains text
) RETURNS bigint LANGUAGE sql AS $$
    SELECT count(*)::bigint
    FROM payment_transactions t
    WHERE t.user_id = p_user_id
      AND (t.origin IS NULL OR t.origin <> 'subscription_payment_method_change')
      AND (p_environment IS NULL OR p_environment = '' OR t.environment = p_environment)
      AND (p_statuses IS NULL OR cardinality(p_statuses) = 0 OR t.status = ANY (p_statuses))
      AND (p_billed_from IS NULL OR t.billed_at >= p_billed_from)
      AND (p_billed_to IS NULL OR t.billed_at < p_billed_to)
      AND (p_invoice_contains IS NULL OR p_invoice_contains = ''
           OR t.invoice_number ILIKE '%' || p_invoice_contains || '%');
$$;
