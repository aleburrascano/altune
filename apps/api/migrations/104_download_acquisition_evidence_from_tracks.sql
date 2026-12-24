SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

CREATE OR REPLACE FUNCTION download_acquisition_evidence_of(track uuid, stored jsonb)
RETURNS download_acquisition_evidence AS $$
    SELECT track,
        COALESCE(stored->>'verdict', ''),
        COALESCE((stored->>'acoustid_score')::double precision, 0),
        (stored->>'duration_delta_seconds')::double precision,
        COALESCE(stored->>'channel', ''),
        COALESCE(ARRAY(SELECT jsonb_array_elements_text(
            CASE WHEN jsonb_typeof(stored->'qualifiers') = 'null' THEN '[]'::jsonb ELSE stored->'qualifiers' END)), '{}'),
        COALESCE((stored->>'resolved')::boolean, false),
        COALESCE(stored->>'source_title', ''),
        COALESCE(stored->>'isrc_source', ''),
        COALESCE(stored->>'source_kind', ''),
        COALESCE((stored->>'pipeline_generation')::bigint, 0),
        NULLIF(stored->>'grade', ''),
        COALESCE(stored->>'source_format_id', ''),
        COALESCE((stored->>'source_kbps')::bigint, 0),
        (stored->>'completed_at')::timestamptz,
        COALESCE((stored->>'user_upload_mismatch')::boolean, false)
$$ LANGUAGE sql STABLE;

CREATE OR REPLACE FUNCTION tracks_copy_acquisition_evidence() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'UPDATE' AND NEW.acquisition_evidence IS NOT DISTINCT FROM OLD.acquisition_evidence THEN
        RETURN NULL;
    END IF;
    IF NEW.acquisition_evidence IS NULL THEN
        DELETE FROM download_acquisition_evidence WHERE track_id = NEW.id;
        RETURN NULL;
    END IF;
    IF jsonb_typeof(NEW.acquisition_evidence) <> 'object' THEN
        RAISE EXCEPTION 'acquisition evidence of track % is no JSON object', NEW.id USING ERRCODE = 'check_violation';
    END IF;
    INSERT INTO download_acquisition_evidence
    SELECT * FROM download_acquisition_evidence_of(NEW.id, NEW.acquisition_evidence)
    ON CONFLICT (track_id) DO UPDATE SET
        verdict = EXCLUDED.verdict,
        fingerprint_score = EXCLUDED.fingerprint_score,
        duration_delta_seconds = EXCLUDED.duration_delta_seconds,
        channel = EXCLUDED.channel,
        qualifiers = EXCLUDED.qualifiers,
        resolved = EXCLUDED.resolved,
        source_title = EXCLUDED.source_title,
        isrc_source = EXCLUDED.isrc_source,
        source_kind = EXCLUDED.source_kind,
        pipeline_generation = EXCLUDED.pipeline_generation,
        grade = EXCLUDED.grade,
        source_format_id = EXCLUDED.source_format_id,
        source_kbps = EXCLUDED.source_kbps,
        completed_at = EXCLUDED.completed_at,
        user_upload_mismatch = EXCLUDED.user_upload_mismatch;
    RETURN NULL;
END
$$ LANGUAGE plpgsql;

CREATE OR REPLACE TRIGGER tracks_copy_acquisition_evidence
    AFTER INSERT OR UPDATE OF acquisition_evidence ON tracks
    FOR EACH ROW EXECUTE FUNCTION tracks_copy_acquisition_evidence();
