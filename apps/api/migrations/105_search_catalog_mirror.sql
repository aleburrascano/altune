SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

CREATE TABLE IF NOT EXISTS mb_area (
    id   BIGINT PRIMARY KEY,
    name TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS mb_artist (
    id   BIGINT PRIMARY KEY,
    gid  UUID    NOT NULL UNIQUE,
    name TEXT    NOT NULL,
    area BIGINT
);

CREATE INDEX IF NOT EXISTS mb_artist_name_idx ON mb_artist (lower(name));

CREATE TABLE IF NOT EXISTS mb_artist_credit_name (
    artist_credit BIGINT NOT NULL,
    position      BIGINT NOT NULL,
    artist        BIGINT NOT NULL,
    name          TEXT    NOT NULL,
    PRIMARY KEY (artist_credit, position)
);

CREATE INDEX IF NOT EXISTS mb_artist_credit_name_artist_idx ON mb_artist_credit_name (artist);
CREATE INDEX IF NOT EXISTS mb_artist_credit_name_lead_idx ON mb_artist_credit_name (lower(name)) WHERE position = 0;

CREATE TABLE IF NOT EXISTS mb_artist_meta (
    id           BIGINT PRIMARY KEY,
    rating       BIGINT,
    rating_count BIGINT
);

CREATE TABLE IF NOT EXISTS mb_artist_tag (
    artist BIGINT NOT NULL,
    tag    BIGINT NOT NULL,
    count  BIGINT NOT NULL,
    PRIMARY KEY (artist, tag)
);

CREATE TABLE IF NOT EXISTS mb_genre (
    id   BIGINT PRIMARY KEY,
    name TEXT    NOT NULL
);

CREATE INDEX IF NOT EXISTS mb_genre_name_idx ON mb_genre (name);

CREATE TABLE IF NOT EXISTS mb_l_artist_url (
    id      BIGINT PRIMARY KEY,
    entity0 BIGINT NOT NULL,
    entity1 BIGINT NOT NULL
);

CREATE INDEX IF NOT EXISTS mb_l_artist_url_entity0_idx ON mb_l_artist_url (entity0);
CREATE INDEX IF NOT EXISTS mb_l_artist_url_entity1_idx ON mb_l_artist_url (entity1);

CREATE TABLE IF NOT EXISTS mb_release_group (
    id            BIGINT PRIMARY KEY,
    gid           UUID    NOT NULL UNIQUE,
    name          TEXT    NOT NULL,
    artist_credit BIGINT NOT NULL,
    type          BIGINT
);

CREATE INDEX IF NOT EXISTS mb_release_group_artist_credit_idx ON mb_release_group (artist_credit);

CREATE TABLE IF NOT EXISTS mb_release_group_meta (
    id                      BIGINT PRIMARY KEY,
    first_release_date_year BIGINT,
    rating                  BIGINT,
    rating_count            BIGINT
);

CREATE TABLE IF NOT EXISTS mb_release_group_primary_type (
    id   BIGINT PRIMARY KEY,
    name TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS mb_release_group_secondary_type (
    id   BIGINT PRIMARY KEY,
    name TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS mb_release_group_secondary_type_join (
    release_group  BIGINT NOT NULL,
    secondary_type BIGINT NOT NULL,
    PRIMARY KEY (release_group, secondary_type)
);

CREATE TABLE IF NOT EXISTS mb_release_group_tag (
    release_group BIGINT NOT NULL,
    tag           BIGINT NOT NULL,
    count         BIGINT NOT NULL,
    PRIMARY KEY (release_group, tag)
);

CREATE TABLE IF NOT EXISTS mb_tag (
    id   BIGINT PRIMARY KEY,
    name TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS mb_url (
    id  BIGINT PRIMARY KEY,
    url TEXT    NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS mb_feed (
    id                   BIGINT      PRIMARY KEY CHECK (id = 1),
    schema_sequence      BIGINT      NOT NULL CHECK (schema_sequence > 0),
    replication_sequence BIGINT      NOT NULL CHECK (replication_sequence > 0),
    source_at            TIMESTAMPTZ NOT NULL,
    applied_at           TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS musicbrainz_release_group_releases (
    release_group_id UUID        PRIMARY KEY,
    label            TEXT        CHECK (label <> ''),
    barcode          TEXT        CHECK (barcode ~ '^[0-9]{8,14}$'),
    fetched_at       TIMESTAMPTZ NOT NULL
);

ALTER TABLE mb_area ENABLE ROW LEVEL SECURITY;
ALTER TABLE mb_artist ENABLE ROW LEVEL SECURITY;
ALTER TABLE mb_artist_credit_name ENABLE ROW LEVEL SECURITY;
ALTER TABLE mb_artist_meta ENABLE ROW LEVEL SECURITY;
ALTER TABLE mb_artist_tag ENABLE ROW LEVEL SECURITY;
ALTER TABLE mb_genre ENABLE ROW LEVEL SECURITY;
ALTER TABLE mb_l_artist_url ENABLE ROW LEVEL SECURITY;
ALTER TABLE mb_release_group ENABLE ROW LEVEL SECURITY;
ALTER TABLE mb_release_group_meta ENABLE ROW LEVEL SECURITY;
ALTER TABLE mb_release_group_primary_type ENABLE ROW LEVEL SECURITY;
ALTER TABLE mb_release_group_secondary_type ENABLE ROW LEVEL SECURITY;
ALTER TABLE mb_release_group_secondary_type_join ENABLE ROW LEVEL SECURITY;
ALTER TABLE mb_release_group_tag ENABLE ROW LEVEL SECURITY;
ALTER TABLE mb_tag ENABLE ROW LEVEL SECURITY;
ALTER TABLE mb_url ENABLE ROW LEVEL SECURITY;
ALTER TABLE mb_feed ENABLE ROW LEVEL SECURITY;
ALTER TABLE musicbrainz_release_group_releases ENABLE ROW LEVEL SECURITY;

COMMENT ON COLUMN mb_artist.area IS 'NULL: MusicBrainz names no area for the artist.';
COMMENT ON COLUMN mb_artist_meta.rating IS 'NULL: MusicBrainz holds no rating for the artist; 0 to 100 otherwise.';
COMMENT ON COLUMN mb_artist_meta.rating_count IS 'NULL: nobody rated the artist.';
COMMENT ON COLUMN mb_release_group.type IS 'NULL: MusicBrainz gives the release group no primary type.';
COMMENT ON COLUMN mb_release_group_meta.first_release_date_year IS 'NULL: no release of the group has a date.';
COMMENT ON COLUMN mb_release_group_meta.rating IS 'NULL: MusicBrainz holds no rating for the release group; 0 to 100 otherwise.';
COMMENT ON COLUMN mb_release_group_meta.rating_count IS 'NULL: nobody rated the release group.';
COMMENT ON COLUMN musicbrainz_release_group_releases.label IS 'NULL: no dated release of the group names a label.';
COMMENT ON COLUMN musicbrainz_release_group_releases.barcode IS 'NULL: no dated release of the group has a valid barcode.';
