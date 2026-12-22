-- migrate:no-transaction
SET lock_timeout = '5s';
SET statement_timeout = '10min';

DROP INDEX CONCURRENTLY IF EXISTS download_rejections_track_uuid_source_key_key;
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS download_rejections_track_uuid_source_key_key
    ON download_rejections (track_uuid, source_key);
