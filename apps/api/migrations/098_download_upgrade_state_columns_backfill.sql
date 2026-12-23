-- migrate:no-transaction
SET lock_timeout = '5s';
SET statement_timeout = '30min';

CREATE OR REPLACE PROCEDURE download_backfill_upgrade_state_columns(batch integer)
LANGUAGE plpgsql AS $$
DECLARE
    done_upto uuid := '00000000-0000-0000-0000-000000000000';
    upto uuid;
BEGIN
    LOOP
        SELECT next_batch.track_id INTO upto
        FROM (
            SELECT track_id FROM download_upgrade_state
            WHERE track_id > done_upto
            ORDER BY track_id
            LIMIT batch
        ) next_batch
        ORDER BY next_batch.track_id DESC
        LIMIT 1;
        EXIT WHEN upto IS NULL;

        UPDATE download_upgrade_state
        SET evidence = evidence
        WHERE track_id > done_upto AND track_id <= upto;

        done_upto := upto;
        upto := NULL;
        COMMIT;
    END LOOP;
END
$$;

CALL download_backfill_upgrade_state_columns(1000);

-- squawk-ignore ban-drop-function
DROP PROCEDURE IF EXISTS download_backfill_upgrade_state_columns(integer);
