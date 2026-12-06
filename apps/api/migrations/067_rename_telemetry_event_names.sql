SET LOCAL lock_timeout = '5s';

UPDATE search_events SET event_type = 'search_detail_health' WHERE event_type = 'detail_health';
UPDATE search_events SET event_type = 'download_ui' WHERE event_type = 'acquisition_ui';
UPDATE client_events SET event_type = 'search_detail_health' WHERE event_type = 'detail_health';
UPDATE client_events SET event_type = 'download_ui' WHERE event_type = 'acquisition_ui';

DO $$
DECLARE
    tbl text;
    key text;
BEGIN
    FOREACH tbl IN ARRAY ARRAY['search_events', 'client_events'] LOOP
        FOREACH key IN ARRAY ARRAY['action', 'surface'] LOOP
            EXECUTE format($q$
                UPDATE %1$I
                SET payload = jsonb_set(payload, ARRAY[%2$L], to_jsonb(
                    CASE
                        WHEN payload->>%2$L LIKE 'detail.%%' THEN 'search.detail.' || substr(payload->>%2$L, 8)
                        WHEN payload->>%2$L LIKE 'discover.%%' THEN 'search.' || substr(payload->>%2$L, 10)
                        WHEN payload->>%2$L LIKE 'acquisition.%%' THEN 'download.' || substr(payload->>%2$L, 13)
                        ELSE 'library.playlists.' || substr(payload->>%2$L, 11)
                    END))
                WHERE jsonb_typeof(payload->%2$L) = 'string'
                  AND payload->>%2$L ~ '^(detail|discover|acquisition|playlists)\.'
            $q$, tbl, key);
        END LOOP;
    END LOOP;
END $$;
