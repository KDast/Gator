-- +goose Up
CREATE TABLE feed_follow (
    id UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    feeds_id UUID NOT NULL,
    users_id UUID NOT NULL ,

    CONSTRAINT fk_feeds_id
    FOREIGN KEY (feeds_id)
    REFERENCES feeds(id)
    ON DELETE CASCADE,

    CONSTRAINT fk_users_id
    FOREIGN KEY (users_id)
    REFERENCES users(id)
    ON DELETE CASCADE,

    CONSTRAINT unique_feed_user
        UNIQUE (feeds_id, users_id)
);

-- +goose Down
DROP TABLE feed_follow;