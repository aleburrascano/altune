package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/core"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	lastMigrationBeforeTheContract = "088_download_jobs_attempts_checks_validate.sql"
	rowsPerID                      = 1500
)

var trackUUIDContract = []string{
	"089_download_track_uuid_backfill_again.sql",
	"090_download_track_uuid_not_null_checks.sql",
	"091_download_track_uuid_not_null_checks_validate.sql",
	"092_download_track_uuid_set_not_null.sql",
	"093_download_rejections_track_uuid_source_key_index.sql",
	"094_download_fill_text_track_id.sql",
	"095_download_rejections_drop_track_uuid_index.sql",
}

const oldVersionRecordOutcomeSQL = `
INSERT INTO download_outcomes (
	track_id, track_uuid, outcome, reason, elapsed_ms, stage_ms,
	source_host, source_format_id, source_codec, source_kbps, stored_bytes, stored_codec,
	job_kind, run, provenance, confidence, source_key, target_seconds, measured_seconds)
SELECT $1::text, t.id, $2::text, $3::text, $4::bigint, $5::jsonb, $6::text, $7::text, $8::text,
	NULLIF($9::int, 0), NULLIF($10::bigint, 0), $11::text,
	$12::text, NULLIF($13::int, 0), $14::text, NULLIF($15::double precision, 0), $16::text,
	NULLIF($17::double precision, 0), NULLIF($18::double precision, 0)
FROM library_track_acquisition t
WHERE t.id = $19
FOR KEY SHARE OF t`

const oldVersionRecordRejectionsSQL = `
INSERT INTO download_rejections (track_id, track_uuid, source_key, reason, detail, expected_seconds, reference_mbid, rejected_at)
SELECT u.track_id, t.id, u.source_key, u.reason, u.detail, u.expected_seconds, u.reference_mbid, now()
FROM unnest($1::text[], $2::text[], $3::text[], $4::text[], $5::double precision[], $6::text[], $7::uuid[])
	AS u(track_id, source_key, reason, detail, expected_seconds, reference_mbid, track_uuid)
JOIN library_track_acquisition t ON t.id = u.track_uuid
FOR KEY SHARE OF t
ON CONFLICT (track_id, source_key) DO UPDATE
	SET track_uuid = EXCLUDED.track_uuid,
		reason = EXCLUDED.reason,
		detail = EXCLUDED.detail,
		expected_seconds = EXCLUDED.expected_seconds,
		reference_mbid = EXCLUDED.reference_mbid,
		rejected_at = EXCLUDED.rejected_at`

func applyTrackUUIDContract(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	for _, migration := range trackUUIDContract {
		dbtest.RunMigration(t, pool, migration)
	}
}

func TestTrackUUIDContract_LinksRowsOfLiveTracksAndDeletesTheRest(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, lastMigrationBeforeTheContract)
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

	applyTrackUUIDContract(t, pool)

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

func TestTrackUUIDContract_RefusesARowWithNoTrackLink(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, lastMigrationBeforeTheContract)
	applyTrackUUIDContract(t, pool)
	track := insertFailedTrack(t, pool).ID

	for _, insert := range []string{
		`INSERT INTO download_outcomes (track_id, outcome, elapsed_ms) VALUES ($1, 'failed', 1)`,
		`INSERT INTO download_rejections (track_id, source_key, reason) VALUES ($1, 'source-a', 'no_match')`,
	} {
		if _, err := pool.Exec(t.Context(), insert, track.String()); err == nil {
			t.Errorf("%s with no track_uuid = nil, want a not-null violation", insert)
		}
	}
}

func TestTrackUUIDContract_RefusesASecondRejectionOfTheSameTrackAndSource(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, lastMigrationBeforeTheContract)
	applyTrackUUIDContract(t, pool)
	track := insertFailedTrack(t, pool).ID
	insert := `INSERT INTO download_rejections (track_id, track_uuid, source_key, reason) VALUES ($1, $2, 'source-a', 'no_match')`

	if _, err := pool.Exec(t.Context(), insert, track.String(), track.UUID()); err != nil {
		t.Fatalf("first rejection = %v, want nil", err)
	}
	if _, err := pool.Exec(t.Context(), insert, strings.ToUpper(track.String()), track.UUID()); err == nil {
		t.Error("a second rejection of the same track and source under another text id = nil, want a unique violation")
	}
}

func TestTrackUUIDContract_TheOldVersionsWritesStillLand(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, lastMigrationBeforeTheContract)
	applyTrackUUIDContract(t, pool)
	ctx := t.Context()
	track := insertFailedTrack(t, pool).ID
	rejections := persistence.NewPostgresRejectionStore(pool)
	if err := rejections.Record(ctx, []core.CandidateRejectionRecord{{TrackID: track, SourceKey: "source-a", Reason: "no_match"}}); err != nil {
		t.Fatalf("the new version's Record = %v, want nil", err)
	}

	if _, err := pool.Exec(ctx, oldVersionRecordOutcomeSQL, track.String(), "failed", "no_match", int64(1), nil,
		"", "", "", 0, int64(0), "", "acquire", 0, "", 0.0, "", 0.0, 0.0, track.UUID()); err != nil {
		t.Errorf("the old version's outcome write = %v, want nil", err)
	}
	if _, err := pool.Exec(ctx, oldVersionRecordRejectionsSQL, []string{track.String()}, []string{"source-a"}, []string{"duration"},
		[]string{""}, []float64{0}, []string{""}, []any{track.UUID()}); err != nil {
		t.Fatalf("the old version's rejection upsert over the new version's row = %v, want nil", err)
	}

	var textID, reason string
	if err := pool.QueryRow(ctx, `SELECT track_id, reason FROM download_rejections WHERE track_uuid = $1 AND source_key = 'source-a'`, track.UUID()).Scan(&textID, &reason); err != nil {
		t.Fatalf("read the rejection: %v", err)
	}
	if textID != track.String() || reason != "duration" {
		t.Errorf("rejection = (%q, %q), want the text id filled as %q and the old version's reason", textID, reason, track.String())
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
