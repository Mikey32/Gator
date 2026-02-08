-- name: AddFeed :one
INSERT INTO feeds(id, created_at, updated_at, name, url, user_id)
VALUES(
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: ReturnFeeds :many
SELECT f.name, url, u.name
FROM feeds f JOIN users u 
ON f.user_id = u.id;

-- name: GetFeedId :one
SELECT id
FROM feeds
WHERE url = $1;

-- name: MarkFeedFetched :exec
UPDATE feeds
SET 
updated_at = NOW(),
last_fetched_at = NOW()
WHERE id = $1;

-- name: GetNextFeedToFetch :one
SELECT *
FROM feeds
ORDER BY last_fetched_at desc NULLS FIRST
LIMIT 1;
