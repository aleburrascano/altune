package persistence_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"altune/api/shared/timingtest"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	sharedids "altune/api/shared/ids"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type readyTrackSpec struct {
	evidence  string
	state     *core.UpgradeProgress
	sourceURL *string
}

func insertUpgradableTrack(ctx context.Context, t *testing.T, pool *pgxpool.Pool, spec readyTrackSpec) sharedids.TrackId {
	t.Helper()
	id := sharedids.TrackIdFromUUID(sharedids.Real())
	var evidence any
	state := spec.state
	if spec.evidence != "" {
		evidence = spec.evidence
		state = cmp.Or(state, &core.UpgradeProgress{})
	}
	_, err := pool.Exec(ctx,
		`INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status, audio_ref, audio_source_url, acquisition_evidence)
		 VALUES ($1, $2, 'Blinding Lights', 'The Weeknd', 'After Hours', $3, 'ready', $4, $5, $6::jsonb)`,
		id.UUID(), sharedids.Real(), sharedids.Real().String(), "u/"+id.String()+".mp3", spec.sourceURL, evidence)
	if err != nil {
		t.Fatalf("insert ready track: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContextOf(ctx, t), `DELETE FROM tracks WHERE id = $1`, id.UUID())
	})
	if state != nil {
		insertUpgradeProgress(ctx, t, pool, id, *state)
	}
	return id
}

const insertUpgradeProgressSQL = `
INSERT INTO download_upgrade_state AS s (track_id, upgrade_tried_at, upgrade_tries, upgrade_last_outcome,
	best_available_generation, best_available_reason, best_available_at,
	in_place_generation, in_place_at, in_place_basis, in_place_bit_error_rate, in_place_failures)
VALUES ($1, $2, NULLIF($3::bigint, 0), NULLIF($4::text, ''),
	NULLIF($5::bigint, 0), NULLIF($6::text, ''), $7,
	NULLIF($8::bigint, 0), $9, NULLIF($10::text, ''), NULLIF($11::float8, 0), NULLIF($12::bigint, 0))
ON CONFLICT (track_id) DO UPDATE SET
	upgrade_tried_at = EXCLUDED.upgrade_tried_at, upgrade_tries = EXCLUDED.upgrade_tries,
	upgrade_last_outcome = EXCLUDED.upgrade_last_outcome,
	best_available_generation = EXCLUDED.best_available_generation, best_available_reason = EXCLUDED.best_available_reason,
	best_available_at = EXCLUDED.best_available_at,
	in_place_generation = EXCLUDED.in_place_generation, in_place_at = EXCLUDED.in_place_at, in_place_basis = EXCLUDED.in_place_basis,
	in_place_bit_error_rate = EXCLUDED.in_place_bit_error_rate, in_place_failures = EXCLUDED.in_place_failures`

func timeOrNull(at time.Time) *time.Time {
	if at.IsZero() {
		return nil
	}
	return &at
}

func insertUpgradeProgress(ctx context.Context, t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId, p core.UpgradeProgress) {
	t.Helper()
	if _, err := pool.Exec(ctx, insertUpgradeProgressSQL, id.UUID(),
		timeOrNull(p.TriedAt), p.Tries, p.LastOutcome,
		p.BestAvailableGeneration, p.BestAvailableReason, timeOrNull(p.BestAvailableAt),
		p.InPlaceGeneration, timeOrNull(p.InPlaceAt), p.InPlaceBasis, p.InPlaceBitErrorRate, p.InPlaceFailures); err != nil {
		t.Fatalf("insert upgrade progress: %v", err)
	}
}

func sourceURL(id string) *string {
	url := "https://www.youtube.com/watch?v=" + id
	return &url
}

func evidenceOf(g core.Grade) string {
	return string(downloadtest.StoredEvidence(core.AcquisitionEvidence{Grade: g}))
}

func lowBitrateEvidence(format core.SourceFormat) string {
	return string(downloadtest.StoredEvidence(core.AcquisitionEvidence{Grade: core.GradeA, SourceFormatID: format.ID, SourceKbps: format.Kbps}))
}

func selectionOf(limit int) core.UpgradeSelection {
	return core.UpgradeSelection{Limit: limit, Generation: core.PipelineGeneration, RetryAfter: time.Hour, MaxQueued: 10, Upgradable: contracttest.Rules{}.Upgradable()}
}

func candidatesOf(t *testing.T, store *persistence.PostgresUpgradeStore, selection core.UpgradeSelection) []core.UpgradeCandidate {
	t.Helper()
	selection.Limit = 1000
	candidates, err := store.Candidates(t.Context(), selection)
	if err != nil {
		t.Fatalf("Candidates: %v", err)
	}
	return candidates
}

func among(candidates []core.UpgradeCandidate, mine ...sharedids.TrackId) []sharedids.TrackId {
	var ids []sharedids.TrackId
	for _, c := range candidates {
		if slices.Contains(mine, c.TrackID) {
			ids = append(ids, c.TrackID)
		}
	}
	return ids
}

