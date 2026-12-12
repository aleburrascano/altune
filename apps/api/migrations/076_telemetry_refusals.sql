SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

CREATE TABLE IF NOT EXISTS telemetry_refusals (
    hour     TIMESTAMPTZ NOT NULL CHECK (hour = date_trunc('hour', hour AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'),
    channel  TEXT        NOT NULL CHECK (channel IN ('search_events', 'client_events', 'open_client_events')),
    platform TEXT        NOT NULL CHECK (platform IN ('web', 'ios', 'synthetic', 'other')),
    reason   TEXT        NOT NULL CHECK (reason IN ('invalid', 'unauthorized', 'too_large', 'rate_limited', 'unavailable', 'rejected')),
    count    BIGINT      NOT NULL DEFAULT 0 CHECK (count >= 0),
    PRIMARY KEY (hour, channel, platform, reason)
);

ALTER TABLE telemetry_refusals ENABLE ROW LEVEL SECURITY;
