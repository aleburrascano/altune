SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

ALTER TABLE search_models ADD COLUMN IF NOT EXISTS reason TEXT NOT NULL DEFAULT '';
