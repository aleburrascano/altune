SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

ALTER TABLE download_jobs ADD COLUMN IF NOT EXISTS fault_streak bigint NOT NULL DEFAULT 0;
ALTER TABLE download_jobs ADD CONSTRAINT download_jobs_fault_streak_check CHECK (fault_streak >= 0) NOT VALID;
