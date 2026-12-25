package persistence_test

import (
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/shared/dbtest"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresStoreFacts_KeepsTheStoreFactsContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)

	contracttest.StoreFactsContract(t, func(t *testing.T) contracttest.SeededStoreFacts {
		emptyStoreTables(t, pool)
		return contracttest.NewMirrorSeeded(t, persistence.NewPostgresStoreFacts(pool), persistence.NewPostgresCatalogMirror(pool))
	})
	emptyStoreTables(t, pool)
}

const (
	ruleRecording = "0e7a51c2-4b1d-4c8e-9f3a-5d6b7c8e9f01"
	ruleGroup     = "0e7a51c2-4b1d-4c8e-9f3a-5d6b7c8e9f02"
	ruleArtist    = "0e7a51c2-4b1d-4c8e-9f3a-5d6b7c8e9f03"

	addRuleRecording = `INSERT INTO musicbrainz_recordings (musicbrainz_id, title, fetched_at) VALUES ('0e7a51c2-4b1d-4c8e-9f3a-5d6b7c8e9f01', 't', now())`
	addRuleWanted    = `INSERT INTO search_store_wanted (kind, youtube_id, title, artist, release_type, wanted_at, next_try_at) VALUES ('track', 'rule-yt', 't', 'a', '', now(), now())`
	addRuleLink      = `INSERT INTO search_youtube_links (kind, youtube_id, outcome, rule_version, linked_at) VALUES ('track', 'rule-yt', 'none', 1, now())`
)

var ruleNow = time.Date(2026, time.December, 1, 12, 0, 0, 0, time.UTC)

type refusedRow struct {
	name  string
	setup []string
	bad   string
	code  string
}

func checkRefused(t *testing.T, pool *pgxpool.Pool, cases []refusedRow) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tx := dbtest.TxOn(t.Context(), t, pool)
			for _, s := range c.setup {
				if _, err := tx.Exec(t.Context(), s); err != nil {
					t.Fatalf("setup %q: %v", s, err)
				}
			}
			_, err := tx.Exec(t.Context(), c.bad)
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != c.code {
				t.Errorf("write = %v, want it refused with %s", err, c.code)
			}
		})
	}
}

func TestStoreTables_RefuseRowsThatBreakTheirRules(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)

	checkRefused(t, pool, []refusedRow{
		{name: "an unknown kind is wanted", bad: `INSERT INTO search_store_wanted (kind, youtube_id, title, artist, release_type, wanted_at, next_try_at) VALUES ('song', 'rule-yt', 't', 'a', '', now(), now())`, code: "23514"},
		{name: "an empty YouTube id is wanted", bad: `INSERT INTO search_store_wanted (kind, youtube_id, title, artist, release_type, wanted_at, next_try_at) VALUES ('track', '', 't', 'a', '', now(), now())`, code: "23514"},
		{name: "an empty title is wanted", bad: `INSERT INTO search_store_wanted (kind, youtube_id, title, artist, release_type, wanted_at, next_try_at) VALUES ('track', 'rule-yt', '', 'a', '', now(), now())`, code: "23514"},
		{name: "a wanted length is not positive", bad: `INSERT INTO search_store_wanted (kind, youtube_id, title, artist, length_ms, release_type, wanted_at, next_try_at) VALUES ('track', 'rule-yt', 't', 'a', 0, '', now(), now())`, code: "23514"},
		{name: "an item is wanted twice", setup: []string{addRuleWanted}, bad: addRuleWanted, code: "23505"},
		{name: "a link has an unknown outcome", bad: `INSERT INTO search_youtube_links (kind, youtube_id, outcome, rule_version, linked_at) VALUES ('track', 'rule-yt', 'maybe', 1, now())`, code: "23514"},
		{name: "a member has no link", bad: `INSERT INTO search_youtube_link_members (kind, youtube_id, musicbrainz_id) VALUES ('track', 'rule-yt', '0e7a51c2-4b1d-4c8e-9f3a-5d6b7c8e9f01')`, code: "23503"},
		{name: "a link is stored twice", setup: []string{addRuleLink}, bad: addRuleLink, code: "23505"},
		{name: "an ISRC is malformed", setup: []string{addRuleRecording}, bad: `INSERT INTO musicbrainz_isrcs (recording_id, isrc) VALUES ('` + ruleRecording + `', 'usrc12345678')`, code: "23514"},
		{name: "an ISRC has no recording", bad: `INSERT INTO musicbrainz_isrcs (recording_id, isrc) VALUES ('` + ruleRecording + `', 'USRC12345678')`, code: "23503"},
		{name: "a composer has no recording", bad: `INSERT INTO musicbrainz_composers (recording_id, work_id, artist_id, name) VALUES ('` + ruleRecording + `', '` + ruleGroup + `', '` + ruleArtist + `', 'n')`, code: "23503"},
		{name: "listens come without listeners", bad: `INSERT INTO listenbrainz_counts (musicbrainz_id, listens, fetched_at) VALUES ('` + ruleRecording + `', 5, now())`, code: "23514"},
		{name: "a count is negative", bad: `INSERT INTO listenbrainz_counts (musicbrainz_id, listens, listeners, fetched_at) VALUES ('` + ruleRecording + `', -1, 1, now())`, code: "23514"},
		{name: "a cover URL is empty", bad: `INSERT INTO coverart_covers (release_group_id, url, fetched_at) VALUES ('` + ruleGroup + `', '', now())`, code: "23514"},
		{name: "a copyright barcode is not 8 to 14 digits", bad: `INSERT INTO apple_copyrights (barcode, copyright, fetched_at) VALUES ('1234567', 'c', now())`, code: "23514"},
	})
}

