-- name: UpsertPaymentMethod :exec
SELECT payment_methods_upsert(
    sqlc.arg(environment),
    sqlc.arg(payment_method_id),
    sqlc.arg(customer_id),
    NULLIF(sqlc.arg(address_id)::text, ''),
    sqlc.arg(type),
    NULLIF(sqlc.arg(brand)::text, ''),
    NULLIF(sqlc.arg(last4)::text, ''),
    NULLIF(sqlc.arg(expiry_month)::integer, 0),
    NULLIF(sqlc.arg(expiry_year)::integer, 0),
    NULLIF(sqlc.arg(paypal_email)::text, ''),
    NULLIF(sqlc.arg(origin)::text, ''),
    sqlc.arg(status),
    sqlc.arg(saved_at),
    sqlc.arg(last_event_id),
    sqlc.arg(last_occurred_at)
);

-- name: GetPaymentMethod :one
SELECT m.environment::text AS environment,
       m.payment_method_id::text AS payment_method_id,
       m.customer_id::text AS customer_id,
       (coalesce(m.address_id::text, ''))::text AS address_id,
       m.type::text AS type,
       (coalesce(m.brand::text, ''))::text AS brand,
       (coalesce(m.last4::text, ''))::text AS last4,
       (coalesce(m.expiry_month::integer, 0))::integer AS expiry_month,
       (coalesce(m.expiry_year::integer, 0))::integer AS expiry_year,
       (coalesce(m.paypal_email::text, ''))::text AS paypal_email,
       (coalesce(m.origin::text, ''))::text AS origin,
       m.status::text AS status,
       m.saved_at::timestamptz AS saved_at,
       (coalesce(m.last_event_id::text, ''))::text AS last_event_id,
       m.last_occurred_at::timestamptz AS last_occurred_at,
       m.created_at::timestamptz AS created_at,
       m.updated_at::timestamptz AS updated_at
FROM payment_methods_get(sqlc.arg(environment), sqlc.arg(payment_method_id)) AS m;

-- name: ListPaymentMethodsForUser :many
SELECT m.environment::text AS environment,
       m.payment_method_id::text AS payment_method_id,
       m.customer_id::text AS customer_id,
       (coalesce(m.address_id::text, ''))::text AS address_id,
       m.type::text AS type,
       (coalesce(m.brand::text, ''))::text AS brand,
       (coalesce(m.last4::text, ''))::text AS last4,
       (coalesce(m.expiry_month::integer, 0))::integer AS expiry_month,
       (coalesce(m.expiry_year::integer, 0))::integer AS expiry_year,
       (coalesce(m.paypal_email::text, ''))::text AS paypal_email,
       (coalesce(m.origin::text, ''))::text AS origin,
       m.status::text AS status,
       m.saved_at::timestamptz AS saved_at,
       (coalesce(m.last_event_id::text, ''))::text AS last_event_id,
       m.last_occurred_at::timestamptz AS last_occurred_at,
       m.created_at::timestamptz AS created_at,
       m.updated_at::timestamptz AS updated_at
FROM payment_methods_for_user(sqlc.arg(user_id), sqlc.arg(environment)) AS m;
