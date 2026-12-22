SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

CREATE OR REPLACE FUNCTION download_fill_text_track_id() RETURNS trigger AS $$
BEGIN
    IF NEW.track_id IS NULL THEN
        NEW.track_id := NEW.track_uuid::text;
    END IF;
    RETURN NEW;
END
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS download_outcomes_fill_text_track_id ON download_outcomes;
CREATE TRIGGER download_outcomes_fill_text_track_id
    BEFORE INSERT ON download_outcomes
    FOR EACH ROW EXECUTE FUNCTION download_fill_text_track_id();

DROP TRIGGER IF EXISTS download_rejections_fill_text_track_id ON download_rejections;
CREATE TRIGGER download_rejections_fill_text_track_id
    BEFORE INSERT ON download_rejections
    FOR EACH ROW EXECUTE FUNCTION download_fill_text_track_id();
