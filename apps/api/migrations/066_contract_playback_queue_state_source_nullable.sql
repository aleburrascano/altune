SET LOCAL lock_timeout = '5s';

ALTER TABLE playback_queue_state
    ALTER COLUMN source_id DROP NOT NULL,
    ALTER COLUMN source_id DROP DEFAULT;

UPDATE playback_queue_state SET source_id = NULL WHERE source_id = '';

ALTER TABLE playback_queue_state
    ADD CONSTRAINT playback_queue_state_source_id_not_empty
    CHECK (source_id IS NULL OR source_id <> '');
