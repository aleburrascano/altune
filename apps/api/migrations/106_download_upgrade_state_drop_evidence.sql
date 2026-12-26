SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

-- squawk-ignore ban-drop-column
ALTER TABLE download_upgrade_state DROP COLUMN IF EXISTS evidence;
