-- migrate:no-transaction
SET lock_timeout = '5s';
SET statement_timeout = '10min';

DROP INDEX CONCURRENTLY IF EXISTS idx_download_outcomes_track_uuid;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_download_outcomes_track_uuid
    ON download_outcomes (track_uuid);

DROP INDEX CONCURRENTLY IF EXISTS idx_download_rejections_track_uuid;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_download_rejections_track_uuid
    ON download_rejections (track_uuid);
