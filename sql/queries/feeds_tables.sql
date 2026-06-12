-- name: CreateFeedTable :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: GetFeeds :many
SELECT *
FROM feeds;

-- name: GetUserName :one
SELECT name
FROM users
WHERE id = (
    SELECT user_id
    FROM feeds
    WHERE user_id = $1
);

-- name: DeleteUserFollow :exec

DELETE FROM feed_follow
WHERE users_id = (
    SELECT id
    FROM users
    WHERE users.name =$1) AND 
    feeds_id = (
        SELECT id
        FROM feeds
        WHERE feeds.url =$2
    );

-- name: GetUserfeedidFromURL :one

    SELECT user_id, id AS feed_id
    FROM feeds
    WHERE url = $1;


-- name: GetFeedFollowsForUser :many

SELECT feed_follow.*,
    feeds.name AS feed_name,
    users.name AS user_name
FROM feed_follow
INNER JOIN feeds
    ON feed_follow.feeds_id = feeds.id
INNER JOIN users
    ON feed_follow.users_id = users.id
WHERE users.name = $1;



-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
INSERT INTO feed_follow (id, created_at, updated_at, feeds_id, users_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5
)
RETURNING *)
SELECT
    inserted_feed_follow.*,
    feeds.name AS feed_name,
    users.name AS user_name
FROM inserted_feed_follow
INNER JOIN feeds
    ON inserted_feed_follow.feeds_id = feeds.id
INNER JOIN users
    ON inserted_feed_follow.users_id = users.id
;

-- name: MarkFeedFetched :exec
UPDATE feeds
SET last_fetched_at = NOW(), updated_at = NOW()
WHERE id = $1;

-- name: GetNextFeedToFetch :one
SELECT *
FROM feeds
ORDER BY last_fetched_at ASC NULLS FIRST
LIMIT 1;


-- name: CreatePost :exec
INSERT INTO post (id, created_at, updated_at, title, url, description, published_at, feeds_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8
)
ON CONFLICT ON CONSTRAINT feeds_id_title DO NOTHING
RETURNING *;

-- name: GetPost :many
SELECT *
FROM post
ORDER BY updated_at DESC
LIMIT $1;

