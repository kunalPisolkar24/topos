-- name: ConsumeUsage :one
SELECT u.allowed::boolean AS allowed,
       u.usage_day::date AS usage_day,
       u.daily_count::integer AS daily_count,
       u.total_count::bigint AS total_count
FROM usage_consume(
    sqlc.arg(user_id),
    sqlc.arg(day),
    sqlc.arg(daily_limit)
) AS u;

-- name: GetUsage :one
SELECT u.usage_day::date AS usage_day,
       u.daily_count::integer AS daily_count,
       u.total_count::bigint AS total_count,
       u.remaining::integer AS remaining
FROM usage_get(
    sqlc.arg(user_id),
    sqlc.arg(day),
    sqlc.arg(daily_limit)
) AS u;
