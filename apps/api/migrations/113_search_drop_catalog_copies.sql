SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';

-- squawk-ignore ban-drop-table
DROP TABLE IF EXISTS musicbrainz_artist_tags;
-- squawk-ignore ban-drop-table
DROP TABLE IF EXISTS musicbrainz_release_group_tags;
-- squawk-ignore ban-drop-table
DROP TABLE IF EXISTS musicbrainz_release_group_credits;
-- squawk-ignore ban-drop-table
DROP TABLE IF EXISTS musicbrainz_artists;
-- squawk-ignore ban-drop-table
DROP TABLE IF EXISTS musicbrainz_release_groups;
