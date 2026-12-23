-- name: GetUserByID :one
SELECT u.id::uuid AS id,
       u.email::text AS email,
       u.username::text AS username,
       u.name::text AS name,
       u.first_name::text AS first_name,
       u.last_name::text AS last_name,
       coalesce(u.avatar_url, '')::text AS avatar_url,
       coalesce(u.bio, '')::text AS bio,
       coalesce(u.banner_url, '')::text AS banner_url,
       u.email_verified_at::timestamptz AS email_verified_at,
       u.created_at::timestamptz AS created_at,
       u.updated_at::timestamptz AS updated_at
FROM users_get_by_id(sqlc.arg(id)) AS u;

-- name: GetUserByEmail :one
SELECT u.id::uuid AS id,
       u.email::text AS email,
       u.username::text AS username,
       u.name::text AS name,
       u.first_name::text AS first_name,
       u.last_name::text AS last_name,
       coalesce(u.avatar_url, '')::text AS avatar_url,
       coalesce(u.bio, '')::text AS bio,
       coalesce(u.banner_url, '')::text AS banner_url,
       u.email_verified_at::timestamptz AS email_verified_at,
       u.created_at::timestamptz AS created_at,
       u.updated_at::timestamptz AS updated_at
FROM users_get_by_email(sqlc.arg(email)) AS u;

-- name: GetUserByUsername :one
SELECT u.id::uuid AS id,
       u.email::text AS email,
       u.username::text AS username,
       u.name::text AS name,
       u.first_name::text AS first_name,
       u.last_name::text AS last_name,
       coalesce(u.avatar_url, '')::text AS avatar_url,
       coalesce(u.bio, '')::text AS bio,
       coalesce(u.banner_url, '')::text AS banner_url,
       u.email_verified_at::timestamptz AS email_verified_at,
       u.created_at::timestamptz AS created_at,
       u.updated_at::timestamptz AS updated_at
FROM users_get_by_username(sqlc.arg(username)) AS u;

-- name: GetCredentialsByEmail :one
SELECT c.user_id::uuid AS user_id,
       c.password_hash::text AS password_hash
FROM users_get_credentials_by_email(sqlc.arg(email)) AS c;

-- name: UpdateUserProfile :exec
SELECT users_update_profile(
    sqlc.arg(id),
    sqlc.arg(username),
    sqlc.arg(name),
    sqlc.arg(first_name),
    sqlc.arg(last_name),
    sqlc.arg(avatar_url),
    sqlc.arg(bio),
    sqlc.arg(banner_url)
);

-- name: SetEmailVerified :exec
SELECT users_set_email_verified(sqlc.arg(id), sqlc.arg(verified_at));
