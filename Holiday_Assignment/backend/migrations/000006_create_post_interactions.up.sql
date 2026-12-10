-- Table: public.post_interactions

-- DROP TABLE IF EXISTS public.post_interactions;

CREATE TABLE post_interactions (
    post_id         uuid        NOT NULL REFERENCES posts (id),
    user_id         uuid        NOT NULL REFERENCES users (id),
    vote            smallint    NOT NULL DEFAULT 0,
    last_interacted timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (post_id, user_id),
    CONSTRAINT post_interactions_vote_check CHECK (vote IN (-1, 0, 1))
);

CREATE INDEX post_interactions_user_id_last_interacted_idx
    ON post_interactions (user_id, last_interacted DESC);