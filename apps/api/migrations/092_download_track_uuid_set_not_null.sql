SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

-- squawk-ignore adding-not-nullable-field
ALTER TABLE download_outcomes ALTER COLUMN track_uuid SET NOT NULL;
-- squawk-ignore ban-drop-constraint
ALTER TABLE download_outcomes DROP CONSTRAINT download_outcomes_track_uuid_not_null;

-- squawk-ignore adding-not-nullable-field
ALTER TABLE download_rejections ALTER COLUMN track_uuid SET NOT NULL;
-- squawk-ignore ban-drop-constraint
ALTER TABLE download_rejections DROP CONSTRAINT download_rejections_track_uuid_not_null;
