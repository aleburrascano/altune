package persistence_test

import (
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	trackUUIDBackfill = "085_download_track_uuid_backfill.sql"
	rowsPerID         = 1500
)

func TestTrackUUIDBackfill_LinksRowsOfLiveTracksAndDeletesTheRest(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	live, uppercased, alreadyLinked := insertFailedTrack(t, pool).ID, insertFailedTrack(t, pool).ID, insertFailedTrack(t, pool).ID
	cases := []struct {
		name, textID string
		track        ids.TrackId
		kept         int
	}{
		{"a live track", live.String(), live, rowsPerID},
		{"a live track under its uppercase id", strings.ToUpper(uppercased.String()), uppercased, rowsPerID},
		{"a track linked before the run", alreadyLinked.String(), alreadyLinked, rowsPerID},
		{"a track that is gone", ids.Real().String(), ids.TrackId{}, 0},
		{"an id that is no uuid", "not-a-uuid", ids.TrackId{}, 0},
	}
	for _, tc := range cases {
		seedUnlinkedRows(t, pool, tc.textID)
	}
	tables := []string{"download_outcomes", "download_rejections"}
	for _, table := range tables {
		if _, err := pool.Exec(t.Context(), `UPDATE `+table+` SET track_uuid = $1 WHERE track_id = $2`, alreadyLinked.UUID(), alreadyLinked.String()); err != nil {
			t.Fatalf("link the rows of %s: %v", table, err)
		}
	}

	dbtest.RunMigration(t, pool, trackUUIDBackfill)

	for _, table := range tables {
		for _, tc := range cases {
			t.Run(table+" of "+tc.name, func(t *testing.T) {
				rows, linked := countRows(t, pool, trackRows{table, tc.textID, tc.track})
				if rows != tc.kept || linked != tc.kept {
					t.Errorf("%d rows left, %d linked to the track, want %d of each", rows, linked, tc.kept)
				}
			})
		}
	}
}

type trackRows struct {
	table, textID string
	track         ids.TrackId
}

func countRows(t *testing.T, pool *pgxpool.Pool, of trackRows) (rows, linked int) {
	t.Helper()
	if err := pool.QueryRow(t.Context(),
		`SELECT count(*), count(*) FILTER (WHERE track_uuid = $2) FROM `+of.table+` WHERE track_id = $1`, of.textID, of.track.UUID()).Scan(&rows, &linked); err != nil {
		t.Fatalf("count the rows of %s: %v", of.textID, err)
	}
	return rows, linked
}

func seedUnlinkedRows(t *testing.T, pool *pgxpool.Pool, textID string) {
	t.Helper()
	for _, insert := range []string{
		`INSERT INTO download_outcomes (track_id, outcome, elapsed_ms) SELECT $1::text, 'failed', 1 FROM generate_series(1, $2)`,
		`INSERT INTO download_rejections (track_id, source_key, reason) SELECT $1::text, 'source-' || g, 'no_match' FROM generate_series(1, $2) g`,
	} {
		if _, err := pool.Exec(t.Context(), insert, textID, rowsPerID); err != nil {
			t.Fatalf("seed the rows of %s: %v", textID, err)
		}
	}
}
