SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

CREATE TABLE IF NOT EXISTS search_store_wanted (
    kind            TEXT        NOT NULL CHECK (kind IN ('artist', 'track', 'album')),
    youtube_id      TEXT        NOT NULL CHECK (youtube_id <> ''),
    title           TEXT        NOT NULL CHECK (title <> ''),
    artist          TEXT        NOT NULL,
    length_ms       BIGINT      CHECK (length_ms > 0),
    release_type    TEXT        NOT NULL CHECK (release_type IN ('', 'album', 'single', 'ep', 'compilation')),
    wanted_at       TIMESTAMPTZ NOT NULL,
    wanted_order    BIGINT      GENERATED ALWAYS AS IDENTITY,
    next_try_at     TIMESTAMPTZ NOT NULL,
    tries           BIGINT      NOT NULL DEFAULT 0 CHECK (tries >= 0),
    channel_checked BOOLEAN     NOT NULL DEFAULT false,
    PRIMARY KEY (kind, youtube_id)
);

CREATE INDEX IF NOT EXISTS search_store_wanted_due_idx ON search_store_wanted (next_try_at);

CREATE TABLE IF NOT EXISTS search_youtube_links (
    kind         TEXT        NOT NULL CHECK (kind IN ('artist', 'track', 'album')),
    youtube_id   TEXT        NOT NULL CHECK (youtube_id <> ''),
    outcome      TEXT        NOT NULL CHECK (outcome IN ('linked', 'none', 'ambiguous')),
    rule_version BIGINT      NOT NULL CHECK (rule_version > 0),
    linked_at    TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (kind, youtube_id)
);

