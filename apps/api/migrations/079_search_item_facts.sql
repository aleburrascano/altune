SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

CREATE TABLE IF NOT EXISTS search_item_facts (
    provider     TEXT        NOT NULL,
    external_id  TEXT        NOT NULL,
    item_kind    TEXT        NOT NULL CHECK (item_kind IN ('track', 'album')),
    scheme       TEXT        NOT NULL CHECK (scheme IN ('isrc', 'upc')),
    value        TEXT        NOT NULL,
    origin       TEXT        NOT NULL CHECK (origin IN ('listing', 'detail')),
    first_seen   TIMESTAMPTZ NOT NULL,
    last_seen    TIMESTAMPTZ NOT NULL,
    retracted_at TIMESTAMPTZ,
    PRIMARY KEY (provider, external_id, item_kind, scheme, value)
);

CREATE INDEX IF NOT EXISTS idx_search_item_facts_value
    ON search_item_facts (scheme, value)
    WHERE retracted_at IS NULL;

ALTER TABLE search_item_facts ENABLE ROW LEVEL SECURITY;
