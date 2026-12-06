SET LOCAL lock_timeout = '5s';

UPDATE search_events SET event_type = 'search_detail_health' WHERE event_type = 'detail_health';
UPDATE search_events SET event_type = 'download_ui' WHERE event_type = 'acquisition_ui';
UPDATE client_events SET event_type = 'search_detail_health' WHERE event_type = 'detail_health';
UPDATE client_events SET event_type = 'download_ui' WHERE event_type = 'acquisition_ui';

UPDATE search_events
SET payload = jsonb_set(payload, '{action}', to_jsonb(
    CASE
        WHEN payload->>'action' LIKE 'detail.%' THEN 'search.detail.' || substr(payload->>'action', 8)
        WHEN payload->>'action' LIKE 'discover.%' THEN 'search.' || substr(payload->>'action', 10)
        WHEN payload->>'action' LIKE 'acquisition.%' THEN 'download.' || substr(payload->>'action', 13)
        ELSE 'library.playlists.' || substr(payload->>'action', 11)
    END))
WHERE event_type = 'user_action'
  AND jsonb_typeof(payload->'action') = 'string'
  AND payload->>'action' ~ '^(detail|discover|acquisition|playlists)\.';

UPDATE client_events
SET payload = jsonb_set(payload, '{action}', to_jsonb(
    CASE
        WHEN payload->>'action' LIKE 'detail.%' THEN 'search.detail.' || substr(payload->>'action', 8)
        WHEN payload->>'action' LIKE 'discover.%' THEN 'search.' || substr(payload->>'action', 10)
        WHEN payload->>'action' LIKE 'acquisition.%' THEN 'download.' || substr(payload->>'action', 13)
        ELSE 'library.playlists.' || substr(payload->>'action', 11)
    END))
WHERE event_type = 'user_action'
  AND jsonb_typeof(payload->'action') = 'string'
  AND payload->>'action' ~ '^(detail|discover|acquisition|playlists)\.';
