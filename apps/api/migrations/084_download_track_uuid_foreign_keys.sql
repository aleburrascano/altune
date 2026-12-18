SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

ALTER TABLE download_outcomes ADD CONSTRAINT download_outcomes_track_uuid_fkey
    FOREIGN KEY (track_uuid) REFERENCES tracks (id) ON DELETE CASCADE NOT VALID;

ALTER TABLE download_rejections ADD CONSTRAINT download_rejections_track_uuid_fkey
    FOREIGN KEY (track_uuid) REFERENCES tracks (id) ON DELETE CASCADE NOT VALID;