func TestPostgresUpgradeStore_CandidatesAreWorstGradeFirstAndNeverTheGradeA(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)

	b := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("B"), sourceURL: sourceURL("bbbb")})
	f := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("F"), sourceURL: sourceURL("ffff")})
	c := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("C"), sourceURL: sourceURL("cccc")})
	d := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("D"), sourceURL: sourceURL("dddd")})
	a := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("A"), sourceURL: sourceURL("aaaa")})

	got := among(candidatesOf(t, store, selectionOf(10)), a, b, c, d, f)

	want := []sharedids.TrackId{f, d, c, b}
	if !slices.Equal(got, want) {
		t.Errorf("candidates = %v, want worst first F, D, C, B and no grade A: %v", got, want)
	}
}

func TestPostgresUpgradeStore_WithinAGradeTheNeverTriedComeFirstThenTheLongestWaiting(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	now := clock.Now()
	triedAgo := func(ago time.Duration) *core.UpgradeProgress {
		return &core.UpgradeProgress{TriedAt: now.Add(-ago), Tries: 1}
	}

	triedTwoDaysAgo := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("D"), state: triedAgo(48 * time.Hour), sourceURL: sourceURL("two-days")})
	neverTried := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("D"), sourceURL: sourceURL("never")})
	triedThreeDaysAgo := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("D"), state: triedAgo(72 * time.Hour), sourceURL: sourceURL("three-days")})

	got := among(candidatesOf(t, store, selectionOf(10)), triedTwoDaysAgo, neverTried, triedThreeDaysAgo)

	if want := []sharedids.TrackId{neverTried, triedThreeDaysAgo, triedTwoDaysAgo}; !slices.Equal(got, want) {
		t.Errorf("candidates of one grade = %v, want the never-tried track, then the one tried three days ago, then two days ago: %v", got, want)
	}
}

func TestPostgresUpgradeStore_ATrackWithNoGradeIsPickedAsGradeD(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)

	ungraded := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{sourceURL: sourceURL("none")})

	got := among(candidatesOf(t, store, selectionOf(10)), ungraded)

	if !slices.Equal(got, []sharedids.TrackId{ungraded}) {
		t.Errorf("candidates = %v, want the ungraded track", got)
	}
}

func TestPostgresUpgradeStore_AUserUploadIsNeverACandidate(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)

	noSource := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("F"), sourceURL: nil})
	empty := ""
	emptySource := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("F"), sourceURL: &empty})
	fromSource := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("F"), sourceURL: sourceURL("real")})

	got := among(candidatesOf(t, store, selectionOf(10)), noSource, emptySource, fromSource)

	if !slices.Equal(got, []sharedids.TrackId{fromSource}) {
		t.Errorf("candidates = %v, want only the track that came from a source", got)
	}
}

func uploadsIncluded() core.UpgradeSelection {
	selection := selectionOf(10)
	selection.CheckInPlace = true
	return selection
}

func TestPostgresUpgradeStore_UnverifiedUserUploadsAreCandidatesOnlyWhenAsked(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)

	unverified := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("D")})
	verified := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("D"), state: inPlaceStateOf(core.PipelineGeneration)})
	graded := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("A_user")})

	if got := among(candidatesOf(t, store, selectionOf(10)), unverified, verified, graded); len(got) != 0 {
		t.Errorf("candidates = %v, want no user upload unless uploads are asked for", got)
	}
	got := among(candidatesOf(t, store, uploadsIncluded()), unverified, verified, graded)
	if !slices.Equal(got, []sharedids.TrackId{unverified}) {
		t.Errorf("candidates = %v, want only the upload not yet checked this generation", got)
	}
}

func TestPostgresUpgradeStore_AGradeAUserTrackIsNeverACandidate(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)

	aUser := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("A_user"), sourceURL: sourceURL("mine")})

	if got := among(candidatesOf(t, store, uploadsIncluded()), aUser); len(got) != 0 {
		t.Errorf("candidates = %v, want none: A_user is the top grade", got)
	}
}

func TestPostgresUpgradeStore_NoteInPlaceFailureCountsAndMakesTheTrackWaitItsTurn(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("C"), sourceURL: sourceURL("art")})

	first, err := store.NoteInPlaceError(t.Context(), id)
	if err != nil {
		t.Fatalf("NoteInPlaceFailure: %v", err)
	}
	second, err := store.NoteInPlaceError(t.Context(), id)
	if err != nil {
		t.Fatalf("NoteInPlaceFailure: %v", err)
	}

	if first != 1 || second != 2 {
		t.Errorf("failures = %d, %d, want 1, 2", first, second)
	}
	if got := among(candidatesOf(t, store, selectionOf(10)), id); len(got) != 0 {
		t.Errorf("candidates = %v, want the track to wait out the retry delay", got)
	}
}

func TestPostgresUpgradeStore_AFileThatIsNotReadyIsNeverACandidate(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)

	failed := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("F"), sourceURL: sourceURL("gone")})
	if _, err := pool.Exec(t.Context(), `UPDATE tracks SET acquisition_status = 'failed' WHERE id = $1`, failed.UUID()); err != nil {
		t.Fatalf("fail track: %v", err)
	}

	if got := among(candidatesOf(t, store, selectionOf(10)), failed); len(got) != 0 {
		t.Errorf("candidates = %v, want none for a track with no playable file", got)
	}
}

