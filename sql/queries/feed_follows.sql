-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
        INSERT INTO feed_folows (id, created_at, updated_at,feed_id,user_id)
        VALUES (
            gen_random_uuid(),
            Now(),
            Now(),
            $1,
            $2
            
        )
        RETURNING *
)
SELECT
    i.*,
    f.name AS feed_name,
    u.name AS user_name
FROM inserted_feed_follow i 
INNER JOIN feeds f on f.id = i.feed_id
INNER JOIN users u on u.id = i.user_id;

-- name: GetFeedFollowsForUser :many
SELECT f.name,u.name FROM feed_folows i
INNER JOIN feeds f on f.id = i.feed_id
INNER JOIN users u on u.id = i.user_id
where i.user_id=$1;

-- name: UnfollowFeed :exec
Delete from feed_folows where feed_id=$1 and user_id=$2;