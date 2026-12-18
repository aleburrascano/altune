SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

CREATE OR REPLACE VIEW library_track_acquisition WITH (security_invoker = true) AS
SELECT t.id,
       t.user_id,
       t.acquisition_status,
       t.acquisition_started_at,
       t.audio_ref IS NOT NULL AS has_audio,
       COALESCE(t.audio_source_url, '') <> '' AS has_source_url,
       t.acquisition_evidence->>'grade' AS grade,
       t.acquisition_evidence->>'source_format_id' AS source_format_id,
       NULLIF(t.acquisition_evidence->>'source_kbps', '')::int AS source_kbps
FROM tracks t
CROSS JOIN (VALUES (true)) AS read_only (marker);