func TestPostgresUpgradeStore_ATrackGivenUpOnWaitsForTheNextGeneration(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("D"), sourceURL: sourceURL("stuck")})

	if err := store.GiveUp(t.Context(), id, core.PipelineGeneration, "the extended mix exists only on a promo channel"); err != nil {
		t.Fatalf("GiveUp: %v", err)
	}

	if got := among(candidatesOf(t, store, selectionOf(10)), id); len(got) != 0 {
		t.Errorf("candidates in the same generation = %v, want none", got)
	}
	next := selectionOf(10)
	next.Generation = core.PipelineGeneration + 1
	if got := among(candidatesOf(t, store, next), id); !slices.Equal(got, []sharedids.TrackId{id}) {
		t.Errorf("candidates after the generation bump = %v, want the track again", got)
	}
	var reason string
	if err := pool.QueryRow(t.Context(),
		`SELECT best_available_reason FROM download_upgrade_state WHERE track_id = $1`, id.UUID()).Scan(&reason); err != nil {
		t.Fatalf("read reason: %v", err)
	}
	if reason != "the extended mix exists only on a promo channel" {
		t.Errorf("best_available_reason = %q, want the written reason", reason)
	}
}

func TestPostgresUpgradeStore_ATrackTriedRecentlyWaitsBeforeItsNextTry(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	tried := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("F"), sourceURL: sourceURL("tried")})
	fresh := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("D"), sourceURL: sourceURL("fresh")})

	if _, err := store.NoteAttempt(t.Context(), tried, core.UpgradeAttempt{}); err != nil {
		t.Fatalf("NoteAttempt: %v", err)
	}

	if got := among(candidatesOf(t, store, selectionOf(10)), tried, fresh); !slices.Equal(got, []sharedids.TrackId{fresh}) {
		t.Errorf("candidates = %v, want the untried track while the tried one waits", got)
	}
}

func TestPostgresUpgradeStore_NoCandidatesWhileTheUpgradeQueueIsFull(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	queued := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("F"), sourceURL: sourceURL("queued")})
	waiting := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("D"), sourceURL: sourceURL("waiting")})
	if err := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool}).Enqueue(t.Context(), queued, core.JobKindUpgrade, 0); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}
	full := selectionOf(10)
	full.MaxQueued = 1

	if got := among(candidatesOf(t, store, full), queued, waiting); len(got) != 0 {
		t.Errorf("candidates = %v, want none while the queue holds its maximum", got)
	}
}

func TestPostgresUpgradeStore_NoteAttemptCountsTriesAndRemembersTheRejectedSource(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("D"), sourceURL: sourceURL("current")})
	ctx := t.Context()

	first, err := store.NoteAttempt(ctx, id, core.UpgradeAttempt{RejectedSourceKey: "youtube:aaa", CountsAsTry: true})
	if err != nil {
		t.Fatalf("NoteAttempt: %v", err)
	}
	second, err := store.NoteAttempt(ctx, id, core.UpgradeAttempt{RejectedSourceKey: "youtube:aaa", CountsAsTry: true})
	if err != nil {
		t.Fatalf("NoteAttempt: %v", err)
	}
	uncounted, err := store.NoteAttempt(ctx, id, core.UpgradeAttempt{RejectedSourceKey: "youtube:bbb"})
	if err != nil {
		t.Fatalf("NoteAttempt: %v", err)
	}

	if first != 1 || second != 2 || uncounted != 2 {
		t.Errorf("tries = %d, %d, %d, want 1, 2, 2 (an uncounted attempt leaves the count alone)", first, second, uncounted)
	}
	var keys []string
	var grade string
	if err := pool.QueryRow(ctx, `SELECT s.rejected_source_keys, t.acquisition_evidence->>'grade' FROM tracks t JOIN download_upgrade_state s ON s.track_id = t.id WHERE t.id = $1`, id.UUID()).Scan(&keys, &grade); err != nil {
		t.Fatalf("read track: %v", err)
	}
	if !slices.Equal(keys, []string{"youtube:aaa", "youtube:bbb"}) {
		t.Errorf("rejected_source_keys = %v, want each source once", keys)
	}
	if grade != "D" {
		t.Errorf("grade = %q, want the stored grade kept", grade)
	}
}

func TestPostgresUpgradeStore_RejectedSourceKeysKeepTheNewestTwentyFive(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("D"), sourceURL: sourceURL("current")})

	for i := range 27 {
		attempt := core.UpgradeAttempt{RejectedSourceKey: core.SourceKey(fmt.Sprintf("youtube:%02d", i))}
		if _, err := store.NoteAttempt(t.Context(), id, attempt); err != nil {
			t.Fatalf("NoteAttempt: %v", err)
		}
	}

	var keys []string
	if err := pool.QueryRow(t.Context(), `SELECT rejected_source_keys FROM download_upgrade_state WHERE track_id = $1`, id.UUID()).Scan(&keys); err != nil {
		t.Fatalf("read keys: %v", err)
	}
	if len(keys) != 25 || keys[0] != "youtube:02" || keys[24] != "youtube:26" {
		t.Errorf("rejected_source_keys = %v, want the newest 25 (02 to 26)", keys)
	}
}

