-- Table: public.users

-- DROP TABLE IF EXISTS public.users;

CREATE TABLE users (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    username      varchar(30) NOT NULL,
    password_hash text        NOT NULL,
    role          integer     NOT NULL DEFAULT 0,   -- 0 = user, 1 = superadmin
    created_at    timestamptz NOT NULL DEFAULT now(),
    deleted_at    timestamptz,
    CONSTRAINT users_username_check CHECK (username ~ '^[a-zA-Z0-9_]{5,30}$'),
    CONSTRAINT users_role_check     CHECK (role IN (0, 1))
);

CREATE UNIQUE INDEX users_username_lower_key ON users (lower(username));