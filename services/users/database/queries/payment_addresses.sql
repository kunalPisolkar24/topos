-- name: UpsertPaymentAddress :exec
SELECT payment_addresses_upsert(
    sqlc.arg(environment),
    sqlc.arg(address_id),
    sqlc.arg(customer_id),
    sqlc.arg(country_code),
    NULLIF(sqlc.arg(first_line)::text, ''),
    NULLIF(sqlc.arg(second_line)::text, ''),
    NULLIF(sqlc.arg(region)::text, ''),
    NULLIF(sqlc.arg(city)::text, ''),
    NULLIF(sqlc.arg(postal_code)::text, ''),
    NULLIF(sqlc.arg(description)::text, ''),
    NULLIF(sqlc.arg(status)::text, ''),
    sqlc.arg(last_event_id),
    sqlc.arg(last_occurred_at)
);

-- name: GetPaymentAddress :one
SELECT a.environment::text AS environment,
       a.address_id::text AS address_id,
       a.customer_id::text AS customer_id,
       a.country_code::text AS country_code,
       (coalesce(a.first_line::text, ''))::text AS first_line,
       (coalesce(a.second_line::text, ''))::text AS second_line,
       (coalesce(a.region::text, ''))::text AS region,
       (coalesce(a.city::text, ''))::text AS city,
       (coalesce(a.postal_code::text, ''))::text AS postal_code,
       (coalesce(a.description::text, ''))::text AS description,
       (coalesce(a.status::text, ''))::text AS status,
       (coalesce(a.last_event_id::text, ''))::text AS last_event_id,
       a.last_occurred_at::timestamptz AS last_occurred_at,
       a.created_at::timestamptz AS created_at,
       a.updated_at::timestamptz AS updated_at
FROM payment_addresses_get(sqlc.arg(environment), sqlc.arg(address_id)) AS a;
