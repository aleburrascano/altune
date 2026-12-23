-- migrate:no-transaction
SET lock_timeout = '5s';
SET statement_timeout = '30min';

CREATE OR REPLACE PROCEDURE download_backfill_acquisition_evidence(batch integer)
LANGUAGE plpgsql AS $$
DECLARE
    done_upto uuid := '00000000-0000-0000-0000-000000000000';
    upto uuid;
BEGIN
    LOOP
        SELECT next_batch.id INTO upto
        FROM (
            SELECT id FROM tracks
            WHERE id > done_upto
            ORDER BY id
            LIMIT batch
        ) next_batch
        ORDER BY next_batch.id DESC
        LIMIT 1;
        EXIT WHEN upto IS NULL;

        INSERT INTO download_acquisition_evidence
        SELECT copied.*
        FROM tracks t, download_acquisition_evidence_of(t.id, t.acquisition_evidence) copied
        WHERE t.id > done_upto AND t.id <= upto AND t.acquisition_evidence IS NOT NULL
        ON CONFLICT (track_id) DO NOTHING;

        done_upto := upto;
        upto := NULL;
        COMMIT;
    END LOOP;
END
$$;

CALL download_backfill_acquisition_evidence(1000);

-- squawk-ignore ban-drop-function
DROP PROCEDURE IF EXISTS download_backfill_acquisition_evidence(integer);
