SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

DROP TRIGGER IF EXISTS tracks_copy_acquisition_evidence ON tracks;
-- squawk-ignore ban-drop-function
DROP FUNCTION IF EXISTS tracks_copy_acquisition_evidence();
-- squawk-ignore ban-drop-function
DROP FUNCTION IF EXISTS download_acquisition_evidence_of(uuid, jsonb);
