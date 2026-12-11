SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

ALTER TABLE client_events
    ADD COLUMN IF NOT EXISTS synced_from_prod BOOLEAN NOT NULL DEFAULT false;

ALTER TABLE search_events
    ADD COLUMN IF NOT EXISTS platform         TEXT,
    ADD COLUMN IF NOT EXISTS app_version      TEXT,
    ADD COLUMN IF NOT EXISTS synced_from_prod BOOLEAN NOT NULL DEFAULT false;
