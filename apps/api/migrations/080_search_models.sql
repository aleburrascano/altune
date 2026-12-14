SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

CREATE TABLE IF NOT EXISTS search_models (
    id                 BIGINT      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind               TEXT        NOT NULL CHECK (kind IN ('sameitem', 'votes')),
    document           JSONB       NOT NULL CHECK (jsonb_typeof(document) = 'object'),
    training_data_hash TEXT        NOT NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by         TEXT        NOT NULL CHECK (created_by <> ''),
    reason             TEXT        NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS search_model_live (
    kind     TEXT        PRIMARY KEY CHECK (kind IN ('sameitem', 'votes')),
    model_id BIGINT      NOT NULL REFERENCES search_models (id),
    moved_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    reason   TEXT        NOT NULL,
    pinned   BOOLEAN     NOT NULL DEFAULT false
);

CREATE TABLE IF NOT EXISTS search_training_records (
    search_id  UUID        NOT NULL,
    label      TEXT        NOT NULL CHECK (label IN ('tap', 'refusal')),
    signature  TEXT        NOT NULL CHECK (signature <> ''),
    kind       TEXT        NOT NULL DEFAULT '',
    position   BIGINT      NOT NULL DEFAULT 0,
    tapped_at  TIMESTAMPTZ NOT NULL,
    query_group TEXT       NOT NULL CHECK (query_group <> ''),
    providers  JSONB       NOT NULL CHECK (jsonb_typeof(providers) = 'object'),
    relevance  JSONB       NOT NULL CHECK (jsonb_typeof(relevance) = 'object'),
    facts      JSONB       NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(facts) = 'object'),
    captured_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (search_id, signature, label)
);

CREATE INDEX IF NOT EXISTS search_training_records_tapped_at_idx ON search_training_records (tapped_at);

CREATE TABLE IF NOT EXISTS search_training_pages (
    seed        TEXT        PRIMARY KEY CHECK (seed <> ''),
    tapped_at   TIMESTAMPTZ NOT NULL,
    partial     BOOLEAN     NOT NULL DEFAULT false,
    listings    JSONB       NOT NULL CHECK (jsonb_typeof(listings) = 'array'),
    facts       JSONB       NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(facts) = 'object'),
    captured_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE search_models ENABLE ROW LEVEL SECURITY;
ALTER TABLE search_model_live ENABLE ROW LEVEL SECURITY;
ALTER TABLE search_training_records ENABLE ROW LEVEL SECURITY;
ALTER TABLE search_training_pages ENABLE ROW LEVEL SECURITY;
