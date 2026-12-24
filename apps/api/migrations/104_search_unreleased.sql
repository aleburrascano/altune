SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

ALTER TABLE musicbrainz_artists ADD COLUMN IF NOT EXISTS genius_page TEXT CHECK (genius_page ~ '^[^/[:space:]]+$');
ALTER TABLE musicbrainz_artists ADD COLUMN IF NOT EXISTS wikidata_id TEXT CHECK (wikidata_id ~ '^Q[1-9][0-9]*$');

CREATE TABLE IF NOT EXISTS search_unreleased_artists (
    channel      TEXT        PRIMARY KEY CHECK (channel ~ '^UC[0-9A-Za-z_-]{22}$'),
    name         TEXT,
    state        TEXT        NOT NULL CHECK (state IN ('wanted', 'built', 'given_up')),
    requested_at TIMESTAMPTZ NOT NULL,
    built_at     TIMESTAMPTZ,
    complete     BOOLEAN,
    tries        BIGINT      NOT NULL CHECK (tries >= 0),
    next_at      TIMESTAMPTZ NOT NULL,
    CHECK (num_nulls(built_at, complete) IN (0, 2)),
    CHECK (state <> 'built' OR built_at IS NOT NULL),
    CHECK (name IS NULL OR name <> '')
);

CREATE INDEX IF NOT EXISTS search_unreleased_artists_due ON search_unreleased_artists (next_at) WHERE state <> 'given_up';

CREATE TABLE IF NOT EXISTS search_unreleased_songs (
    channel    TEXT    NOT NULL REFERENCES search_unreleased_artists (channel) ON DELETE CASCADE,
    position   BIGINT  NOT NULL CHECK (position >= 0),
    song       JSONB   NOT NULL,
    search_key TEXT    NOT NULL,
    PRIMARY KEY (channel, position)
);

CREATE INDEX IF NOT EXISTS search_unreleased_songs_search_key_trgm ON search_unreleased_songs USING gin (search_key gin_trgm_ops);

CREATE TABLE IF NOT EXISTS genius_song_details (
    genius_id   BIGINT      PRIMARY KEY CHECK (genius_id > 0),
    released    BOOLEAN     NOT NULL,
    album_title TEXT        NOT NULL,
    album_cover TEXT        NOT NULL,
    has_media   BOOLEAN     NOT NULL,
    audio_links JSONB       NOT NULL,
    fetched_at  TIMESTAMPTZ NOT NULL
);

ALTER TABLE search_unreleased_artists ENABLE ROW LEVEL SECURITY;
ALTER TABLE search_unreleased_songs ENABLE ROW LEVEL SECURITY;
ALTER TABLE genius_song_details ENABLE ROW LEVEL SECURITY;

COMMENT ON COLUMN musicbrainz_artists.genius_page IS 'NULL: MusicBrainz names no Genius artist page for the artist.';
COMMENT ON COLUMN musicbrainz_artists.wikidata_id IS 'NULL: MusicBrainz names no Wikidata item for the artist, or names more than one.';
COMMENT ON COLUMN search_unreleased_artists.name IS 'NULL: no build has read the artist''s YouTube Music name yet.';
COMMENT ON COLUMN search_unreleased_artists.built_at IS 'NULL: the artist was never built.';
COMMENT ON COLUMN search_unreleased_artists.complete IS 'NULL: the artist was never built.';
