-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, name)
VALUES (
    $1,
    $2,
    $3,
    $4
)
RETURNING *;

-- name: GetUser :one
SELECT id, created_at, updated_at, name
FROM users where name = $1;

-- name: RemoveUsers :exec
DELETE FROM users;

-- name: ReturnUsers :many
SELECT name
FROM users;