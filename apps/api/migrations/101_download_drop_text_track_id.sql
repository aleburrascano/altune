SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

-- squawk-ignore ban-drop-column
ALTER TABLE download_jobs DROP COLUMN IF EXISTS needs_pending;

DROP TRIGGER IF EXISTS download_outcomes_fill_text_track_id ON download_outcomes;
DROP TRIGGER IF EXISTS download_rejections_fill_text_track_id ON download_rejections;
-- squawk-ignore ban-drop-function
DROP FUNCTION IF EXISTS download_fill_text_track_id();

-- squawk-ignore ban-drop-constraint
ALTER TABLE download_rejections DROP CONSTRAINT IF EXISTS download_rejections_pkey;
-- squawk-ignore require-concurrent-index-creation
CREATE UNIQUE INDEX IF NOT EXISTS download_rejections_track_uuid_source_key_key
    ON download_rejections (track_uuid, source_key);
ALTER TABLE download_rejections
    ADD CONSTRAINT download_rejections_pkey PRIMARY KEY USING INDEX download_rejections_track_uuid_source_key_key;

-- squawk-ignore ban-drop-column
ALTER TABLE download_outcomes DROP COLUMN IF EXISTS track_id;
-- squawk-ignore ban-drop-column
ALTER TABLE download_rejections DROP COLUMN IF EXISTS track_id;
