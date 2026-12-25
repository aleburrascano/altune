package persistence_test

import (
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/ports"
	"altune/api/shared/dbtest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func emptyUnreleasedTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), "TRUNCATE search_unreleased_artists, search_unreleased_songs, genius_song_details"); err != nil {
		t.Fatalf("empty the unreleased tables: %v", err)
	}
}

func TestPostgresUnreleasedBuilds_KeepsTheUnreleasedBuildsContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)

	contracttest.UnreleasedBuildsContract(t, func(t *testing.T) ports.UnreleasedBuilds {
		emptyUnreleasedTables(t, pool)
		return persistence.NewPostgresUnreleasedBuilds(pool)
	})
	emptyUnreleasedTables(t, pool)
}

const (
	ruleChannel      = "UCr_iyUANcn9OX_yy9piYoLw"
	addRuleBuild     = `INSERT INTO search_unreleased_artists (channel, state, requested_at, tries, next_at) VALUES ('` + ruleChannel + `', 'wanted', now(), 0, now())`
	addRuleSong      = `INSERT INTO search_unreleased_songs (channel, position, song, search_key) VALUES ('` + ruleChannel + `', 0, '{"title":"Lift"}', 'lift')`
	unreleasedArtist = `INSERT INTO search_unreleased_artists (channel, name, state, requested_at, built_at, complete, tries, next_at) VALUES `
	geniusDetail     = `INSERT INTO genius_song_details (genius_id, released, album_title, album_cover, has_media, audio_links, fetched_at) VALUES `
	musicBrainzLinks = `INSERT INTO musicbrainz_artists (musicbrainz_id, name, genius_page, wikidata_id, fetched_at) VALUES ('` + ruleArtist + `', 'n', `
)

func TestUnreleasedTables_RefuseRowsThatBreakTheirRules(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)

	checkRefused(t, pool, []refusedRow{
		{name: "a Genius page holds a slash", bad: musicBrainzLinks + `'Radiohead/albums', NULL, now())`, code: "23514"},
		{name: "a Genius page holds a space", bad: musicBrainzLinks + `'Radio head', NULL, now())`, code: "23514"},
		{name: "a Wikidata id is not Q and a number", bad: musicBrainzLinks + `NULL, 'P2373', now())`, code: "23514"},
		{name: "a Wikidata id starts with a zero", bad: musicBrainzLinks + `NULL, 'Q0123', now())`, code: "23514"},
		{name: "a channel is not UC and 22 letters", bad: unreleasedArtist + `('UCshort', NULL, 'wanted', now(), NULL, NULL, 0, now())`, code: "23514"},
		{name: "a build has an unknown state", bad: unreleasedArtist + `('` + ruleChannel + `', NULL, 'done', now(), NULL, NULL, 0, now())`, code: "23514"},
		{name: "a build has a build time but no completeness", bad: unreleasedArtist + `('` + ruleChannel + `', NULL, 'built', now(), now(), NULL, 0, now())`, code: "23514"},
		{name: "a build has a completeness but no build time", bad: unreleasedArtist + `('` + ruleChannel + `', NULL, 'wanted', now(), NULL, true, 0, now())`, code: "23514"},
		{name: "a built artist has no build time", bad: unreleasedArtist + `('` + ruleChannel + `', 'n', 'built', now(), NULL, NULL, 0, now())`, code: "23514"},
		{name: "an artist name is empty", bad: unreleasedArtist + `('` + ruleChannel + `', '', 'wanted', now(), NULL, NULL, 0, now())`, code: "23514"},
		{name: "a build has fewer than no tries", bad: unreleasedArtist + `('` + ruleChannel + `', NULL, 'wanted', now(), NULL, NULL, -1, now())`, code: "23514"},
		{name: "an artist is stored twice", setup: []string{addRuleBuild}, bad: addRuleBuild, code: "23505"},
		{name: "a song has no artist", bad: addRuleSong, code: "23503"},
		{name: "a song has a position below zero", setup: []string{addRuleBuild}, bad: `INSERT INTO search_unreleased_songs (channel, position, song, search_key) VALUES ('` + ruleChannel + `', -1, '{}', 'k')`, code: "23514"},
		{name: "two songs share a position", setup: []string{addRuleBuild, addRuleSong}, bad: addRuleSong, code: "23505"},
		{name: "a Genius detail has no positive id", bad: geniusDetail + `(0, false, '', '', false, '[]', now())`, code: "23514"},
	})
}

func TestUnreleasedTables_DeletingAnArtistDeletesItsSongs(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	tx := dbtest.TxOn(t.Context(), t, pool)
	for _, s := range []string{addRuleBuild, addRuleSong} {
		if _, err := tx.Exec(t.Context(), s); err != nil {
			t.Fatalf("setup %q: %v", s, err)
		}
	}

	if _, err := tx.Exec(t.Context(), `DELETE FROM search_unreleased_artists WHERE channel = $1`, ruleChannel); err != nil {
		t.Fatalf("delete the artist: %v", err)
	}

	var songs int
	if err := tx.QueryRow(t.Context(), `SELECT count(*) FROM search_unreleased_songs WHERE channel = $1`, ruleChannel).Scan(&songs); err != nil || songs != 0 {
		t.Errorf("songs left = %d, %v; want none once their artist is gone", songs, err)
	}
}

func TestPostgresUnreleasedBuilds_TheDueQueryCanReadTheDueIndex(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	tx := dbtest.TxOn(t.Context(), t, pool)
	if _, err := tx.Exec(t.Context(), `SET LOCAL enable_seqscan = off`); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

	rows, err := tx.Query(t.Context(), "EXPLAIN "+persistence.DueBuildSQL, now, now.Add(-30*24*time.Hour))
	if err != nil {
		t.Fatalf("EXPLAIN the due query: %v", err)
	}
	var plan []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		plan = append(plan, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	if text := strings.Join(plan, "\n"); !strings.Contains(text, "search_unreleased_artists_due") {
		t.Errorf("plan =\n%s\nwant the due query to read search_unreleased_artists_due", text)
	}
}
