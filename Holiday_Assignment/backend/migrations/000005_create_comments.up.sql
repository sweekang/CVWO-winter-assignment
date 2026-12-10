-- Table: public.comments

-- DROP TABLE IF EXISTS public.comments;

CREATE TABLE comments (
    id                uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id           uuid        NOT NULL REFERENCES posts (id),
    created_by        uuid        NOT NULL REFERENCES users (id),
    parent_comment_id uuid,
    content           text        NOT NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz,
    deleted_at        timestamptz,
    deleted_by        uuid        REFERENCES users (id),
    CONSTRAINT comments_content_check
        CHECK (char_length(btrim(content)) BETWEEN 1 AND 5000),
    CONSTRAINT comments_deleted_check
        CHECK ((deleted_at IS NULL) = (deleted_by IS NULL)),
    -- Target for the composite foreign key below.
    CONSTRAINT comments_id_post_id_key UNIQUE (id, post_id),
    -- A reply's parent must be on the SAME post (ignored when parent is NULL).
    CONSTRAINT comments_parent_comment_id_post_id_fkey
        FOREIGN KEY (parent_comment_id, post_id) REFERENCES comments (id, post_id)
);

CREATE INDEX comments_post_id_created_at_idx ON comments (post_id, created_at);