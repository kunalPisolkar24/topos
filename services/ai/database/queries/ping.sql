-- name: Ping :one
SELECT p.ok::boolean AS ok FROM db_ping() AS p;
