-- name: UpsertPaymentCustomer :exec
SELECT payment_customers_upsert(
    sqlc.arg(environment),
    sqlc.arg(customer_id),
    sqlc.arg(user_id),
    NULLIF(sqlc.arg(email)::text, ''),
    NULLIF(sqlc.arg(status)::text, ''),
    sqlc.arg(last_event_id),
    sqlc.arg(last_occurred_at)
);

-- name: GetPaymentCustomer :one
SELECT c.environment::text AS environment,
       c.customer_id::text AS customer_id,
       c.user_id::uuid AS user_id,
       (coalesce(c.email::text, ''))::text AS email,
       (coalesce(c.status::text, ''))::text AS status,
       (coalesce(c.last_event_id::text, ''))::text AS last_event_id,
       c.last_occurred_at::timestamptz AS last_occurred_at,
       c.created_at::timestamptz AS created_at,
       c.updated_at::timestamptz AS updated_at
FROM payment_customers_get(sqlc.arg(environment), sqlc.arg(customer_id)) AS c;
