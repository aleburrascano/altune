SET LOCAL lock_timeout = '5s';

DROP VIEW IF EXISTS acquisition_cooldowns;
DROP VIEW IF EXISTS acquisition_outcomes;
DROP VIEW IF EXISTS acquisition_rejections;
DROP VIEW IF EXISTS acquisition_jobs;
DROP VIEW IF EXISTS acquisition_upgrade_state;
DROP VIEW IF EXISTS discovery_events;
DROP VIEW IF EXISTS discovery_favorites;
DROP VIEW IF EXISTS discovery_search_history;
DROP VIEW IF EXISTS discovery_search_history_cleared;
