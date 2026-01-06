-- name: GetUserById :one
SELECT *
FROM users
WHERE id = $1;

-- name: GetUsers :many
SELECT
    id,
    username,
    email,
    favorite_color
FROM users
LIMIT $1 OFFSET $2;