func TestStoreTables_RecordingTagsCreditsAndReleasesRefuseRowsThatBreakTheirRules(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)

	checkRefused(t, pool, []refusedRow{
		{name: "a release group's barcode is not 8 to 14 digits", bad: `INSERT INTO musicbrainz_release_group_releases (release_group_id, label, barcode, fetched_at) VALUES ('` + ruleGroup + `', 'l', '12', now())`, code: "23514"},
		{name: "a release group's label is empty", bad: `INSERT INTO musicbrainz_release_group_releases (release_group_id, label, fetched_at) VALUES ('` + ruleGroup + `', '', now())`, code: "23514"},
		{name: "a recording tag has no recording", bad: `INSERT INTO musicbrainz_recording_tags (recording_id, name, genre, votes) VALUES ('` + ruleRecording + `', 'pop', true, 1)`, code: "23503"},
		{name: "a recording credit has no recording", bad: `INSERT INTO musicbrainz_recording_credits (recording_id, position, artist_id, name) VALUES ('` + ruleRecording + `', 0, '` + ruleArtist + `', 'n')`, code: "23503"},
		{name: "a tag name is empty", setup: []string{addRuleRecording}, bad: `INSERT INTO musicbrainz_recording_tags (recording_id, name, genre, votes) VALUES ('` + ruleRecording + `', '', true, 1)`, code: "23514"},
	})
}

const addRuleFeed = `INSERT INTO mb_feed (id, schema_sequence, replication_sequence, source_at, applied_at) VALUES (1, 31, 191282, now(), now())`

