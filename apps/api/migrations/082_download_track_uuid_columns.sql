SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

ALTER TABLE download_outcomes ADD COLUMN IF NOT EXISTS track_uuid UUID;
ALTER TABLE download_rejections ADD COLUMN IF NOT EXISTS track_uuid UUID;
