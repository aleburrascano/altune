CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_client_events_user_correlation
    ON client_events (user_id, correlation_id)
    WHERE correlation_id IS NOT NULL;
