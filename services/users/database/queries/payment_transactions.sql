-- name: UpsertPaymentTransaction :exec
SELECT payment_transactions_upsert(
    sqlc.arg(environment),
    sqlc.arg(transaction_id),
    NULLIF(sqlc.arg(user_id)::uuid, '00000000-0000-0000-0000-000000000000'::uuid),
    NULLIF(sqlc.arg(subscription_id)::text, ''),
    NULLIF(sqlc.arg(customer_id)::text, ''),
    NULLIF(sqlc.arg(address_id)::text, ''),
    sqlc.arg(status),
    NULLIF(sqlc.arg(origin)::text, ''),
    NULLIF(sqlc.arg(invoice_number)::text, ''),
    sqlc.arg(currency_code),
    sqlc.arg(subtotal_minor),
    sqlc.arg(discount_minor),
    sqlc.arg(tax_minor),
    sqlc.arg(total_minor),
    sqlc.arg(billed_at),
    sqlc.arg(last_event_id),
    sqlc.arg(last_occurred_at)
);

-- name: GetPaymentTransaction :one
SELECT t.environment::text AS environment,
       t.transaction_id::text AS transaction_id,
       (coalesce(t.user_id::uuid, '00000000-0000-0000-0000-000000000000'::uuid))::uuid AS user_id,
       (coalesce(t.subscription_id::text, ''))::text AS subscription_id,
       (coalesce(t.customer_id::text, ''))::text AS customer_id,
       (coalesce(t.address_id::text, ''))::text AS address_id,
       t.status::text AS status,
       (coalesce(t.origin::text, ''))::text AS origin,
       (coalesce(t.invoice_number::text, ''))::text AS invoice_number,
       t.currency_code::text AS currency_code,
       t.subtotal_minor::bigint AS subtotal_minor,
       t.discount_minor::bigint AS discount_minor,
       t.tax_minor::bigint AS tax_minor,
       t.total_minor::bigint AS total_minor,
       t.billed_at::timestamptz AS billed_at,
       (coalesce(t.last_event_id::text, ''))::text AS last_event_id,
       t.last_occurred_at::timestamptz AS last_occurred_at,
       t.created_at::timestamptz AS created_at,
       t.updated_at::timestamptz AS updated_at
FROM payment_transactions_get(sqlc.arg(environment), sqlc.arg(transaction_id)) AS t;

-- name: ListPaymentTransactionsForUser :many
SELECT t.environment::text AS environment,
       t.transaction_id::text AS transaction_id,
       (coalesce(t.user_id::uuid, '00000000-0000-0000-0000-000000000000'::uuid))::uuid AS user_id,
       (coalesce(t.subscription_id::text, ''))::text AS subscription_id,
       (coalesce(t.customer_id::text, ''))::text AS customer_id,
       (coalesce(t.address_id::text, ''))::text AS address_id,
       t.status::text AS status,
       (coalesce(t.origin::text, ''))::text AS origin,
       (coalesce(t.invoice_number::text, ''))::text AS invoice_number,
       t.currency_code::text AS currency_code,
       t.subtotal_minor::bigint AS subtotal_minor,
       t.discount_minor::bigint AS discount_minor,
       t.tax_minor::bigint AS tax_minor,
       t.total_minor::bigint AS total_minor,
       t.billed_at::timestamptz AS billed_at,
       (coalesce(t.last_event_id::text, ''))::text AS last_event_id,
       t.last_occurred_at::timestamptz AS last_occurred_at,
       t.created_at::timestamptz AS created_at,
       t.updated_at::timestamptz AS updated_at
FROM payment_transactions_list(
    sqlc.arg(user_id),
    sqlc.arg(environment),
    sqlc.arg(statuses)::text[],
    sqlc.arg(billed_from),
    sqlc.arg(billed_to),
    sqlc.arg(invoice_contains),
    sqlc.arg(row_offset),
    sqlc.arg(page_limit)
) AS t;

-- name: CountPaymentTransactionsForUser :one
SELECT payment_transactions_count(
    sqlc.arg(user_id),
    sqlc.arg(environment),
    sqlc.arg(statuses)::text[],
    sqlc.arg(billed_from),
    sqlc.arg(billed_to),
    sqlc.arg(invoice_contains)
)::bigint AS total_count;
