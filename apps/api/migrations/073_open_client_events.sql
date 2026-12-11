SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

CREATE TABLE IF NOT EXISTS open_client_events (
    id                 UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    event_type         TEXT        NOT NULL CHECK (char_length(event_type) BETWEEN 1 AND 64),
    event_id           UUID        NOT NULL UNIQUE,
    correlation_id     TEXT        CHECK (correlation_id IS NULL OR char_length(correlation_id) = 36),
    client_occurred_at TIMESTAMPTZ,
    payload            JSONB       NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(payload) = 'object'),
    occurred_at        TIMESTAMPTZ NOT NULL,
    platform           TEXT        NOT NULL CHECK (platform IN ('web', 'ios')),
    app_version        TEXT        NOT NULL CHECK (char_length(app_version) BETWEEN 1 AND 32)
);

CREATE INDEX IF NOT EXISTS idx_open_client_events_type_time
    ON open_client_events (event_type, occurred_at DESC);

CREATE INDEX IF NOT EXISTS idx_open_client_events_correlation
    ON open_client_events (correlation_id)
    WHERE correlation_id IS NOT NULL;

ALTER TABLE open_client_events ENABLE ROW LEVEL SECURITY;
