-- name: CreateUser :one
INSERT INTO users (
    username,
    email,
    hashed_password,
    favorite_color,
    birthday
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5
)
RETURNING *;

-- name: GetUserById :one
SELECT *
FROM users
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT *
FROM users
WHERE email = $1;

-- name: GetUserByUsername :one
SELECT *
FROM users
WHERE username = $1;

-- name: GetUsers :many
SELECT
    id,
    username,
    email,
    favorite_color
FROM users
LIMIT $1 OFFSET $2;

-- name: GetActiveUserById :one
SELECT *
FROM users
WHERE id = $1 AND is_deleted = false;

-- name: GetActiveUsers :many
SELECT
    id,
    username,
    email,
    favorite_color
FROM users
WHERE is_deleted = false
LIMIT $1 OFFSET $2;

-- name: UpdateUser :one
UPDATE users
SET
    email = $2,
    username = $3,
    hashed_password = $4,
    birthday = $5,
    favorite_color = $6,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: UpdateLastLoggedIn :exec
UPDATE users
SET last_logged_in = now()
WHERE id = $1;

-- name: SoftDeleteUser :one
UPDATE users
SET is_deleted = true
WHERE id = $1
RETURNING *;

-- name: HardDeleteUser :exec
DELETE FROM users
WHERE id = $1;
