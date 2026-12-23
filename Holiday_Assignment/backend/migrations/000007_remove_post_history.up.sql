DROP INDEX post_interactions_user_id_last_interacted_idx;

ALTER TABLE post_interactions DROP COLUMN last_interacted;
