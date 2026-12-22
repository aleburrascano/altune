SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '10min';

ALTER TABLE download_jobs VALIDATE CONSTRAINT download_jobs_fault_streak_check;
