-- name: CreatePaymentEvent :one
SELECT payment_events_create(
    sqlc.arg(event_id),
    sqlc.arg(environment),
    sqlc.arg(event_type),
    sqlc.arg(occurred_at),
    NULLIF(sqlc.arg(notification_id)::text, ''),
    NULLIF(sqlc.arg(source)::text, ''),
    sqlc.arg(status),
    NULLIF(sqlc.arg(user_id)::uuid, '00000000-0000-0000-0000-000000000000'::uuid),
    NULLIF(sqlc.arg(customer_id)::text, ''),
    NULLIF(sqlc.arg(subscription_id)::text, ''),
    NULLIF(sqlc.arg(transaction_id)::text, ''),
    sqlc.arg(payload)
);

-- name: GetPaymentEvent :one
SELECT e.event_id::text AS event_id,
       e.environment::text AS environment,
       e.event_type::text AS event_type,
       e.occurred_at::timestamptz AS occurred_at,
       (coalesce(e.notification_id::text, ''))::text AS notification_id,
       e.source::text AS source,
       (coalesce(e.user_id::uuid, '00000000-0000-0000-0000-000000000000'::uuid))::uuid AS user_id,
       (coalesce(e.customer_id::text, ''))::text AS customer_id,
       (coalesce(e.subscription_id::text, ''))::text AS subscription_id,
       (coalesce(e.transaction_id::text, ''))::text AS transaction_id,
       e.payload::jsonb AS payload,
       e.status::text AS status,
       e.attempts::integer AS attempts,
       e.next_attempt_at::timestamptz AS next_attempt_at,
       e.claimed_at::timestamptz AS claimed_at,
       (coalesce(e.last_error::text, ''))::text AS last_error,
       e.applied_at::timestamptz AS applied_at,
       e.created_at::timestamptz AS created_at,
       e.updated_at::timestamptz AS updated_at
FROM payment_events_get(sqlc.arg(event_id)) AS e;

-- name: ClaimPaymentEvents :many
SELECT e.event_id::text AS event_id,
       e.environment::text AS environment,
       e.event_type::text AS event_type,
       e.occurred_at::timestamptz AS occurred_at,
       (coalesce(e.notification_id::text, ''))::text AS notification_id,
       e.source::text AS source,
       (coalesce(e.user_id::uuid, '00000000-0000-0000-0000-000000000000'::uuid))::uuid AS user_id,
       (coalesce(e.customer_id::text, ''))::text AS customer_id,
       (coalesce(e.subscription_id::text, ''))::text AS subscription_id,
       (coalesce(e.transaction_id::text, ''))::text AS transaction_id,
       e.payload::jsonb AS payload,
       e.status::text AS status,
       e.attempts::integer AS attempts,
       e.next_attempt_at::timestamptz AS next_attempt_at,
       e.claimed_at::timestamptz AS claimed_at,
       (coalesce(e.last_error::text, ''))::text AS last_error,
       e.applied_at::timestamptz AS applied_at,
       e.created_at::timestamptz AS created_at,
       e.updated_at::timestamptz AS updated_at
FROM payment_events_claim(sqlc.arg(batch_limit), sqlc.arg(lease)) AS e;

-- name: MarkPaymentEventApplied :exec
SELECT payment_events_mark_applied(sqlc.arg(event_id), sqlc.arg(applied_at));

-- name: MarkPaymentEventFailed :exec
SELECT payment_events_mark_failed(sqlc.arg(event_id), sqlc.arg(failure), sqlc.arg(next_attempt_at));

-- name: SetPaymentEventStatus :exec
SELECT payment_events_set_status(sqlc.arg(event_id), sqlc.arg(event_status), sqlc.arg(reason));

-- name: ReleasePaymentEvent :exec
SELECT payment_events_release(sqlc.arg(event_id));

-- name: CleanupPaymentEvents :one
SELECT payment_events_cleanup(sqlc.arg(older_than), sqlc.arg(batch_limit));
