SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

CREATE TABLE IF NOT EXISTS slo_daily (
    slo          TEXT        NOT NULL CHECK (slo ~ '^[a-z][a-z0-9-]{0,127}$'),
    day          DATE        NOT NULL,
    platform     TEXT        NOT NULL DEFAULT '' CHECK (char_length(platform) <= 32),
    app_version  TEXT        NOT NULL DEFAULT '' CHECK (char_length(app_version) <= 64),
    good         BIGINT      NOT NULL DEFAULT 0 CHECK (good >= 0),
    total        BIGINT      NOT NULL DEFAULT 0 CHECK (total >= good),
    elapsed_hist JSONB       CHECK (elapsed_hist IS NULL OR jsonb_typeof(elapsed_hist) = 'object'),
    PRIMARY KEY (slo, day, platform, app_version)
);

CREATE TABLE IF NOT EXISTS route_outcomes (
    route           TEXT        NOT NULL CHECK (char_length(route) BETWEEN 1 AND 200),
    hour            TIMESTAMPTZ NOT NULL CHECK (hour = date_trunc('hour', hour AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'),
    count_2xx       BIGINT      NOT NULL DEFAULT 0 CHECK (count_2xx >= 0),
    count_4xx       BIGINT      NOT NULL DEFAULT 0 CHECK (count_4xx >= 0),
    count_5xx       BIGINT      NOT NULL DEFAULT 0 CHECK (count_5xx >= 0),
    sum_ms          BIGINT      NOT NULL DEFAULT 0 CHECK (sum_ms >= 0),
    latency_buckets JSONB       NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(latency_buckets) = 'object'),
    reject_reasons  JSONB       NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(reject_reasons) = 'object'),
    PRIMARY KEY (route, hour)
);

ALTER TABLE slo_daily ENABLE ROW LEVEL SECURITY;
ALTER TABLE route_outcomes ENABLE ROW LEVEL SECURITY;