func TestMirrorTables_RefuseRowsThatBreakTheirRules(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	emptyStoreTables(t, pool)

	checkRefused(t, pool, []refusedRow{
		{name: "the feed has a second row", bad: `INSERT INTO mb_feed (id, schema_sequence, replication_sequence, source_at, applied_at) VALUES (2, 31, 191282, now(), now())`, code: "23514"},
		{name: "the feed's replication sequence is 0", bad: `INSERT INTO mb_feed (id, schema_sequence, replication_sequence, source_at, applied_at) VALUES (1, 31, 0, now(), now())`, code: "23514"},
		{name: "the feed's schema sequence is 0", bad: `INSERT INTO mb_feed (id, schema_sequence, replication_sequence, source_at, applied_at) VALUES (1, 0, 191282, now(), now())`, code: "23514"},
		{name: "the feed is saved twice", setup: []string{addRuleFeed}, bad: addRuleFeed, code: "23505"},
		{name: "two artists share a MusicBrainz id", setup: []string{`INSERT INTO mb_artist (id, gid, name) VALUES (1, '` + ruleArtist + `', 'a')`}, bad: `INSERT INTO mb_artist (id, gid, name) VALUES (2, '` + ruleArtist + `', 'b')`, code: "23505"},
		{name: "two urls share an address", setup: []string{`INSERT INTO mb_url (id, url) VALUES (1, 'https://genius.com/artists/Drake')`}, bad: `INSERT INTO mb_url (id, url) VALUES (2, 'https://genius.com/artists/Drake')`, code: "23505"},
	})
}

