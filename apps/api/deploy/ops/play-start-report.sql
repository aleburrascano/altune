BEGIN READ ONLY;

WITH plays AS (
    SELECT
        coalesce(platform, 'unknown') AS platform,
        coalesce(app_version, 'unknown') AS app_version,
        CASE WHEN payload->>'acquired' = 'true' THEN 'acquired' ELSE 'cached' END AS acquisition,
        CASE
            WHEN payload->>'prefetched' = 'true' THEN 'prefetched'
            WHEN payload->>'local' = 'true' THEN 'local'
            ELSE 'cold'
        END AS start_kind,
        CASE WHEN payload->>'first_play_since_launch' = 'true' THEN 'first_play' ELSE 'warm' END AS launch,
        coalesce(nullif(left(regexp_replace(payload->>'route', '[^A-Za-z0-9_.-]', '', 'g'), 32), ''), 'unknown') AS route,
        CASE WHEN jsonb_typeof(payload->'start_ms') = 'number' THEN (payload->>'start_ms')::numeric END AS start_ms,
        CASE WHEN jsonb_typeof(payload->'urls_ms') = 'number' THEN (payload->>'urls_ms')::numeric END AS urls_ms,
        CASE WHEN jsonb_typeof(payload->'ready_ms') = 'number' THEN (payload->>'ready_ms')::numeric END AS ready_ms,
        CASE WHEN jsonb_typeof(payload->'progress_ms') = 'number' THEN (payload->>'progress_ms')::numeric END AS progress_ms,
        CASE WHEN jsonb_typeof(payload->'acquire_ms') = 'number' THEN (payload->>'acquire_ms')::numeric END AS acquire_ms
    FROM client_events
    WHERE event_type = 'play_start'
      AND occurred_at >= now() - make_interval(days => current_setting('play_report.days')::int)
      AND payload->>'outcome' = 'playing'
),
steps AS (
    SELECT p.platform, p.app_version, p.acquisition, p.start_kind, p.launch, p.route, s.step_order, s.step, s.ms
    FROM plays p
    CROSS JOIN LATERAL (VALUES
        (1, 'tap_to_audible', p.start_ms),
        (2, 'tap_to_urls', p.urls_ms),
        (3, 'urls_to_ready', p.ready_ms - coalesce(p.urls_ms, 0)),
        (4, 'ready_to_audible', p.start_ms - p.ready_ms),
        (5, 'audible_to_progress', p.progress_ms),
        (6, 'acquire', p.acquire_ms)
    ) AS s(step_order, step, ms)
    WHERE s.ms IS NOT NULL AND s.ms >= 0
),
grouped AS (
    SELECT 'version' AS view, platform, app_version AS split_a, '-' AS split_b, step_order, step, ms FROM steps
    UNION ALL
    SELECT 'path', platform, acquisition, start_kind, step_order, step, ms FROM steps
    UNION ALL
    SELECT 'launch', platform, launch, '-', step_order, step, ms FROM steps
    UNION ALL
    SELECT 'route', platform, route, '-', step_order, step, ms FROM steps
)
SELECT concat_ws(E'\t',
    view, platform, split_a, split_b, step, count(*),
    round(percentile_cont(0.5) WITHIN GROUP (ORDER BY ms))::bigint,
    round(percentile_cont(0.9) WITHIN GROUP (ORDER BY ms))::bigint,
    round(percentile_cont(0.99) WITHIN GROUP (ORDER BY ms))::bigint)
FROM grouped
GROUP BY view, platform, split_a, split_b, step_order, step
ORDER BY view, platform, split_a, split_b, step_order;

COMMIT;
