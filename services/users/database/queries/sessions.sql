-- name: RegisterUser :exec
SELECT register_user(
    sqlc.arg(id),
    sqlc.arg(identity_id),
    sqlc.arg(email),
    sqlc.arg(username),
    sqlc.arg(password_hash),
    sqlc.arg(first_name),
    sqlc.arg(last_name),
    sqlc.arg(name),
    NULLIF(sqlc.arg(avatar_url), ''),
    NULLIF(sqlc.arg(bio), ''),
    NULLIF(sqlc.arg(banner_url), ''),
    sqlc.arg(session_id),
    sqlc.arg(expires_at),
    sqlc.arg(ip_address),
    sqlc.arg(user_agent),
    sqlc.arg(browser),
    sqlc.arg(browser_version),
    sqlc.arg(os),
    sqlc.arg(device_type),
    sqlc.arg(country_code),
    sqlc.arg(city)
);

-- name: RegisterOAuthUser :exec
SELECT register_oauth_user(
    sqlc.arg(id),
    sqlc.arg(identity_id),
    sqlc.arg(email),
    sqlc.arg(username),
    sqlc.arg(email_verified_at),
    sqlc.arg(first_name),
    sqlc.arg(last_name),
    sqlc.arg(name),
    NULLIF(sqlc.arg(avatar_url), ''),
    NULLIF(sqlc.arg(bio), ''),
    NULLIF(sqlc.arg(banner_url), ''),
    sqlc.arg(provider),
    sqlc.arg(provider_account_id),
    sqlc.arg(session_id),
    sqlc.arg(expires_at),
    sqlc.arg(ip_address),
    sqlc.arg(user_agent),
    sqlc.arg(browser),
    sqlc.arg(browser_version),
    sqlc.arg(os),
    sqlc.arg(device_type),
    sqlc.arg(country_code),
    sqlc.arg(city)
);

-- name: CreateSession :exec
SELECT sessions_create(
    sqlc.arg(id),
    sqlc.arg(user_id),
    sqlc.arg(expires_at),
    sqlc.arg(ip_address),
    sqlc.arg(user_agent),
    sqlc.arg(browser),
    sqlc.arg(browser_version),
    sqlc.arg(os),
    sqlc.arg(device_type),
    sqlc.arg(country_code),
    sqlc.arg(city)
);

-- name: GetSessionByID :one
SELECT s.id::uuid AS id,
       s.user_id::uuid AS user_id,
       s.expires_at::timestamptz AS expires_at,
       s.revoked_at::timestamptz AS revoked_at,
       s.created_at::timestamptz AS created_at,
       s.updated_at::timestamptz AS updated_at,
       coalesce(s.ip_address, '0.0.0.0'::inet)::inet AS ip_address,
       s.user_agent::text AS user_agent,
       s.browser::text AS browser,
       s.browser_version::text AS browser_version,
       s.os::text AS os,
       s.device_type::text AS device_type,
       s.country_code::text AS country_code,
       s.city::text AS city,
       s.last_seen_at::timestamptz AS last_seen_at
FROM sessions_get_by_id(sqlc.arg(id)) AS s;

-- name: TouchSession :one
SELECT sessions_touch(
    sqlc.arg(id),
    sqlc.arg(seen_at),
    sqlc.arg(expires_at),
    sqlc.arg(max_age)
);

-- name: ListSessionsForUser :many
SELECT s.id::uuid AS id,
       s.created_at::timestamptz AS created_at,
       s.last_seen_at::timestamptz AS last_seen_at,
       s.expires_at::timestamptz AS expires_at,
       coalesce(s.ip_address, '0.0.0.0'::inet)::inet AS ip_address,
       s.user_agent::text AS user_agent,
       s.browser::text AS browser,
       s.browser_version::text AS browser_version,
       s.os::text AS os,
       s.device_type::text AS device_type,
       s.country_code::text AS country_code,
       s.city::text AS city
FROM sessions_list_for_user(sqlc.arg(user_id), sqlc.arg(current_id)) AS s;

-- name: RevokeSession :exec
SELECT sessions_revoke(sqlc.arg(id), sqlc.arg(user_id));

-- name: RevokeAllSessionsForUser :exec
SELECT sessions_revoke_all_for_user(sqlc.arg(user_id));

-- name: CleanupExpiredSessions :one
SELECT sessions_cleanup_expired(sqlc.arg(batch_limit));
