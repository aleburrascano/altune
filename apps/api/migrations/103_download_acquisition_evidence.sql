SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

CREATE TABLE IF NOT EXISTS download_acquisition_evidence (
    track_id uuid PRIMARY KEY REFERENCES tracks (id) ON DELETE CASCADE,
    verdict text NOT NULL DEFAULT '',
    fingerprint_score double precision NOT NULL DEFAULT 0,
    duration_delta_seconds double precision,
    channel text NOT NULL DEFAULT '',
    qualifiers text [] NOT NULL DEFAULT '{}',
    resolved boolean NOT NULL DEFAULT false,
    source_title text NOT NULL DEFAULT '',
    isrc_source text NOT NULL DEFAULT '',
    source_kind text NOT NULL DEFAULT '',
    pipeline_generation bigint NOT NULL DEFAULT 0 CHECK (pipeline_generation >= 0),
    grade text CHECK (grade IN ('F', 'D', 'C', 'B', 'A', 'A_user', 'best_available')),
    source_format_id text NOT NULL DEFAULT '',
    source_kbps bigint NOT NULL DEFAULT 0 CHECK (source_kbps >= 0),
    completed_at timestamptz,
    user_upload_mismatch boolean NOT NULL DEFAULT false
);

COMMENT ON COLUMN download_acquisition_evidence.duration_delta_seconds IS 'NULL: the length of the source was unknown';
COMMENT ON COLUMN download_acquisition_evidence.grade IS 'NULL: never graded, read as ungraded';
COMMENT ON COLUMN download_acquisition_evidence.completed_at IS 'NULL: completed before the time was stored';
