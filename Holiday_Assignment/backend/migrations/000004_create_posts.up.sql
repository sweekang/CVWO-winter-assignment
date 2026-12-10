-- Table: public.posts

-- DROP TABLE IF EXISTS public.posts;

CREATE TABLE posts (
    id          uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    topic_id    uuid         NOT NULL REFERENCES topics (id),
    created_by  uuid         NOT NULL REFERENCES users (id),
    title       varchar(300) NOT NULL,
    content     text         NOT NULL,
    created_at  timestamptz  NOT NULL DEFAULT now(),
    updated_at  timestamptz,
    deleted_at  timestamptz,
    deleted_by  uuid         REFERENCES users (id),
    CONSTRAINT posts_title_check
        CHECK (char_length(btrim(title)) > 0),
    CONSTRAINT posts_content_check
        CHECK (char_length(btrim(content)) BETWEEN 1 AND 10000),
    CONSTRAINT posts_deleted_check
        CHECK ((deleted_at IS NULL) = (deleted_by IS NULL))
);

CREATE INDEX posts_topic_id_created_at_idx ON posts (topic_id, created_at DESC);