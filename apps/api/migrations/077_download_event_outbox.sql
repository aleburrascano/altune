SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

CREATE TABLE IF NOT EXISTS download_event_outbox (
    event_id    UUID        PRIMARY KEY,
    user_id     UUID        NOT NULL,
    track_id    UUID        NOT NULL,
    name        TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 64),
    subject     TEXT        NOT NULL CHECK (char_length(subject) <= 512),
    correlation TEXT        NOT NULL CHECK (char_length(correlation) <= 128),
    fields      JSONB       NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(fields) = 'object'),
    occurred_at TIMESTAMPTZ NOT NULL,
    attempts    BIGINT      NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    retry_at    TIMESTAMPTZ NOT NULL,
    sent_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_download_event_outbox_unsent
    ON download_event_outbox (retry_at, occurred_at)
    WHERE sent_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_download_event_outbox_sent
    ON download_event_outbox (sent_at)
    WHERE sent_at IS NOT NULL;

ALTER TABLE download_event_outbox ENABLE ROW LEVEL SECURITY;