func TestStoreTables_DeletingARecordingDeletesItsTagsAndCredits(t *testing.T) {
	dbtest.RequireIntegration(t)
	tx := dbtest.TxOn(t.Context(), t, dbtest.Pool(t))
	for _, s := range []string{
		addRuleRecording,
		`INSERT INTO musicbrainz_recording_tags (recording_id, name, genre, votes) VALUES ('` + ruleRecording + `', 'pop', true, 1)`,
		`INSERT INTO musicbrainz_recording_credits (recording_id, position, artist_id, name) VALUES ('` + ruleRecording + `', 0, '` + ruleArtist + `', 'n')`,
		`DELETE FROM musicbrainz_recordings WHERE musicbrainz_id = '` + ruleRecording + `'`,
	} {
		if _, err := tx.Exec(t.Context(), s); err != nil {
			t.Fatalf("write %q: %v", s, err)
		}
	}

	var left int
	if err := tx.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM musicbrainz_recording_tags) + (SELECT count(*) FROM musicbrainz_recording_credits)`).Scan(&left); err != nil {
		t.Fatalf("count: %v", err)
	}
	if left != 0 {
		t.Errorf("rows left = %d, want the tags and credits gone with their recording", left)
	}
}

var storeTables = []string{
	"search_store_wanted", "search_youtube_links", "search_youtube_link_members",
	"musicbrainz_recordings", "musicbrainz_isrcs", "musicbrainz_recording_tags",
	"musicbrainz_recording_credits", "musicbrainz_composers", "musicbrainz_release_group_releases",
	"listenbrainz_counts", "coverart_covers", "apple_copyrights",
	"search_appearance_checks", "search_appearances",
	"mb_area", "mb_artist", "mb_artist_credit_name", "mb_artist_meta", "mb_artist_tag", "mb_genre", "mb_l_artist_url",
	"mb_release_group", "mb_release_group_meta", "mb_release_group_primary_type", "mb_release_group_secondary_type",
	"mb_release_group_secondary_type_join", "mb_release_group_tag", "mb_tag", "mb_url", "mb_feed",
}

const (
	appearanceChannel  = "UCyI0V6RmULLsRxegMTCmkWQ"
	addAppearanceCheck = `INSERT INTO search_appearance_checks (channel, checked_at) VALUES ('` + appearanceChannel + `', now())`
	appearanceColumns  = `INSERT INTO search_appearances (channel, apple_collection_id, position, title, lead, release_type, outcome, youtube_album_id, youtube_url, youtube_title, artists, explicit, checked_at, fetched_at) VALUES `
)

func TestStoreTables_AppearancesRefuseRowsThatBreakTheirRules(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	check := []string{addAppearanceCheck}

	checkRefused(t, pool, []refusedRow{
		{name: "a check is not of a YouTube channel", bad: `INSERT INTO search_appearance_checks (channel, checked_at) VALUES ('MPREb_harderEver1', now())`, code: "23514"},
		{name: "an appearance has no check", bad: appearanceColumns + `('` + appearanceChannel + `', '1384782173', 0, 't', 'l', 'album', 'pending', NULL, NULL, NULL, NULL, NULL, NULL, now())`, code: "23503"},
		{name: "an Apple collection id is not digits", setup: check, bad: appearanceColumns + `('` + appearanceChannel + `', 'x1', 0, 't', 'l', 'album', 'pending', NULL, NULL, NULL, NULL, NULL, NULL, now())`, code: "23514"},
		{name: "an outcome is unknown", setup: check, bad: appearanceColumns + `('` + appearanceChannel + `', '1384782173', 0, 't', 'l', 'album', 'maybe', NULL, NULL, NULL, NULL, NULL, now(), now())`, code: "23514"},
		{name: "a link has no YouTube album", setup: check, bad: appearanceColumns + `('` + appearanceChannel + `', '1384782173', 0, 't', 'l', 'album', 'linked', NULL, NULL, 'Harder Than Ever', '{Lil Baby}', true, now(), now())`, code: "23514"},
		{name: "a YouTube album id is not an album", setup: check, bad: appearanceColumns + `('` + appearanceChannel + `', '1384782173', 0, 't', 'l', 'album', 'linked', 'UCyI0V6RmULLsRxegMTCmkWQ', 'https://music.youtube.com/browse/UCyI0V6RmULLsRxegMTCmkWQ', 'Harder Than Ever', '{Lil Baby}', true, now(), now())`, code: "23514"},
		{name: "a YouTube link is not the album's", setup: check, bad: appearanceColumns + `('` + appearanceChannel + `', '1384782173', 0, 't', 'l', 'album', 'linked', 'MPREb_harderEver1', 'https://music.youtube.com/browse/MPREb_otherAlbum1', 'Harder Than Ever', '{Lil Baby}', true, now(), now())`, code: "23514"},
		{name: "a none outcome holds a YouTube album", setup: check, bad: appearanceColumns + `('` + appearanceChannel + `', '1384782173', 0, 't', 'l', 'album', 'none', 'MPREb_harderEver1', 'https://music.youtube.com/browse/MPREb_harderEver1', 'Harder Than Ever', '{Lil Baby}', true, now(), now())`, code: "23514"},
		{name: "a pending outcome has a check time", setup: check, bad: appearanceColumns + `('` + appearanceChannel + `', '1384782173', 0, 't', 'l', 'album', 'pending', NULL, NULL, NULL, NULL, NULL, now(), now())`, code: "23514"},
		{name: "a decided outcome has no check time", setup: check, bad: appearanceColumns + `('` + appearanceChannel + `', '1384782173', 0, 't', 'l', 'album', 'none', NULL, NULL, NULL, NULL, NULL, NULL, now())`, code: "23514"},
	})
}

func TestStoreTables_EveryColumnThatMayBeNullSaysWhatNullMeans(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	const nullable = `
		SELECT c.table_name || '.' || c.column_name,
			COALESCE(col_description(format('%I.%I', c.table_schema, c.table_name)::regclass, c.ordinal_position), '')
		FROM information_schema.columns c
		WHERE c.table_schema = current_schema() AND c.table_name = ANY($1) AND c.is_nullable = 'YES'`

	rows, err := pool.Query(t.Context(), nullable, storeTables)
	if err != nil {
		t.Fatalf("read the nullable columns: %v", err)
	}
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var column, says string
		if err := rows.Scan(&column, &says); err != nil {
			t.Fatalf("scan: %v", err)
		}
		seen++
		if says == "" {
			t.Errorf("%s may be null but says nothing about what null means", column)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read: %v", err)
	}
	if seen == 0 {
		t.Errorf("found no nullable store column, want the store tables in the test schema")
	}
}

func TestPostgresStoreFacts_ARecordingWhoseLaterWriteFailsIsNotStoredAtAll(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	emptyStoreTables(t, pool)
	facts := persistence.NewPostgresStoreFacts(pool)
	recording := store.Recording{
		MusicBrainz: ruleRecording, Title: "t", ISRCs: []string{"USRC12345678"},
		Composers: []store.Composer{{Work: "not-a-uuid", Artist: ruleArtist, Name: "n"}},
	}

	err := facts.SaveRecording(t.Context(), recording, ruleNow)

	var stored int
	if qerr := pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM musicbrainz_recordings) + (SELECT count(*) FROM musicbrainz_isrcs)`).Scan(&stored); qerr != nil {
		t.Fatalf("count: %v", qerr)
	}
	if err == nil || stored != 0 {
		t.Errorf("SaveRecording = %v with %d rows stored, want an error and nothing stored", err, stored)
	}
}

