SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

DROP TRIGGER IF EXISTS download_upgrade_state_columns_from_evidence ON download_upgrade_state;
-- squawk-ignore ban-drop-function
DROP FUNCTION IF EXISTS download_upgrade_state_columns_from_evidence();
