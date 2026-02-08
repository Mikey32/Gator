-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows(id, created_at, updated_at, user_id, feed_id)
    VALUES (
        $1,
        $2,
        $3,
        $4,
        $5
    )
    RETURNING *
)

SELECT inserted_feed_follow.*,
feeds.name AS feed_name,
users.name AS user_name
FROM inserted_feed_follow
INNER JOIN feeds ON feeds.id = inserted_feed_follow.feed_id
INNER JOIN users ON users.id = inserted_feed_follow.user_id;

-- name: GetFeedFollowsForUser :many
SELECT f.name, u.name
FROM feed_follows ff 
JOIN feeds f on ff.feed_id = f.id 
JOIN users u on u.id = ff.user_id
WHERE u.name = $1;

-- name: RemoveFollow :one
DELETE FROM feed_follows ff 
WHERE ff.feed_id = $1
AND ff.user_id = $2
RETURNING *;