func inPlaceStateOf(inPlaceGeneration int) *core.UpgradeProgress {
	return &core.UpgradeProgress{InPlaceGeneration: inPlaceGeneration}
}

func TestPostgresUpgradeStore_ATrackGradedBestAvailableIsNeverACandidate(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)

	bestAvailable := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("best_available"), sourceURL: sourceURL("leak")})
	unchecked := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("best_available"), state: inPlaceStateOf(0), sourceURL: sourceURL("leak2")})
	worst := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("F"), sourceURL: sourceURL("ffff")})

	for name, selection := range map[string]core.UpgradeSelection{"plain": selectionOf(10), "with unverified": uploadsIncluded()} {
		got := among(candidatesOf(t, store, selection), bestAvailable, unchecked, worst)
		if !slices.Equal(got, []sharedids.TrackId{worst}) {
			t.Errorf("%s: candidates = %v, want only the F track: best_available is not on the ladder and sorts above F as text", name, got)
		}
	}
}

func TestPostgresUpgradeStore_AGradeATrackIsACandidateOnlyWhenNotYetJudgedThisGenerationAndAsked(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)

	unjudged := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("A"), state: inPlaceStateOf(0), sourceURL: sourceURL("old")})
	staleJudgement := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("A"), state: inPlaceStateOf(core.PipelineGeneration - 1), sourceURL: sourceURL("stale")})
	judged := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("A"), state: inPlaceStateOf(core.PipelineGeneration), sourceURL: sourceURL("fresh")})

	if got := among(candidatesOf(t, store, selectionOf(10)), unjudged, staleJudgement, judged); len(got) != 0 {
		t.Errorf("candidates = %v, want no grade A unless the in-place check is asked for", got)
	}
	got := among(candidatesOf(t, store, uploadsIncluded()), unjudged, staleJudgement, judged)
	if len(got) != 2 || !slices.Contains(got, unjudged) || !slices.Contains(got, staleJudgement) {
		t.Errorf("candidates = %v, want the two grade A tracks the current judge has not seen, so a wrong-length A can be repaired", got)
	}
}

func TestUpgradeStore_Candidates_LowBitrateRescue(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)

	muxed := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{
		evidence: lowBitrateEvidence(core.SourceFormat{ID: "18", Kbps: 96}), sourceURL: sourceURL("muxd"),
	})

	audioOnly := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{
		evidence: lowBitrateEvidence(core.SourceFormat{ID: "140", Kbps: 130}), sourceURL: sourceURL("audio"),
	})

	withFloor := selectionOf(10)
	withFloor.LowBitrateFloorKbps = 112
	if got := among(candidatesOf(t, store, withFloor), muxed, audioOnly); !slices.Equal(got, []sharedids.TrackId{muxed}) {
		t.Errorf("candidates at floor 112 = %v, want only the muxed grade-A file %v", got, muxed)
	}
	if got := among(candidatesOf(t, store, selectionOf(10)), muxed, audioOnly); len(got) != 0 {
		t.Errorf("candidates at floor 0 = %v, want none: a zero floor switches the rescue off", got)
	}
}

func TestPostgresUpgradeStore_AnInPlaceRecordWithNoBasisOrRateKeepsTheOnesRecordedBefore(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	ctx := t.Context()
	id := insertUpgradableTrack(ctx, t, pool, readyTrackSpec{evidence: evidenceOf(core.GradeC), sourceURL: sourceURL("keep-basis")})

	if err := store.RecordInPlaceState(ctx, id, core.InPlaceRecord{Generation: 1, Basis: "acoustid", BitErrorRate: 0.06}); err != nil {
		t.Fatalf("RecordInPlaceState with a basis = %v", err)
	}
	if err := store.RecordInPlaceState(ctx, id, core.InPlaceRecord{Generation: 2}); err != nil {
		t.Fatalf("RecordInPlaceState with no basis = %v", err)
	}

	state, err := store.State(ctx, id)
	if err != nil || state.Progress.InPlaceGeneration != 2 || state.Progress.InPlaceBasis != "acoustid" || state.Progress.InPlaceBitErrorRate != 0.06 {
		t.Errorf("State = %+v, %v, want generation 2 with the earlier basis and rate kept", state.Progress, err)
	}
}

func TestPostgresUpgradeStore_StateOfATrackWithNoBookkeepingIsEmpty(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{sourceURL: sourceURL("fresh")})

	state, err := store.State(t.Context(), id)

	if err != nil || state.Progress != (core.UpgradeProgress{}) || len(state.RejectedSourceKeys) != 0 {
		t.Errorf("State = %+v, %v, want empty", state, err)
	}
}

const setProgressColumnsSQL = `
SELECT num_nonnulls(upgrade_tried_at, upgrade_tries, upgrade_last_outcome, best_available_generation, best_available_reason,
	best_available_at, in_place_generation, in_place_at, in_place_basis, in_place_bit_error_rate, in_place_failures)
FROM download_upgrade_state WHERE track_id = $1`

