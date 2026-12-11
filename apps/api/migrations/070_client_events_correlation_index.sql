SET lock_timeout = '5s';
SET statement_timeout = '10min';

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_client_events_user_correlation
    ON client_events (user_id, correlation_id)
    WHERE correlation_id IS NOT NULL;
