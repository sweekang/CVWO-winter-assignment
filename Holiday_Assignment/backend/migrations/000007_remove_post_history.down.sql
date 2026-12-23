-- Removed history cannot be recovered. Restored timestamps start at rollback time.
ALTER TABLE post_interactions
    ADD COLUMN last_interacted timestamptz NOT NULL DEFAULT now();

CREATE INDEX post_interactions_user_id_last_interacted_idx
    ON post_interactions (user_id, last_interacted DESC);
