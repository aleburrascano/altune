SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

CREATE OR REPLACE FUNCTION download_upgrade_state_columns_from_evidence() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'INSERT' AND NEW.evidence = '{}'::jsonb THEN
        RETURN NEW;
    END IF;
    NEW.upgrade_tried_at := (NEW.evidence->>'upgrade_tried_at')::timestamptz;
    NEW.upgrade_tries := (NEW.evidence->>'upgrade_tries')::bigint;
    NEW.upgrade_last_outcome := NEW.evidence->>'upgrade_last_outcome';
    NEW.best_available_generation := (NEW.evidence->>'best_available_generation')::bigint;
    NEW.best_available_reason := NEW.evidence->>'best_available_reason';
    NEW.best_available_at := (NEW.evidence->>'best_available_at')::timestamptz;
    NEW.in_place_generation := (NEW.evidence->>'in_place_generation')::bigint;
    NEW.in_place_at := (NEW.evidence->>'in_place_at')::timestamptz;
    NEW.in_place_basis := NEW.evidence->>'in_place_basis';
    NEW.in_place_bit_error_rate := (NEW.evidence->>'in_place_bit_error_rate')::double precision;
    NEW.in_place_failures := (NEW.evidence->>'in_place_failures')::bigint;
    RETURN NEW;
END
$$ LANGUAGE plpgsql;

CREATE OR REPLACE TRIGGER download_upgrade_state_columns_from_evidence
    BEFORE INSERT OR UPDATE OF evidence ON download_upgrade_state
    FOR EACH ROW EXECUTE FUNCTION download_upgrade_state_columns_from_evidence();
