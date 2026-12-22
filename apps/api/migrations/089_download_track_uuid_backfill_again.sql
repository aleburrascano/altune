-- migrate:no-transaction
SET lock_timeout = '5s';
SET statement_timeout = '30min';

CREATE OR REPLACE PROCEDURE download_backfill_outcome_track_uuid(batch integer)
LANGUAGE plpgsql AS $$
DECLARE
    done_upto bigint := 0;
    upto bigint;
BEGIN
    LOOP
        SELECT max(id) INTO upto
        FROM (SELECT id FROM download_outcomes WHERE id > done_upto ORDER BY id LIMIT batch) next_batch;
        EXIT WHEN upto IS NULL;

        UPDATE download_outcomes o
        SET track_uuid = live.track
        FROM (
            SELECT b.id, t.id AS track
            FROM download_outcomes b
            JOIN tracks t ON t.id = CASE WHEN b.track_id ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$' THEN b.track_id::uuid END
            WHERE b.id > done_upto AND b.id <= upto AND b.track_uuid IS NULL
            FOR KEY SHARE OF t
        ) live
        WHERE o.id = live.id;

        DELETE FROM download_outcomes o
        WHERE o.id > done_upto AND o.id <= upto AND o.track_uuid IS NULL
            AND NOT EXISTS (
                SELECT 1 FROM tracks t
                WHERE t.id = CASE WHEN o.track_id ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$' THEN o.track_id::uuid END);

        done_upto := upto;
        COMMIT;
    END LOOP;
END
$$;

CREATE OR REPLACE PROCEDURE download_backfill_rejection_track_uuid(batch integer)
LANGUAGE plpgsql AS $$
DECLARE
    done_track text := '';
    done_key text := '';
    upto_track text;
    upto_key text;
BEGIN
    LOOP
        SELECT last.track_id, last.source_key INTO upto_track, upto_key
        FROM (
            SELECT track_id, source_key FROM download_rejections
            WHERE (track_id, source_key) > (done_track, done_key)
            ORDER BY track_id, source_key
            LIMIT batch
        ) last
        ORDER BY last.track_id DESC, last.source_key DESC
        LIMIT 1;
        EXIT WHEN upto_track IS NULL;

        UPDATE download_rejections r
        SET track_uuid = live.track
        FROM (
            SELECT b.track_id, b.source_key, t.id AS track
            FROM download_rejections b
            JOIN tracks t ON t.id = CASE WHEN b.track_id ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$' THEN b.track_id::uuid END
            WHERE (b.track_id, b.source_key) > (done_track, done_key)
                AND (b.track_id, b.source_key) <= (upto_track, upto_key)
                AND b.track_uuid IS NULL
            FOR KEY SHARE OF t
        ) live
        WHERE r.track_id = live.track_id AND r.source_key = live.source_key;

        DELETE FROM download_rejections r
        WHERE (r.track_id, r.source_key) > (done_track, done_key)
            AND (r.track_id, r.source_key) <= (upto_track, upto_key)
            AND r.track_uuid IS NULL
            AND NOT EXISTS (
                SELECT 1 FROM tracks t
                WHERE t.id = CASE WHEN r.track_id ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$' THEN r.track_id::uuid END);

        done_track := upto_track;
        done_key := upto_key;
        upto_track := NULL;
        COMMIT;
    END LOOP;
END
$$;

CALL download_backfill_outcome_track_uuid(1000);
CALL download_backfill_rejection_track_uuid(1000);

-- squawk-ignore ban-drop-function
DROP PROCEDURE IF EXISTS download_backfill_outcome_track_uuid(integer);
-- squawk-ignore ban-drop-function
DROP PROCEDURE IF EXISTS download_backfill_rejection_track_uuid(integer);
