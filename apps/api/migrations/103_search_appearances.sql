SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

ALTER TABLE musicbrainz_artists ADD COLUMN IF NOT EXISTS apple_artist_id TEXT CHECK (apple_artist_id ~ '^[0-9]+$');

CREATE TABLE IF NOT EXISTS search_appearance_checks (
    channel    TEXT        PRIMARY KEY CHECK (channel ~ '^UC[0-9A-Za-z_-]{22}$'),
    checked_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS search_appearances (
    channel             TEXT        NOT NULL REFERENCES search_appearance_checks (channel) ON DELETE CASCADE,
    apple_collection_id TEXT        NOT NULL CHECK (apple_collection_id ~ '^[0-9]+$'),
    position            BIGINT      NOT NULL CHECK (position >= 0),
    title               TEXT        NOT NULL CHECK (title <> ''),
    lead                TEXT        NOT NULL CHECK (lead <> ''),
    release_type        TEXT        NOT NULL CHECK (release_type IN ('', 'album', 'single', 'ep', 'compilation')),
    outcome             TEXT        NOT NULL CHECK (outcome IN ('pending', 'linked', 'none', 'ambiguous', 'failed')),
    youtube_album_id    TEXT        CHECK (youtube_album_id ~ '^MPREb_[0-9A-Za-z_-]{11}$'),
    youtube_url         TEXT        CHECK (youtube_url = 'https://music.youtube.com/browse/' || youtube_album_id),
    youtube_title       TEXT        CHECK (youtube_title <> ''),
    artists             TEXT[],
    youtube_release_type TEXT       CHECK (youtube_release_type IN ('', 'album', 'single', 'ep', 'compilation')),
    year                BIGINT      CHECK (year > 0),
    image_url           TEXT        CHECK (image_url <> ''),
    explicit            BOOLEAN,
    checked_at          TIMESTAMPTZ,
    fetched_at          TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (channel, apple_collection_id),
    CHECK ((outcome = 'pending') = (checked_at IS NULL)),
    CHECK (outcome <> 'linked' OR num_nulls(youtube_album_id, youtube_url, youtube_title, artists, youtube_release_type, explicit) = 0),
    CHECK (outcome = 'linked' OR num_nonnulls(youtube_album_id, youtube_url, youtube_title, artists, youtube_release_type, year, image_url, explicit) = 0)
);

ALTER TABLE search_appearance_checks ENABLE ROW LEVEL SECURITY;
ALTER TABLE search_appearances ENABLE ROW LEVEL SECURITY;

COMMENT ON COLUMN musicbrainz_artists.apple_artist_id IS 'NULL: MusicBrainz names no Apple Music artist for the artist, or names more than one.';
COMMENT ON COLUMN search_appearances.youtube_album_id IS 'NULL: the outcome is not linked, so no YouTube Music album is known.';
COMMENT ON COLUMN search_appearances.youtube_url IS 'NULL: the outcome is not linked, so no YouTube Music album is known.';
COMMENT ON COLUMN search_appearances.youtube_title IS 'NULL: the outcome is not linked, so no YouTube Music album is known.';
COMMENT ON COLUMN search_appearances.artists IS 'NULL: the outcome is not linked, so no YouTube Music album is known.';
COMMENT ON COLUMN search_appearances.youtube_release_type IS 'NULL: the outcome is not linked, so no YouTube Music album is known.';
COMMENT ON COLUMN search_appearances.year IS 'NULL: the outcome is not linked, or YouTube Music gives no year for the linked album.';
COMMENT ON COLUMN search_appearances.image_url IS 'NULL: the outcome is not linked, or YouTube Music gives no cover for the linked album.';
COMMENT ON COLUMN search_appearances.explicit IS 'NULL: the outcome is not linked, so no YouTube Music album is known.';
COMMENT ON COLUMN search_appearances.checked_at IS 'NULL: the outcome is pending, so YouTube Music was not searched for the candidate yet.';
