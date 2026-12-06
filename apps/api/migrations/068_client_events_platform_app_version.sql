SET LOCAL lock_timeout = '5s';

ALTER TABLE client_events
    ADD COLUMN IF NOT EXISTS platform    TEXT,
    ADD COLUMN IF NOT EXISTS app_version TEXT;