func TestPostgresStoreFacts_ALinkWhoseMembersFailToWriteIsNotStoredAtAll(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	emptyStoreTables(t, pool)
	facts := persistence.NewPostgresStoreFacts(pool)
	link, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{"not-a-uuid"})
	if err != nil {
		t.Fatalf("NewLink: %v", err)
	}

	err = facts.SaveLink(t.Context(), store.Key{Kind: find.KindTrack, YouTube: "yt1"}, link, ruleNow)

	var stored int
	if qerr := pool.QueryRow(t.Context(), `SELECT count(*) FROM search_youtube_links`).Scan(&stored); qerr != nil {
		t.Fatalf("count: %v", qerr)
	}
	if err == nil || stored != 0 {
		t.Errorf("SaveLink = %v with %d links stored, want an error and no link", err, stored)
	}
}

func appearanceFactsWith(t *testing.T, pool *pgxpool.Pool, outcome artist.AppearanceOutcome, hit artist.AlbumHit) *persistence.PostgresStoreFacts {
	t.Helper()
	emptyStoreTables(t, pool)
	facts := persistence.NewPostgresStoreFacts(pool)
	candidates := []store.AppearanceCandidate{{Collection: "1384782173", Title: "Harder Than Ever", Lead: "Lil Baby", Release: core.RecordTypeAlbum}}
	if err := facts.SaveAppearances(t.Context(), appearanceChannel, candidates, ruleNow); err != nil {
		t.Fatalf("SaveAppearances: %v", err)
	}
	link, err := artist.NewAppearanceLink(outcome, hit)
	if err != nil {
		t.Fatalf("NewAppearanceLink: %v", err)
	}
	if err := facts.SaveAppearanceLink(t.Context(), appearanceChannel, "1384782173", link, ruleNow); err != nil {
		t.Fatalf("SaveAppearanceLink: %v", err)
	}
	return facts
}

func TestPostgresStoreFacts_AFailedSearchIsStoredAsFailed(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	appearanceFactsWith(t, pool, artist.AppearanceFailed, artist.AlbumHit{})

	var outcome string
	if err := pool.QueryRow(t.Context(), `SELECT outcome FROM search_appearances WHERE channel = $1`, appearanceChannel).Scan(&outcome); err != nil {
		t.Fatalf("read the outcome: %v", err)
	}

	if outcome != "failed" {
		t.Errorf("outcome = %q, want failed, so a failed search is told apart from none", outcome)
	}
	emptyStoreTables(t, pool)
}

func TestPostgresStoreFacts_ALinkedAlbumKeepsNoEmptyArtistName(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	id, err := album.NewID("MPREb_harderEver1")
	if err != nil {
		t.Fatalf("NewID: %v", err)
	}
	hit := artist.AlbumHit{ID: id, URL: "https://music.youtube.com/browse/MPREb_harderEver1", Title: "Harder Than Ever", Artists: []string{"Lil Baby", ""}, Release: core.RecordTypeAlbum}
	facts := appearanceFactsWith(t, pool, artist.AppearanceLinked, hit)

	got, err := facts.Appearances(t.Context(), appearanceChannel)

	if err != nil || len(got.Linked) != 1 || !slices.Equal(got.Linked[0].Artists, []string{"Lil Baby"}) {
		t.Errorf("Appearances = %+v, %v; want the one album with only its named artist", got.Linked, err)
	}
	emptyStoreTables(t, pool)
}
