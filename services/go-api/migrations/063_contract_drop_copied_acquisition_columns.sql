SET LOCAL lock_timeout = '5s';

DROP TRIGGER IF EXISTS tracks_mirror_acquisition_job ON tracks;
DROP TRIGGER IF EXISTS acquisition_jobs_mirror_back ON acquisition_jobs;
DROP TRIGGER IF EXISTS acquisition_upgrade_state_mirror_back ON acquisition_upgrade_state;

DROP FUNCTION IF EXISTS mirror_acquisition_job();
DROP FUNCTION IF EXISTS mirror_acquisition_job_back();
DROP FUNCTION IF EXISTS mirror_acquisition_upgrade_state_back();

DROP INDEX IF EXISTS idx_tracks_acquisition_available_at;
DROP INDEX IF EXISTS idx_tracks_acquisition_available_at_scheduled;
DROP INDEX IF EXISTS idx_tracks_user_acquisition_lease_until;

ALTER TABLE tracks
    DROP COLUMN IF EXISTS acquisition_job_kind,
    DROP COLUMN IF EXISTS acquisition_available_at,
    DROP COLUMN IF EXISTS acquisition_lease_until,
    DROP COLUMN IF EXISTS acquisition_attempts,
    DROP COLUMN IF EXISTS acquisition_run_attempts,
    DROP COLUMN IF EXISTS acquisition_correlation_id,
    DROP COLUMN IF EXISTS rejected_source_keys;

ALTER TABLE acquisition_jobs DROP COLUMN IF EXISTS started_at;
