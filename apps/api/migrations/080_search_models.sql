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
    reason   TEXT        NOT NULL
);

ALTER TABLE search_models ENABLE ROW LEVEL SECURITY;
ALTER TABLE search_model_live ENABLE ROW LEVEL SECURITY;