func TestPostgresUpgradeStore_AProgressColumnIsNullUntilWrittenAndAfterAResetAndReadsAsZero(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresUpgradeStore(pool)
	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{sourceURL: sourceURL("never-written")})
	keep := core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"yt:never"}, Evidence: core.KeepEvidence}
	reset := core.UpgradeSettlement{Evidence: core.ResetEvidence}

	for _, step := range []struct {
		name  string
		write func() error
	}{
		{"a settle that writes no progress", func() error { return store.SettleAcquisition(t.Context(), id, core.NoClaim, keep) }},
		{"a reset after a give-up", func() error {
			if err := store.GiveUp(t.Context(), id, 3, "nothing better"); err != nil {
				return errtest.Surface(err)
			}
			return store.SettleAcquisition(t.Context(), id, core.NoClaim, reset)
		}},
	} {
		if err := step.write(); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		var set int
		if err := pool.QueryRow(t.Context(), setProgressColumnsSQL, id.UUID()).Scan(&set); err != nil || set != 0 {
			t.Errorf("after %s, %d progress columns are set (%v), want every one NULL", step.name, set, err)
		}
		if state, err := store.State(t.Context(), id); err != nil || state.Progress != (core.UpgradeProgress{}) {
			t.Errorf("after %s, State = %+v, %v, want the zero progress of a track never tried", step.name, state.Progress, err)
		}
	}
}

func TestPostgresUpgradeStore_SettleAcquisitionAppendsRejectedKeysOnceAndResetsOnlyWhenAsked(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	ctx := t.Context()
	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf(core.GradeC), state: &core.UpgradeProgress{Tries: 3}, sourceURL: sourceURL("settle")})

	if err := store.SettleAcquisition(ctx, id, core.NoClaim, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"yt:a", "yt:a", "", "yt:b"}, Evidence: core.KeepEvidence}); err != nil {
		t.Fatalf("SettleAcquisition: %v", err)
	}
	state, err := store.State(ctx, id)
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if !slices.Equal(state.RejectedSourceKeys, []core.SourceKey{"yt:a", "yt:b"}) || state.Progress.Tries != 3 {
		t.Errorf("state = %+v %v, want each key once and the progress kept", state.Progress, state.RejectedSourceKeys)
	}

	if err := store.SettleAcquisition(ctx, id, core.NoClaim, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"yt:b", "yt:c"}, Evidence: core.ResetEvidence}); err != nil {
		t.Fatalf("SettleAcquisition reset: %v", err)
	}
	state, err = store.State(ctx, id)
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if !slices.Equal(state.RejectedSourceKeys, []core.SourceKey{"yt:a", "yt:b", "yt:c"}) || state.Progress != (core.UpgradeProgress{}) {
		t.Errorf("state = %+v %v, want the keys kept and the upgrade progress reset", state.Progress, state.RejectedSourceKeys)
	}
}

func TestPostgresUpgradeStore_SettleAcquisitionWithNoRejectedKeysStillResetsTheEvidence(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	ctx := t.Context()
	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf(core.GradeC), state: &core.UpgradeProgress{Tries: 3}, sourceURL: sourceURL("nokeys")})

	if err := store.SettleAcquisition(ctx, id, core.NoClaim, core.UpgradeSettlement{Evidence: core.ResetEvidence}); err != nil {
		t.Fatalf("SettleAcquisition with no keys: %v", err)
	}

	state, err := store.State(ctx, id)
	if err != nil || len(state.RejectedSourceKeys) != 0 || state.Progress != (core.UpgradeProgress{}) {
		t.Errorf("state = %+v %v, %v, want no keys and the progress reset", state.Progress, state.RejectedSourceKeys, err)
	}
}

func TestPostgresUpgradeStore_SettleAcquisitionKeepsTheNewestTwentyFive(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{sourceURL: sourceURL("cap")})

	var keys []core.SourceKey
	for i := range 30 {
		keys = append(keys, core.SourceKey(fmt.Sprintf("youtube:%02d", i)))
	}
	if err := store.SettleAcquisition(t.Context(), id, core.NoClaim, core.UpgradeSettlement{RejectedSourceKeys: keys, Evidence: core.KeepEvidence}); err != nil {
		t.Fatalf("SettleAcquisition: %v", err)
	}

	state, err := store.State(t.Context(), id)
	if err != nil || len(state.RejectedSourceKeys) != 25 || state.RejectedSourceKeys[0] != "youtube:05" {
		t.Errorf("state keys = %v, %v, want the newest 25 (05 to 29)", state.RejectedSourceKeys, err)
	}
}

