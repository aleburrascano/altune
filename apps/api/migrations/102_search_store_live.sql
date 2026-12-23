SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

ALTER TABLE musicbrainz_release_groups ADD COLUMN IF NOT EXISTS live BOOLEAN NOT NULL DEFAULT false;

COMMENT ON COLUMN musicbrainz_release_groups.live IS 'true: MusicBrainz lists Live among the secondary types of the release group.';
