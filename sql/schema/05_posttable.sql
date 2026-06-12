-- +goose Up

CREATE TABLE post (
    id UUID PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    title text NOT NULL,
    url text NOT NULL ,
    description text,
    published_at TIMESTAMP NOT NULL,
    feeds_ID UUID NOT NULL,

    CONSTRAINT feeds_id_title
    UNIQUE (title, feeds_ID),



    CONSTRAINT fk_feeds_id
    FOREIGN KEY (feeds_id)
    REFERENCES feeds(id)
    ON DELETE CASCADE
);


-- +goose Down
DROP TABLE post;