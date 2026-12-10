-- Table: public.topics

-- DROP TABLE IF EXISTS public.topics;

CREATE TABLE topics (
    id          uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    name        varchar(50)  NOT NULL,
    description varchar(500),
    created_by  uuid         NOT NULL REFERENCES users (id),
    created_at  timestamptz  NOT NULL DEFAULT now(),
    updated_at  timestamptz,
    deleted_at  timestamptz,
    deleted_by  uuid         REFERENCES users (id),
    CONSTRAINT topics_name_check
        CHECK (name = btrim(name) AND char_length(name) >= 3),
    CONSTRAINT topics_deleted_check
        CHECK ((deleted_at IS NULL) = (deleted_by IS NULL))
);

-- Permanent, case-insensitive: a deleted topic's name stays reserved.
CREATE UNIQUE INDEX topics_name_lower_key ON topics (lower(name));