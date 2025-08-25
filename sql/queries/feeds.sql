-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name,url,user_id)
VALUES (
    gen_random_uuid(),
    Now(),
    Now(),
    $1,
    $2,
    $3
    
)
RETURNING *;

-- name: GetFeeds :many
SELECT f.id,f.name,f.url,f.user_id,u.id,u.name FROM feeds f
Join users u on f.user_id = u.id;

-- name: GetFeed :one
SELECT * from feeds where url =$1;

-- name: MarkFeedFetched :exec
UPDATE feeds
SET updated_at = NOW(), last_fetched_at = NOW()
WHERE id = $1;

-- name: GetNextFeedToFetch :one
SELECT *
FROM feeds
ORDER BY last_fetched_at ASC NULLS FIRST
LIMIT 1;