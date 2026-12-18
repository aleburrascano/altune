SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

ALTER TABLE download_jobs ADD CONSTRAINT download_jobs_attempts_check CHECK (attempts >= 0) NOT VALID;
ALTER TABLE download_jobs ADD CONSTRAINT download_jobs_run_attempts_check CHECK (run_attempts >= 0) NOT VALID;