CREATE TABLE IF NOT EXISTS search_youtube_link_members (
    kind           TEXT NOT NULL,
    youtube_id     TEXT NOT NULL,
    musicbrainz_id UUID NOT NULL,
    PRIMARY KEY (kind, youtube_id, musicbrainz_id),
    FOREIGN KEY (kind, youtube_id) REFERENCES search_youtube_links (kind, youtube_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS search_youtube_link_members_musicbrainz_idx ON search_youtube_link_members (musicbrainz_id);

CREATE TABLE IF NOT EXISTS musicbrainz_artists (
    musicbrainz_id UUID        PRIMARY KEY,
    name           TEXT        NOT NULL,
    area           TEXT        NOT NULL DEFAULT '',
    rating         NUMERIC(3, 2) CHECK (rating >= 0 AND rating <= 5),
    rating_votes   BIGINT      NOT NULL DEFAULT 0 CHECK (rating_votes >= 0),
    fetched_at     TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS musicbrainz_release_groups (
    musicbrainz_id      UUID        PRIMARY KEY,
    title               TEXT        NOT NULL,
    release_type        TEXT        NOT NULL CHECK (release_type IN ('', 'album', 'single', 'ep', 'compilation')),
    first_release_year  BIGINT      CHECK (first_release_year > 0),
    rating              NUMERIC(3, 2) CHECK (rating >= 0 AND rating <= 5),
    rating_votes        BIGINT      NOT NULL DEFAULT 0 CHECK (rating_votes >= 0),
    label               TEXT,
    barcode             TEXT,
    fetched_at          TIMESTAMPTZ NOT NULL,
    releases_fetched_at TIMESTAMPTZ,
    CHECK (barcode ~ '^[0-9]{8,14}$'),
    CHECK (releases_fetched_at IS NOT NULL OR (label IS NULL AND barcode IS NULL))
);

CREATE TABLE IF NOT EXISTS musicbrainz_recordings (
    musicbrainz_id     UUID        PRIMARY KEY,
    title              TEXT        NOT NULL,
    length_ms          BIGINT      CHECK (length_ms > 0),
    first_release_year BIGINT      CHECK (first_release_year > 0),
    rating             NUMERIC(3, 2) CHECK (rating >= 0 AND rating <= 5),
    rating_votes       BIGINT      NOT NULL DEFAULT 0 CHECK (rating_votes >= 0),
    fetched_at         TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS musicbrainz_isrcs (
    recording_id UUID NOT NULL REFERENCES musicbrainz_recordings (musicbrainz_id) ON DELETE CASCADE,
    isrc         TEXT NOT NULL CHECK (isrc ~ '^[A-Z]{2}[A-Z0-9]{3}[0-9]{7}$'),
    PRIMARY KEY (recording_id, isrc)
);

CREATE INDEX IF NOT EXISTS musicbrainz_isrcs_isrc_idx ON musicbrainz_isrcs (isrc);

CREATE TABLE IF NOT EXISTS musicbrainz_recording_credits (
    recording_id UUID   NOT NULL REFERENCES musicbrainz_recordings (musicbrainz_id) ON DELETE CASCADE,
    position     BIGINT NOT NULL CHECK (position >= 0),
    artist_id    UUID   NOT NULL,
    name         TEXT   NOT NULL,
    PRIMARY KEY (recording_id, position)
);

CREATE INDEX IF NOT EXISTS musicbrainz_recording_credits_artist_idx ON musicbrainz_recording_credits (artist_id);

CREATE TABLE IF NOT EXISTS musicbrainz_release_group_credits (
    release_group_id UUID   NOT NULL REFERENCES musicbrainz_release_groups (musicbrainz_id) ON DELETE CASCADE,
    position         BIGINT NOT NULL CHECK (position >= 0),
    artist_id        UUID   NOT NULL,
    name             TEXT   NOT NULL,
    PRIMARY KEY (release_group_id, position)
);

CREATE INDEX IF NOT EXISTS musicbrainz_release_group_credits_artist_idx ON musicbrainz_release_group_credits (artist_id);

CREATE TABLE IF NOT EXISTS musicbrainz_recording_tags (
    recording_id UUID    NOT NULL REFERENCES musicbrainz_recordings (musicbrainz_id) ON DELETE CASCADE,
    name         TEXT    NOT NULL CHECK (name <> ''),
    genre        BOOLEAN NOT NULL,
    votes        BIGINT  NOT NULL CHECK (votes >= 0),
    PRIMARY KEY (recording_id, name)
);

CREATE TABLE IF NOT EXISTS musicbrainz_release_group_tags (
    release_group_id UUID    NOT NULL REFERENCES musicbrainz_release_groups (musicbrainz_id) ON DELETE CASCADE,
    name             TEXT    NOT NULL CHECK (name <> ''),
    genre            BOOLEAN NOT NULL,
    votes            BIGINT  NOT NULL CHECK (votes >= 0),
    PRIMARY KEY (release_group_id, name)
);

CREATE TABLE IF NOT EXISTS musicbrainz_artist_tags (
    artist_id UUID    NOT NULL REFERENCES musicbrainz_artists (musicbrainz_id) ON DELETE CASCADE,
    name      TEXT    NOT NULL CHECK (name <> ''),
    genre     BOOLEAN NOT NULL,
    votes     BIGINT  NOT NULL CHECK (votes >= 0),
    PRIMARY KEY (artist_id, name)
);

CREATE TABLE IF NOT EXISTS musicbrainz_composers (
    recording_id UUID NOT NULL REFERENCES musicbrainz_recordings (musicbrainz_id) ON DELETE CASCADE,
    work_id      UUID NOT NULL,
    artist_id    UUID NOT NULL,
    name         TEXT NOT NULL,
    PRIMARY KEY (recording_id, work_id, artist_id)
);

CREATE TABLE IF NOT EXISTS listenbrainz_counts (
    musicbrainz_id UUID        PRIMARY KEY,
    listens        BIGINT      CHECK (listens >= 0),
    listeners      BIGINT      CHECK (listeners >= 0),
    fetched_at     TIMESTAMPTZ NOT NULL,
    CHECK ((listens IS NULL) = (listeners IS NULL))
);

CREATE TABLE IF NOT EXISTS coverart_covers (
    release_group_id UUID        PRIMARY KEY,
    url              TEXT        CHECK (url <> ''),
    fetched_at       TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS apple_copyrights (
    barcode    TEXT        PRIMARY KEY CHECK (barcode ~ '^[0-9]{8,14}$'),
    copyright  TEXT        CHECK (copyright <> ''),
    fetched_at TIMESTAMPTZ NOT NULL
);

ALTER TABLE search_store_wanted ENABLE ROW LEVEL SECURITY;
ALTER TABLE search_youtube_links ENABLE ROW LEVEL SECURITY;
ALTER TABLE search_youtube_link_members ENABLE ROW LEVEL SECURITY;
ALTER TABLE musicbrainz_artists ENABLE ROW LEVEL SECURITY;
ALTER TABLE musicbrainz_release_groups ENABLE ROW LEVEL SECURITY;
ALTER TABLE musicbrainz_recordings ENABLE ROW LEVEL SECURITY;
ALTER TABLE musicbrainz_isrcs ENABLE ROW LEVEL SECURITY;
ALTER TABLE musicbrainz_recording_credits ENABLE ROW LEVEL SECURITY;
ALTER TABLE musicbrainz_release_group_credits ENABLE ROW LEVEL SECURITY;
ALTER TABLE musicbrainz_recording_tags ENABLE ROW LEVEL SECURITY;
ALTER TABLE musicbrainz_release_group_tags ENABLE ROW LEVEL SECURITY;
ALTER TABLE musicbrainz_artist_tags ENABLE ROW LEVEL SECURITY;
ALTER TABLE musicbrainz_composers ENABLE ROW LEVEL SECURITY;
ALTER TABLE listenbrainz_counts ENABLE ROW LEVEL SECURITY;
ALTER TABLE coverart_covers ENABLE ROW LEVEL SECURITY;
ALTER TABLE apple_copyrights ENABLE ROW LEVEL SECURITY;

COMMENT ON COLUMN search_store_wanted.length_ms IS 'NULL: YouTube gave no length for the item.';
COMMENT ON COLUMN musicbrainz_artists.rating IS 'NULL: MusicBrainz holds no rating for the artist.';
COMMENT ON COLUMN musicbrainz_release_groups.first_release_year IS 'NULL: MusicBrainz gives no first release date.';
COMMENT ON COLUMN musicbrainz_release_groups.rating IS 'NULL: MusicBrainz holds no rating for the release group.';
COMMENT ON COLUMN musicbrainz_release_groups.label IS 'NULL: no release names a label, or the releases are not fetched yet (releases_fetched_at is NULL).';
COMMENT ON COLUMN musicbrainz_release_groups.barcode IS 'NULL: no release has a valid barcode, or the releases are not fetched yet (releases_fetched_at is NULL).';
COMMENT ON COLUMN musicbrainz_release_groups.releases_fetched_at IS 'NULL: the releases of the group are not fetched yet.';
COMMENT ON COLUMN musicbrainz_recordings.length_ms IS 'NULL: MusicBrainz gives no length for the recording.';
COMMENT ON COLUMN musicbrainz_recordings.first_release_year IS 'NULL: MusicBrainz gives no first release date.';
COMMENT ON COLUMN musicbrainz_recordings.rating IS 'NULL: MusicBrainz holds no rating for the recording.';
COMMENT ON COLUMN listenbrainz_counts.listens IS 'NULL: ListenBrainz was asked at fetched_at and knows no count; listeners is NULL with it.';
COMMENT ON COLUMN listenbrainz_counts.listeners IS 'NULL: ListenBrainz was asked at fetched_at and knows no count; listens is NULL with it.';
COMMENT ON COLUMN coverart_covers.url IS 'NULL: Cover Art Archive was asked at fetched_at and has no front cover.';
COMMENT ON COLUMN apple_copyrights.copyright IS 'NULL: Apple was asked at fetched_at and has no copyright for the barcode.';
