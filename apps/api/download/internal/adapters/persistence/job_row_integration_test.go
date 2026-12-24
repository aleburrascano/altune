package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/core"
	"altune/api/shared/dbtest"
	"reflect"
	"slices"
	"strings"
	"testing"

	sharedids "altune/api/shared/ids"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresJobQueue_ADeletedTrackTakesItsJobRowWithIt(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	track := insertFailedTrack(t, pool)
	if err := queue.Enqueue(ctx, track.ID, core.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue = %v", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM tracks WHERE id = $1`, track.ID.UUID()); err != nil {
		t.Fatalf("delete the track: %v", err)
	}

	var rows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM download_jobs WHERE track_id = $1`, track.ID.UUID()).Scan(&rows); err != nil {
		t.Fatalf("count job rows: %v", err)
	}
	if rows != 0 {
		t.Errorf("job rows for a deleted track = %d, want 0", rows)
	}
}

func TestPostgresJobQueue_AJobRowRefusesANegativeAttemptCount(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	track := insertFailedTrack(t, pool)

	for _, column := range []string{"attempts", "run_attempts"} {
		_, err := pool.Exec(t.Context(), `UPDATE download_jobs SET `+column+` = -1 WHERE track_id = $1`, track.ID.UUID())
		if err == nil || !strings.Contains(err.Error(), "download_jobs_"+column+"_check") {
			t.Errorf("%s = -1: %v, want the download_jobs_%s_check refusal", column, err, column)
		}
	}
}

type storedUpgradeState struct {
	columnsSet   []string
	rejectedKeys []string
}

func upgradeStateOf(t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId) storedUpgradeState {
	t.Helper()
	var state storedUpgradeState
	if err := pool.QueryRow(t.Context(), `
		SELECT s.rejected_source_keys,
			ARRAY(SELECT key FROM jsonb_each(to_jsonb(s) - 'track_id' - 'rejected_source_keys') WHERE jsonb_typeof(value) <> 'null' ORDER BY key)
		FROM download_upgrade_state s WHERE s.track_id = $1`, id.UUID()).Scan(&state.rejectedKeys, &state.columnsSet); err != nil {
		t.Fatalf("read the upgrade state: %v", err)
	}
	return state
}

func TestPostgresUpgradeStore_TheStateOwnsTheBookkeepingKeysAndLeavesTheLedgerAlone(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	ctx := t.Context()

	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: &core.AcquisitionEvidence{Grade: core.GradeC, SourceKbps: 96}, sourceURL: sourceURL("state")})

	if _, err := store.NoteAttempt(ctx, id, core.UpgradeAttempt{RejectedSourceKey: "yt:bad", CountsAsTry: true}); err != nil {
		t.Fatalf("NoteAttempt = %v", err)
	}
	if err := store.GiveUp(ctx, id, 4, "nothing better"); err != nil {
		t.Fatalf("GiveUp = %v", err)
	}
	if _, err := store.NoteInPlaceError(ctx, id); err != nil {
		t.Fatalf("NoteInPlaceFailure = %v", err)
	}

	state := upgradeStateOf(t, pool, id)
	if !slices.Equal(state.rejectedKeys, []string{"yt:bad"}) {
		t.Errorf("rejected_source_keys = %v, want [yt:bad]", state.rejectedKeys)
	}
	wantSet := []string{"best_available_at", "best_available_generation", "best_available_reason", "in_place_failures", "upgrade_last_outcome", "upgrade_tried_at", "upgrade_tries"}
	if !slices.Equal(state.columnsSet, wantSet) {
		t.Errorf("progress columns set = %v, want %v", state.columnsSet, wantSet)
	}

	evidence, err := persistence.NewPostgresAcquisitionEvidence(pool).Evidence(ctx, id)
	if err != nil {
		t.Fatalf("read the acquisition evidence: %v", err)
	}
	if want := (core.AcquisitionEvidence{Grade: core.GradeC, SourceKbps: 96}); !reflect.DeepEqual(evidence, want) {
		t.Errorf("acquisition evidence = %+v, want %+v untouched: the state is the only home of the bookkeeping", evidence, want)
	}
}
