package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/core"
	"altune/api/shared/dbtest"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	lastMigrationBeforeTheTextTrackIDDrop = "100_download_jobs_fault_streak_check_validate.sql"
	textTrackIDDrop                       = "101_download_drop_text_track_id.sql"
)

func columnExists(t *testing.T, pool *pgxpool.Pool, table, column string) bool {
	t.Helper()
	var exists bool
	if err := pool.QueryRow(t.Context(), `
		SELECT EXISTS (SELECT 1 FROM pg_attribute
			WHERE attrelid = to_regclass($1) AND attname = $2 AND attnum > 0 AND NOT attisdropped)`, table, column).Scan(&exists); err != nil {
		t.Fatalf("look up %s.%s: %v", table, column, err)
	}
	return exists
}

func triggerExists(t *testing.T, pool *pgxpool.Pool, table, trigger string) bool {
	t.Helper()
	var exists bool
	if err := pool.QueryRow(t.Context(),
		`SELECT EXISTS (SELECT 1 FROM pg_trigger WHERE tgrelid = to_regclass($1) AND tgname = $2)`, table, trigger).Scan(&exists); err != nil {
		t.Fatalf("look up the trigger %s: %v", trigger, err)
	}
	return exists
}

func functionExists(t *testing.T, pool *pgxpool.Pool, function string) bool {
	t.Helper()
	var exists bool
	if err := pool.QueryRow(t.Context(),
		`SELECT EXISTS (SELECT 1 FROM pg_proc WHERE proname = $1 AND pronamespace = to_regnamespace(current_schema()))`, function).Scan(&exists); err != nil {
		t.Fatalf("look up the function %s: %v", function, err)
	}
	return exists
}

func primaryKeyColumns(t *testing.T, pool *pgxpool.Pool, table string) (string, []string) {
	t.Helper()
	var name string
	var columns []string
	if err := pool.QueryRow(t.Context(), `
		SELECT c.conname, array_agg(a.attname ORDER BY k.ord)
		FROM pg_constraint c
		CROSS JOIN LATERAL unnest(c.conkey) WITH ORDINALITY AS k(attnum, ord)
		JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = k.attnum
		WHERE c.conrelid = to_regclass($1) AND c.contype = 'p'
		GROUP BY c.conname`, table).Scan(&name, &columns); err != nil {
		t.Fatalf("read the primary key of %s: %v", table, err)
	}
	return name, columns
}

func TestTextTrackIDDrop_RemovesTheTextIDItsTriggersAndNeedsPending(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)

	for _, column := range [][2]string{{"download_outcomes", "track_id"}, {"download_rejections", "track_id"}, {"download_jobs", "needs_pending"}} {
		if columnExists(t, pool, column[0], column[1]) {
			t.Errorf("%s.%s is still there", column[0], column[1])
		}
	}
	for _, trigger := range [][2]string{{"download_outcomes", "download_outcomes_fill_text_track_id"}, {"download_rejections", "download_rejections_fill_text_track_id"}} {
		if triggerExists(t, pool, trigger[0], trigger[1]) {
			t.Errorf("the trigger %s is still on %s", trigger[1], trigger[0])
		}
	}
	if functionExists(t, pool, "download_fill_text_track_id") {
		t.Error("download_fill_text_track_id() is still there")
	}
	if name, columns := primaryKeyColumns(t, pool, "download_rejections"); name != "download_rejections_pkey" || !slices.Equal(columns, []string{"track_uuid", "source_key"}) {
		t.Errorf("download_rejections primary key = %s %v, want download_rejections_pkey (track_uuid, source_key)", name, columns)
	}
}

func TestTextTrackIDDrop_KeepsEveryRowAndTheRejectionKeyStillRefusesADuplicate(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, lastMigrationBeforeTheTextTrackIDDrop)
	ctx := t.Context()
	track := insertFailedTrack(t, pool).ID
	outcomes, rejections := persistence.NewPostgresOutcomeStore(pool), persistence.NewPostgresRejectionStore(pool)
	if err := outcomes.Record(ctx, core.AcquisitionOutcome{TrackID: track, Outcome: "failed", Reason: "no_match", ElapsedMs: 1}); err != nil {
		t.Fatalf("record an outcome before the drop: %v", err)
	}
	if err := rejections.Record(ctx, []core.CandidateRejectionRecord{{TrackID: track, SourceKey: "source-a", Reason: "no_match"}}); err != nil {
		t.Fatalf("record a rejection before the drop: %v", err)
	}

	dbtest.RunMigration(t, pool, textTrackIDDrop)

	if err := outcomes.Record(ctx, core.AcquisitionOutcome{TrackID: track, Outcome: "failed", Reason: "no_match", ElapsedMs: 2}); err != nil {
		t.Errorf("record an outcome with no trigger to fill a text id = %v, want nil", err)
	}
	if err := rejections.Record(ctx, []core.CandidateRejectionRecord{{TrackID: track, SourceKey: "source-a", Reason: "duration"}}); err != nil {
		t.Errorf("record the same rejection again = %v, want the upsert on the new key", err)
	}
	var outcomeRows, rejectionRows int
	var reason string
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM download_outcomes WHERE track_uuid = $1),
		(SELECT count(*) FROM download_rejections WHERE track_uuid = $1),
		(SELECT reason FROM download_rejections WHERE track_uuid = $1)`, track.UUID()).Scan(&outcomeRows, &rejectionRows, &reason); err != nil {
		t.Fatalf("count the rows: %v", err)
	}
	if outcomeRows != 2 || rejectionRows != 1 || reason != "duration" {
		t.Errorf("outcomes, rejections, reason = %d, %d, %q, want 2, 1, duration: the old rows kept and the rejection updated", outcomeRows, rejectionRows, reason)
	}
	_, err := pool.Exec(ctx, `INSERT INTO download_rejections (track_uuid, source_key, reason) VALUES ($1, 'source-a', 'no_match')`, track.UUID())
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != "download_rejections_pkey" {
		t.Errorf("a second rejection of the same track and source = %v, want a violation of download_rejections_pkey", err)
	}
}

func TestTextTrackIDDrop_RunsTwiceAndEndsWithTheSameKey(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, lastMigrationBeforeTheTextTrackIDDrop)
	track := insertFailedTrack(t, pool).ID
	if err := persistence.NewPostgresRejectionStore(pool).Record(t.Context(), []core.CandidateRejectionRecord{{TrackID: track, SourceKey: "source-a", Reason: "no_match"}}); err != nil {
		t.Fatalf("record a rejection before the drop: %v", err)
	}

	dbtest.RunMigration(t, pool, textTrackIDDrop)
	dbtest.RunMigration(t, pool, textTrackIDDrop)

	if name, columns := primaryKeyColumns(t, pool, "download_rejections"); name != "download_rejections_pkey" || !slices.Equal(columns, []string{"track_uuid", "source_key"}) {
		t.Errorf("after a second run the primary key = %s %v, want download_rejections_pkey (track_uuid, source_key)", name, columns)
	}
	var indexes, rows int
	if err := pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM pg_index WHERE indrelid = to_regclass('download_rejections') AND indisunique),
		(SELECT count(*) FROM download_rejections WHERE track_uuid = $1)`, track.UUID()).Scan(&indexes, &rows); err != nil {
		t.Fatalf("count the unique indexes and rows: %v", err)
	}
	if indexes != 1 || rows != 1 {
		t.Errorf("unique indexes, rows = %d, %d, want 1, 1: the second run leaves no spare index and loses no row", indexes, rows)
	}
}
