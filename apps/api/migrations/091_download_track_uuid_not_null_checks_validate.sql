SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '10min';

ALTER TABLE download_outcomes VALIDATE CONSTRAINT download_outcomes_track_uuid_not_null;
ALTER TABLE download_rejections VALIDATE CONSTRAINT download_rejections_track_uuid_not_null;
