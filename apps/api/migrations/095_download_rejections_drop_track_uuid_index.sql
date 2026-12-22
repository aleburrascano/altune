-- migrate:no-transaction
SET lock_timeout = '5s';
SET statement_timeout = '10min';

DROP INDEX CONCURRENTLY IF EXISTS idx_download_rejections_track_uuid;
