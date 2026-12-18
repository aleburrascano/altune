SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '10min';

ALTER TABLE download_jobs VALIDATE CONSTRAINT download_jobs_attempts_check;
ALTER TABLE download_jobs VALIDATE CONSTRAINT download_jobs_run_attempts_check;
