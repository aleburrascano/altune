BEGIN READ ONLY;

WITH declared(event_type, field) AS (VALUES
    ('results_shown', 'results'),
    ('results_shown', 'session_id'),
    ('results_shown', 'correlation_id'),
    ('result_clicked', 'kind'),
    ('result_clicked', 'confidence'),
    ('result_clicked', 'provider'),
    ('result_clicked', 'external_id'),
    ('result_clicked', 'result_signature'),
    ('result_clicked', 'position'),
    ('result_clicked', 'session_id'),
    ('result_clicked', 'correlation_id'),
    ('play', 'source_kind'),
    ('play', 'track_id'),
    ('play', 'surface'),
    ('play', 'result_signature'),
    ('play', 'dwell_ms'),
    ('play', 'session_id'),
    ('play', 'correlation_id'),
    ('skip', 'source_kind'),
    ('skip', 'track_id'),
    ('skip', 'surface'),
    ('skip', 'result_signature'),
    ('skip', 'dwell_ms'),
    ('skip', 'session_id'),
    ('skip', 'correlation_id'),
    ('completed', 'source_kind'),
    ('completed', 'track_id'),
    ('completed', 'surface'),
    ('completed', 'result_signature'),
    ('completed', 'dwell_ms'),
    ('completed', 'session_id'),
    ('completed', 'correlation_id'),
    ('library_add', 'provider'),
    ('library_add', 'external_id'),
    ('library_add', 'result_signature'),
    ('library_add', 'year'),
    ('library_add', 'session_id'),
    ('library_add', 'correlation_id'),
    ('wrong_album', 'kind'),
    ('wrong_album', 'provider'),
    ('wrong_album', 'external_id'),
    ('wrong_album', 'result_signature'),
    ('wrong_album', 'session_id'),
    ('wrong_album', 'correlation_id'),
    ('search_failed', 'source'),
    ('search_failed', 'status'),
    ('search_failed', 'session_id'),
    ('search_failed', 'correlation_id'),
    ('search_degraded', 'result_count'),
    ('search_degraded', 'degraded_providers'),
    ('search_degraded', 'session_id'),
    ('search_degraded', 'correlation_id'),
    ('client_error', 'source'),
    ('client_error', 'message'),
    ('client_error', 'stack'),
    ('client_error', 'app_version'),
    ('client_error', 'suppressed_repeats'),
    ('client_error', 'session_id'),
    ('client_error', 'correlation_id'),
    ('failure_shown', 'session_id'),
    ('failure_shown', 'correlation_id'),
    ('screen_view', 'route'),
    ('screen_view', 'screen'),
    ('screen_view', 'session_id'),
    ('screen_view', 'correlation_id'),
    ('play_start', 'outcome'),
    ('play_start', 'route'),
    ('play_start', 'start_ms'),
    ('play_start', 'urls_ms'),
    ('play_start', 'ready_ms'),
    ('play_start', 'progress_ms'),
    ('play_start', 'acquire_ms'),
    ('play_start', 'since_launch_ms'),
    ('play_start', 'prefetched'),
    ('play_start', 'local'),
    ('play_start', 'cache_hit'),
    ('play_start', 'url_prefetched'),
    ('play_start', 'acquired'),
    ('play_start', 'first_play_since_launch'),
    ('play_start', 'session_restoring'),
    ('play_start', 'setup_needed'),
    ('play_start', 'session_id'),
    ('play_start', 'correlation_id')
),
stored AS (
    SELECT 'client_events' AS store, event_type, payload
    FROM client_events
    WHERE occurred_at >= now() - make_interval(days => current_setting('undeclared.days')::int)
    UNION ALL
    SELECT 'search_events', event_type, payload
    FROM search_events
    WHERE occurred_at >= now() - make_interval(days => current_setting('undeclared.days')::int)
),
counted AS (
    SELECT s.store, s.event_type, k.field, count(*) AS n
    FROM stored s
    CROSS JOIN LATERAL jsonb_object_keys(CASE WHEN jsonb_typeof(s.payload) = 'object' THEN s.payload ELSE '{}'::jsonb END) AS k(field)
    WHERE s.event_type IN (SELECT event_type FROM declared)
      AND NOT EXISTS (SELECT 1 FROM declared d WHERE d.event_type = s.event_type AND d.field = k.field)
    GROUP BY s.store, s.event_type, k.field
)
SELECT concat_ws(E'\t', store, event_type, field, n)
FROM counted
ORDER BY n DESC, event_type, field;

COMMIT;
