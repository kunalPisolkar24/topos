-- name: UpsertPaymentSubscription :exec
SELECT payment_subscriptions_upsert(
    sqlc.arg(environment),
    sqlc.arg(subscription_id),
    sqlc.arg(user_id),
    NULLIF(sqlc.arg(customer_id)::text, ''),
    NULLIF(sqlc.arg(address_id)::text, ''),
    sqlc.arg(status),
    NULLIF(sqlc.arg(price_id)::text, ''),
    NULLIF(sqlc.arg(currency_code)::text, ''),
    NULLIF(sqlc.arg(scheduled_action)::text, ''),
    sqlc.arg(scheduled_effective_at),
    sqlc.arg(scheduled_resume_at),
    sqlc.arg(cancel_requested_at),
    sqlc.arg(current_period_start),
    sqlc.arg(current_period_end),
    sqlc.arg(next_billed_at),
    sqlc.arg(canceled_at),
    sqlc.arg(paused_at),
    sqlc.arg(started_at),
    sqlc.arg(last_event_id),
    sqlc.arg(last_occurred_at)
);

-- name: GetPaymentSubscription :one
SELECT s.environment::text AS environment,
       s.subscription_id::text AS subscription_id,
       s.user_id::uuid AS user_id,
       (coalesce(s.customer_id::text, ''))::text AS customer_id,
       (coalesce(s.address_id::text, ''))::text AS address_id,
       s.status::text AS status,
       (coalesce(s.price_id::text, ''))::text AS price_id,
       (coalesce(s.currency_code::text, ''))::text AS currency_code,
       (coalesce(s.scheduled_action::text, ''))::text AS scheduled_action,
       s.scheduled_effective_at::timestamptz AS scheduled_effective_at,
       s.scheduled_resume_at::timestamptz AS scheduled_resume_at,
       s.cancel_requested_at::timestamptz AS cancel_requested_at,
       s.current_period_start::timestamptz AS current_period_start,
       s.current_period_end::timestamptz AS current_period_end,
       s.next_billed_at::timestamptz AS next_billed_at,
       s.canceled_at::timestamptz AS canceled_at,
       s.paused_at::timestamptz AS paused_at,
       s.started_at::timestamptz AS started_at,
       (coalesce(s.last_event_id::text, ''))::text AS last_event_id,
       s.last_occurred_at::timestamptz AS last_occurred_at,
       s.created_at::timestamptz AS created_at,
       s.updated_at::timestamptz AS updated_at
FROM payment_subscriptions_get(sqlc.arg(environment), sqlc.arg(subscription_id)) AS s;

-- name: ListPaymentSubscriptionsForUser :many
SELECT s.environment::text AS environment,
       s.subscription_id::text AS subscription_id,
       s.user_id::uuid AS user_id,
       (coalesce(s.customer_id::text, ''))::text AS customer_id,
       (coalesce(s.address_id::text, ''))::text AS address_id,
       s.status::text AS status,
       (coalesce(s.price_id::text, ''))::text AS price_id,
       (coalesce(s.currency_code::text, ''))::text AS currency_code,
       (coalesce(s.scheduled_action::text, ''))::text AS scheduled_action,
       s.scheduled_effective_at::timestamptz AS scheduled_effective_at,
       s.scheduled_resume_at::timestamptz AS scheduled_resume_at,
       s.cancel_requested_at::timestamptz AS cancel_requested_at,
       s.current_period_start::timestamptz AS current_period_start,
       s.current_period_end::timestamptz AS current_period_end,
       s.next_billed_at::timestamptz AS next_billed_at,
       s.canceled_at::timestamptz AS canceled_at,
       s.paused_at::timestamptz AS paused_at,
       s.started_at::timestamptz AS started_at,
       (coalesce(s.last_event_id::text, ''))::text AS last_event_id,
       s.last_occurred_at::timestamptz AS last_occurred_at,
       s.created_at::timestamptz AS created_at,
       s.updated_at::timestamptz AS updated_at
FROM payment_subscriptions_for_user(sqlc.arg(user_id)) AS s;

-- name: ListDuePaymentSubscriptions :many
SELECT s.environment::text AS environment,
       s.subscription_id::text AS subscription_id,
       s.user_id::uuid AS user_id,
       (coalesce(s.customer_id::text, ''))::text AS customer_id,
       (coalesce(s.address_id::text, ''))::text AS address_id,
       s.status::text AS status,
       (coalesce(s.price_id::text, ''))::text AS price_id,
       (coalesce(s.currency_code::text, ''))::text AS currency_code,
       (coalesce(s.scheduled_action::text, ''))::text AS scheduled_action,
       s.scheduled_effective_at::timestamptz AS scheduled_effective_at,
       s.scheduled_resume_at::timestamptz AS scheduled_resume_at,
       s.cancel_requested_at::timestamptz AS cancel_requested_at,
       s.current_period_start::timestamptz AS current_period_start,
       s.current_period_end::timestamptz AS current_period_end,
       s.next_billed_at::timestamptz AS next_billed_at,
       s.canceled_at::timestamptz AS canceled_at,
       s.paused_at::timestamptz AS paused_at,
       s.started_at::timestamptz AS started_at,
       (coalesce(s.last_event_id::text, ''))::text AS last_event_id,
       s.last_occurred_at::timestamptz AS last_occurred_at,
       s.created_at::timestamptz AS created_at,
       s.updated_at::timestamptz AS updated_at
FROM payment_subscriptions_due(sqlc.arg(environment), sqlc.arg(sweep_time), sqlc.arg(batch_limit)) AS s;

-- name: SweepCancelPaymentSubscription :one
SELECT payment_subscriptions_sweep_cancel(
    sqlc.arg(environment),
    sqlc.arg(subscription_id),
    sqlc.arg(sweep_time)
) AS canceled;
