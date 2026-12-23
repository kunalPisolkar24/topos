-- name: GetUserByID :one
SELECT u.id::uuid AS id,
       u.email::text AS email,
       u.name::text AS name,
       u.first_name::text AS first_name,
       u.last_name::text AS last_name,
       u.image::text AS image,
       u.email_verified_at::timestamptz AS email_verified_at,
       u.created_at::timestamptz AS created_at,
       u.updated_at::timestamptz AS updated_at
FROM users_get_by_id(sqlc.arg(id)) AS u;

-- name: GetUserByEmail :one
SELECT u.id::uuid AS id,
       u.email::text AS email,
       u.name::text AS name,
       u.first_name::text AS first_name,
       u.last_name::text AS last_name,
       u.image::text AS image,
       u.email_verified_at::timestamptz AS email_verified_at,
       u.created_at::timestamptz AS created_at,
       u.updated_at::timestamptz AS updated_at
FROM users_get_by_email(sqlc.arg(email)) AS u;

-- name: GetCredentialsByEmail :one
SELECT c.user_id::uuid AS user_id,
       c.password_hash::text AS password_hash
FROM users_get_credentials_by_email(sqlc.arg(email)) AS c;

-- name: UpdateUserProfile :exec
SELECT users_update_profile(
    sqlc.arg(id),
    sqlc.arg(name),
    sqlc.arg(first_name),
    sqlc.arg(last_name),
    sqlc.arg(image)
);

-- name: SetEmailVerified :exec
SELECT users_set_email_verified(sqlc.arg(id), sqlc.arg(verified_at));
