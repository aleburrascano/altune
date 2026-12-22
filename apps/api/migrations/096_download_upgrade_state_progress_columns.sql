SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

ALTER TABLE download_upgrade_state
    ADD COLUMN IF NOT EXISTS upgrade_tried_at timestamptz,
    ADD COLUMN IF NOT EXISTS upgrade_tries bigint,
    ADD COLUMN IF NOT EXISTS upgrade_last_outcome text,
    ADD COLUMN IF NOT EXISTS best_available_generation bigint,
    ADD COLUMN IF NOT EXISTS best_available_reason text,
    ADD COLUMN IF NOT EXISTS best_available_at timestamptz,
    ADD COLUMN IF NOT EXISTS in_place_generation bigint,
    ADD COLUMN IF NOT EXISTS in_place_at timestamptz,
    ADD COLUMN IF NOT EXISTS in_place_basis text,
    ADD COLUMN IF NOT EXISTS in_place_bit_error_rate double precision,
    ADD COLUMN IF NOT EXISTS in_place_failures bigint;
