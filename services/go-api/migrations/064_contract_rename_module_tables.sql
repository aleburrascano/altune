SET LOCAL lock_timeout = '5s';

ALTER TABLE acquisition_cooldowns RENAME TO download_cooldowns;
ALTER TABLE acquisition_outcomes RENAME TO download_outcomes;
ALTER TABLE acquisition_rejections RENAME TO download_rejections;
ALTER TABLE acquisition_jobs RENAME TO download_jobs;
ALTER TABLE acquisition_upgrade_state RENAME TO download_upgrade_state;
ALTER TABLE discovery_events RENAME TO search_events;
ALTER TABLE discovery_favorites RENAME TO search_favorites;
ALTER TABLE discovery_search_history RENAME TO search_history;
ALTER TABLE discovery_search_history_cleared RENAME TO search_history_cleared;

ALTER SEQUENCE IF EXISTS acquisition_outcomes_id_seq RENAME TO download_outcomes_id_seq;

ALTER INDEX IF EXISTS idx_acquisition_jobs_available_at RENAME TO idx_download_jobs_available_at;
ALTER INDEX IF EXISTS idx_acquisition_jobs_lease_until RENAME TO idx_download_jobs_lease_until;
ALTER INDEX IF EXISTS idx_acquisition_outcomes_completed_at RENAME TO idx_download_outcomes_completed_at;
ALTER INDEX IF EXISTS idx_acquisition_rejections_rejected_at RENAME TO idx_download_rejections_rejected_at;
ALTER INDEX IF EXISTS idx_discovery_events_search_id RENAME TO idx_search_events_search_id;
ALTER INDEX IF EXISTS idx_discovery_events_type_time RENAME TO idx_search_events_type_time;
ALTER INDEX IF EXISTS idx_discovery_events_user_time RENAME TO idx_search_events_user_time;
ALTER INDEX IF EXISTS idx_discovery_favorites_user_created RENAME TO idx_search_favorites_user_created;
ALTER INDEX IF EXISTS uq_discovery_events_user_event_id RENAME TO uq_search_events_user_event_id;

DO $$
DECLARE
    renamed record;
BEGIN
    FOR renamed IN
        SELECT * FROM (VALUES
            ('download_cooldowns', 'acquisition_cooldowns_pkey', 'download_cooldowns_pkey'),
            ('download_cooldowns', 'acquisition_cooldowns_kind_check', 'download_cooldowns_kind_check'),
            ('download_cooldowns', 'acquisition_cooldowns_track_id_fkey', 'download_cooldowns_track_id_fkey'),
            ('download_jobs', 'acquisition_jobs_pkey', 'download_jobs_pkey'),
            ('download_jobs', 'acquisition_jobs_job_kind_check', 'download_jobs_job_kind_check'),
            ('download_jobs', 'acquisition_jobs_track_id_fkey', 'download_jobs_track_id_fkey'),
            ('download_outcomes', 'acquisition_outcomes_pkey', 'download_outcomes_pkey'),
            ('download_outcomes', 'acquisition_outcomes_elapsed_ms_check', 'download_outcomes_elapsed_ms_check'),
            ('download_outcomes', 'acquisition_outcomes_measured_seconds_check', 'download_outcomes_measured_seconds_check'),
            ('download_outcomes', 'acquisition_outcomes_outcome_check', 'download_outcomes_outcome_check'),
            ('download_outcomes', 'acquisition_outcomes_run_check', 'download_outcomes_run_check'),
            ('download_outcomes', 'acquisition_outcomes_source_kbps_check', 'download_outcomes_source_kbps_check'),
            ('download_outcomes', 'acquisition_outcomes_stored_bytes_check', 'download_outcomes_stored_bytes_check'),
            ('download_outcomes', 'acquisition_outcomes_target_seconds_check', 'download_outcomes_target_seconds_check'),
            ('download_outcomes', 'acquisition_outcomes_track_id_check', 'download_outcomes_track_id_check'),
            ('download_rejections', 'acquisition_rejections_pkey', 'download_rejections_pkey'),
            ('download_rejections', 'acquisition_rejections_source_key_check', 'download_rejections_source_key_check'),
            ('download_rejections', 'acquisition_rejections_track_id_check', 'download_rejections_track_id_check'),
            ('download_upgrade_state', 'acquisition_upgrade_state_pkey', 'download_upgrade_state_pkey'),
            ('download_upgrade_state', 'acquisition_upgrade_state_track_id_fkey', 'download_upgrade_state_track_id_fkey'),
            ('search_events', 'discovery_events_pkey', 'search_events_pkey'),
            ('search_favorites', 'discovery_favorites_pkey', 'search_favorites_pkey'),
            ('search_history', 'discovery_search_history_pkey', 'search_history_pkey'),
            ('search_history_cleared', 'discovery_search_history_cleared_pkey', 'search_history_cleared_pkey')
        ) AS c (table_name, old_name, new_name)
    LOOP
        IF EXISTS (
            SELECT 1 FROM pg_constraint
            WHERE conrelid = to_regclass(quote_ident(renamed.table_name)) AND conname = renamed.old_name
        ) THEN
            EXECUTE format('ALTER TABLE %I RENAME CONSTRAINT %I TO %I',
                renamed.table_name, renamed.old_name, renamed.new_name);
        END IF;
    END LOOP;
END $$;

CREATE VIEW acquisition_cooldowns WITH (security_invoker = true) AS SELECT * FROM download_cooldowns;
CREATE VIEW acquisition_outcomes WITH (security_invoker = true) AS SELECT * FROM download_outcomes;
CREATE VIEW acquisition_rejections WITH (security_invoker = true) AS SELECT * FROM download_rejections;
CREATE VIEW acquisition_jobs WITH (security_invoker = true) AS SELECT * FROM download_jobs;
CREATE VIEW acquisition_upgrade_state WITH (security_invoker = true) AS SELECT * FROM download_upgrade_state;
CREATE VIEW discovery_events WITH (security_invoker = true) AS SELECT * FROM search_events;
CREATE VIEW discovery_favorites WITH (security_invoker = true) AS SELECT * FROM search_favorites;
CREATE VIEW discovery_search_history WITH (security_invoker = true) AS SELECT * FROM search_history;
CREATE VIEW discovery_search_history_cleared WITH (security_invoker = true) AS SELECT * FROM search_history_cleared;

DO $$
DECLARE
    web_role text;
BEGIN
    FOREACH web_role IN ARRAY ARRAY['anon', 'authenticated', 'service_role'] LOOP
        IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = web_role) THEN
            EXECUTE format(
                'REVOKE ALL ON acquisition_cooldowns, acquisition_outcomes, acquisition_rejections, acquisition_jobs, '
                'acquisition_upgrade_state, discovery_events, discovery_favorites, '
                'discovery_search_history, discovery_search_history_cleared FROM %I', web_role);
        END IF;
    END LOOP;
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'altune_app') THEN
        GRANT SELECT, INSERT, UPDATE, DELETE ON
            acquisition_cooldowns, acquisition_outcomes, acquisition_rejections, acquisition_jobs,
            acquisition_upgrade_state, discovery_events, discovery_favorites,
            discovery_search_history, discovery_search_history_cleared
            TO altune_app;
    END IF;
END $$;