func TestPostgresUpgradeStore_ABookkeepingWriteForATrackThatIsGoneChangesNothing(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	gone := sharedids.TrackIdFromUUID(sharedids.Real())

	if err := store.GiveUp(t.Context(), gone, 1, "gone"); err != nil {
		t.Errorf("GiveUp for a missing track = %v, want nil as before", err)
	}
	var rows int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM download_upgrade_state WHERE track_id = $1`, gone.UUID()).Scan(&rows); err != nil || rows != 0 {
		t.Errorf("state rows = %d, %v, want none", rows, err)
	}
}

func TestPostgresUpgradeStore_BookkeepingWritesRacingATrackDeleteNeverDeadlock(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	ctx := t.Context()

	ops := []struct {
		name string
		run  func(id sharedids.TrackId) error
	}{
		{"note attempt", func(id sharedids.TrackId) error {
			_, err := store.NoteAttempt(ctx, id, core.UpgradeAttempt{RejectedSourceKey: "yt:a", CountsAsTry: true})
			return errtest.Surface(err)
		}},
		{"give up", func(id sharedids.TrackId) error { return store.GiveUp(ctx, id, 1, "nothing better") }},
		{"record in place", func(id sharedids.TrackId) error {
			return store.RecordInPlaceState(ctx, id, core.InPlaceRecord{Generation: 1, Basis: "acoustid", BitErrorRate: 0.1})
		}},
		{"note in-place failure", func(id sharedids.TrackId) error {
			_, err := store.NoteInPlaceError(ctx, id)
			return errtest.Surface(err)
		}},
		{"settle acquisition", func(id sharedids.TrackId) error {
			return store.SettleAcquisition(ctx, id, core.NoClaim, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"yt:b"}, Evidence: core.ResetEvidence})
		}},
	}
	for _, op := range ops {
		t.Run(op.name, func(t *testing.T) {
			for i := 0; i < 30; i++ {
				id := insertUpgradableTrack(ctx, t, pool, readyTrackSpec{evidence: evidenceOf("C"), sourceURL: sourceURL("race")})
				if _, err := store.NoteInPlaceError(ctx, id); err != nil {
					t.Fatalf("seed the state row: %v", err)
				}

				opErr, deleteErr := race(ctx, t, func() error { return op.run(id) }, func() error {
					_, err := pool.Exec(ctx, `DELETE FROM tracks WHERE id = $1`, id.UUID())
					return errtest.Surface(err)
				})

				if isDeadlock(opErr) || deleteErr != nil {
					t.Fatalf("round %d: the write = %v, the delete = %v, want no deadlock and the track deleted", i, opErr, deleteErr)
				}
			}
		})
	}
}

func race(ctx context.Context, t *testing.T, first, second func() error) (firstErr, secondErr error) {
	t.Helper()
	wg := timingtest.NewGroup(t)
	start := make(chan struct{})
	wg.Go(ctx, func() { <-start; firstErr = first() })
	wg.Go(ctx, func() { <-start; secondErr = second() })
	close(start)
	wg.Wait()
	return firstErr, secondErr
}

func isDeadlock(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "40P01"
}

func TestPostgresUpgradeStore_SettleAcquisitionRefusesAStaleClaimAndWritesNothing(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	ctx := t.Context()

	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("C"), sourceURL: sourceURL("stale-claim")})
	if _, err := pool.Exec(ctx, `INSERT INTO download_jobs (track_id, attempts) VALUES ($1, 5) ON CONFLICT (track_id) DO UPDATE SET attempts = EXCLUDED.attempts`, id.UUID()); err != nil {
		t.Fatalf("hold the job at attempt 5: %v", err)
	}

	err := store.SettleAcquisition(ctx, id, 4, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"yt:stale"}, Evidence: core.ResetEvidence})
	if !errors.Is(err, core.ErrLeaseLost) {
		t.Fatalf("SettleAcquisition with claim 4 = %v, want ErrLeaseLost", err)
	}
	if keys := upgradeStateOf(t, pool, id).rejectedKeys; len(keys) != 0 {
		t.Errorf("rejected keys after a refused settle = %v, want none", keys)
	}

	if err := store.SettleAcquisition(ctx, id, 5, core.UpgradeSettlement{RejectedSourceKeys: []core.SourceKey{"yt:fresh"}, Evidence: core.KeepEvidence}); err != nil {
		t.Fatalf("SettleAcquisition with the held claim = %v", err)
	}
	if keys := upgradeStateOf(t, pool, id).rejectedKeys; !slices.Equal(keys, []string{"yt:fresh"}) {
		t.Errorf("rejected keys = %v, want [yt:fresh]", keys)
	}
}

func insertRow(t *testing.T, pool *pgxpool.Pool, row core.UpgradeRow) sharedids.TrackId {
	t.Helper()
	ctx := t.Context()
	id := sharedids.TrackIdFromUUID(sharedids.Real())
	status, audioRef, url := "pending", any(nil), any(nil)
	if row.Ready {
		status = "ready"
	}
	if row.HasAudio {
		audioRef = "u/" + id.String() + ".mp3"
	}
	if row.SourceURL != "" {
		url = row.SourceURL
	}
	trackJSON, err := json.Marshal(trackEvidenceOf(row))
	if err != nil {
		t.Fatalf("encode track evidence: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status, audio_ref, audio_source_url, acquisition_evidence)
		 VALUES ($1, $2, 'Blinding Lights', 'The Weeknd', 'After Hours', $3, $4, $5, $6, $7::jsonb)`,
		id.UUID(), sharedids.Real(), sharedids.Real().String(), status, audioRef, url, string(trackJSON)); err != nil {
		t.Fatalf("insert track: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM tracks WHERE id = $1`, id.UUID()) })
	insertUpgradeProgress(ctx, t, pool, id, upgradeProgressOf(row))
	if !row.JobQueued {
		return id
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO download_jobs (track_id, job_kind, available_at) VALUES ($1, 'acquire', now())
		 ON CONFLICT (track_id) DO UPDATE SET available_at = now()`, id.UUID()); err != nil {
		t.Fatalf("insert queued job: %v", err)
	}
	return id
}

func trackEvidenceOf(row core.UpgradeRow) map[string]any {
	evidence := map[string]any{}
	if row.Grade != "" {
		evidence["grade"] = string(row.Grade)
	}
	if row.SourceFormatID != "" {
		evidence["source_format_id"] = row.SourceFormatID
	}
	if row.SourceKbps != 0 {
		evidence["source_kbps"] = row.SourceKbps
	}
	return evidence
}

func upgradeProgressOf(row core.UpgradeRow) core.UpgradeProgress {
	progress := core.UpgradeProgress{InPlaceGeneration: row.InPlaceGeneration, BestAvailableGeneration: row.BestAvailableGeneration}
	if row.UpgradeTriedAt != nil {
		progress.TriedAt = *row.UpgradeTriedAt
	}
	return progress
}

func eligibleBaseline() core.UpgradeRow {
	return core.UpgradeRow{Ready: true, HasAudio: true, SourceURL: "https://www.youtube.com/watch?v=base", Grade: core.GradeC}
}

func rowsAroundTheBaseline() map[string]core.UpgradeRow {
	long := clock.Now().Add(-48 * time.Hour)
	recent := clock.Now().Add(-time.Minute)
	variants := map[string]func(*core.UpgradeRow){
		"baseline":               func(*core.UpgradeRow) {},
		"not ready":              func(r *core.UpgradeRow) { r.Ready = false },
		"no audio":               func(r *core.UpgradeRow) { r.HasAudio = false },
		"no source url":          func(r *core.UpgradeRow) { r.SourceURL = "" },
		"no source url in place": func(r *core.UpgradeRow) { r.SourceURL = ""; r.InPlaceGeneration = 1 },
		"job queued":             func(r *core.UpgradeRow) { r.JobQueued = true },
		"ungraded":               func(r *core.UpgradeRow) { r.Grade = "" },
		"grade F":                func(r *core.UpgradeRow) { r.Grade = core.GradeF },
		"grade B":                func(r *core.UpgradeRow) { r.Grade = core.GradeB },
		"grade A":                func(r *core.UpgradeRow) { r.Grade = core.GradeA },
		"grade A judged": func(r *core.UpgradeRow) {
			r.Grade = core.GradeA
			r.InPlaceGeneration = core.PipelineGeneration
		},
		"grade A muxed":            func(r *core.UpgradeRow) { r.Grade = core.GradeA; r.SourceFormatID = "18"; r.SourceKbps = 96 },
		"grade A muxed high kbps":  func(r *core.UpgradeRow) { r.Grade = core.GradeA; r.SourceFormatID = "18"; r.SourceKbps = 130 },
		"no source url judged now": func(r *core.UpgradeRow) { r.SourceURL = ""; r.InPlaceGeneration = core.PipelineGeneration },
		"grade A low kbps":         func(r *core.UpgradeRow) { r.Grade = core.GradeA; r.SourceFormatID = "140"; r.SourceKbps = 64 },
		"grade A at the floor":     func(r *core.UpgradeRow) { r.Grade = core.GradeA; r.SourceFormatID = "140"; r.SourceKbps = 112 },
		"grade A high kbps":        func(r *core.UpgradeRow) { r.Grade = core.GradeA; r.SourceFormatID = "140"; r.SourceKbps = 130 },
		"grade A unknown kbps":     func(r *core.UpgradeRow) { r.Grade = core.GradeA; r.SourceFormatID = "140" },
		"grade A user":             func(r *core.UpgradeRow) { r.Grade = core.GradeAUser },
		"grade A user in place":    func(r *core.UpgradeRow) { r.Grade = core.GradeAUser; r.SourceURL = ""; r.InPlaceGeneration = 1 },
		"best available grade":     func(r *core.UpgradeRow) { r.Grade = core.BestAvailable },
		"given up this generation": func(r *core.UpgradeRow) { r.BestAvailableGeneration = core.PipelineGeneration },
		"given up last generation": func(r *core.UpgradeRow) { r.BestAvailableGeneration = core.PipelineGeneration - 1 },
		"tried a day ago":          func(r *core.UpgradeRow) { tried := long; r.UpgradeTriedAt = &tried },
		"tried a minute ago":       func(r *core.UpgradeRow) { tried := recent; r.UpgradeTriedAt = &tried },
	}
	rows := make(map[string]core.UpgradeRow, len(variants))
	for name, mutate := range variants {
		row := eligibleBaseline()
		mutate(&row)
		rows[name] = row
	}
	return rows
}

func TestPostgresUpgradeStore_CandidatesAgreeWithTheGoSpecification(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)

	rows := rowsAroundTheBaseline()
	idOf := make(map[string]sharedids.TrackId, len(rows))
	for name, row := range rows {
		idOf[name] = insertRow(t, pool, row)
	}
	mine := make([]sharedids.TrackId, 0, len(idOf))
	for _, id := range idOf {
		mine = append(mine, id)
	}

	selections := map[string]core.UpgradeSelection{
		"defaults":           {Upgradable: contracttest.Rules{}.Upgradable(), Generation: core.PipelineGeneration, RetryAfter: time.Hour, MaxQueued: 1_000_000},
		"in place and floor": {Upgradable: contracttest.Rules{}.Upgradable(), Generation: core.PipelineGeneration, RetryAfter: time.Hour, MaxQueued: 1_000_000, CheckInPlace: true, LowBitrateFloorKbps: 112},
		"floor only":         {Upgradable: contracttest.Rules{}.Upgradable(), Generation: core.PipelineGeneration, RetryAfter: time.Hour, MaxQueued: 1_000_000, LowBitrateFloorKbps: 112},
		"long retry wait":    {Upgradable: contracttest.Rules{}.Upgradable(), Generation: core.PipelineGeneration, RetryAfter: 72 * time.Hour, MaxQueued: 1_000_000, CheckInPlace: true},
		"no queue room":      {Upgradable: contracttest.Rules{}.Upgradable(), Generation: core.PipelineGeneration, RetryAfter: time.Hour, MaxQueued: 0, CheckInPlace: true},
	}
	for selectionName, selection := range selections {
		t.Run(selectionName, func(t *testing.T) {
			rules := core.UpgradeRules{
				Generation: selection.Generation, RetryAfter: selection.RetryAfter, MaxQueued: selection.MaxQueued,
				CheckInPlace: selection.CheckInPlace, LowBitrateFloorKbps: selection.LowBitrateFloorKbps, Now: clock.Now(),
			}
			inSQL := make(map[sharedids.TrackId]bool)
			for _, id := range among(candidatesOf(t, store, selection), mine...) {
				inSQL[id] = true
			}
			for name, row := range rows {
				if want := core.UpgradeEligible(row, rules); inSQL[idOf[name]] != want {
					t.Errorf("%s: SQL selects = %v, Go specification = %v", name, inSQL[idOf[name]], want)
				}
			}
		})
	}
}

func TestPostgresUpgradeStore_CandidatesFollowTheGradeOrderOfTheGradeList(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)

	var want, mine []sharedids.TrackId
	for _, grade := range core.WorstFirst() {
		row := eligibleBaseline()
		row.Grade = grade
		id := insertRow(t, pool, row)
		mine = append(mine, id)
		if core.UpgradeEligible(row, core.UpgradeRules{Generation: core.PipelineGeneration, MaxQueued: 1, Now: downloadtest.FixedNow()}) {
			want = append(want, id)
		}
	}

	if got := among(candidatesOf(t, store, selectionOf(10)), mine...); !slices.Equal(got, want) {
		t.Errorf("candidates = %v, want the eligible grades in the list's worst-first order %v", got, want)
	}
}

func overwriteEvidenceRow(t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId, grade, formatID string, kbps int) {
	t.Helper()
	if _, err := pool.Exec(t.Context(),
		`UPDATE download_acquisition_evidence SET grade = NULLIF($2, ''), source_format_id = $3, source_kbps = $4 WHERE track_id = $1`,
		id.UUID(), grade, formatID, kbps); err != nil {
		t.Fatalf("write download's own evidence row: %v", err)
	}
}

func TestPostgresUpgradeStore_CandidatesReadTheGradeAndFormatFromDownloadsOwnEvidence(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	weakInTable := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf(core.GradeAUser), sourceURL: sourceURL("table-f")})
	overwriteEvidenceRow(t, pool, weakInTable, string(core.GradeF), "", 0)
	settledInTable := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf(core.GradeF), sourceURL: sourceURL("table-a-user")})
	overwriteEvidenceRow(t, pool, settledInTable, string(core.GradeAUser), "", 0)
	muxedInTable := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf(core.GradeA), sourceURL: sourceURL("table-muxed")})
	overwriteEvidenceRow(t, pool, muxedInTable, string(core.GradeA), core.LowBitrateSourceFormatID, 0)
	thinInTable := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf(core.GradeA), sourceURL: sourceURL("table-thin")})
	overwriteEvidenceRow(t, pool, thinInTable, string(core.GradeA), "140", 64)
	selection := selectionOf(10)
	selection.LowBitrateFloorKbps = 128

	got := among(candidatesOf(t, store, selection), weakInTable, settledInTable, muxedInTable, thinInTable)

	want := []sharedids.TrackId{weakInTable}
	if !slices.Contains(got, weakInTable) || slices.Contains(got, settledInTable) || !slices.Contains(got, muxedInTable) || !slices.Contains(got, thinInTable) {
		t.Errorf("candidates = %v, want %v graded F, the muxed %v and the thin %v as the table says, and never %v settled in the table", got, want, muxedInTable, thinInTable, settledInTable)
	}
	if len(got) == 0 || got[0] != weakInTable {
		t.Errorf("first candidate of %v, want %v, graded F in the table", got, weakInTable)
	}
}
