SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

ALTER TABLE search_favorites ADD COLUMN IF NOT EXISTS provider TEXT;
ALTER TABLE search_favorites ADD COLUMN IF NOT EXISTS external_id TEXT;
