package downloadfromlibrary_test

import (
	"altune/api/app/internal/adapters/downloadfromlibrary"
	"altune/api/download"
	"altune/api/download/downloadtest"
	"altune/api/library"
	"altune/api/library/librarytest"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	sharedids "altune/api/shared/ids"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type readyTrackSpec struct {
	evidence         *download.AcquisitionEvidence
	staleLibraryJSON string
	inPlaceFailures  int
	sourceURL        *string
}

type inPlaceRecorder interface {
	RecordInPlace(ctx context.Context, trackID sharedids.TrackId, record download.InPlaceRecord) (bool, error)
	NoteInPlaceError(ctx context.Context, trackID sharedids.TrackId) (int, error)
}

func newInPlaceRecorder(pool *pgxpool.Pool) inPlaceRecorder {
	verdicts := downloadfromlibrary.NewInPlaceVerdicts(library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()))
	return downloadtest.MustNewPostgresInPlaceRecorder(download.NewDatabase(pool), verdicts)
}

func insertUpgradableTrack(t *testing.T, pool *pgxpool.Pool, spec readyTrackSpec) sharedids.TrackId {
	t.Helper()
	id := sharedids.TrackIdFromUUID(sharedids.Real())
	if _, err := pool.Exec(t.Context(),
		`INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status, audio_ref, audio_source_url, acquisition_evidence)
		 VALUES ($1, $2, 'Blinding Lights', 'The Weeknd', 'After Hours', $3, 'ready', $4, $5, NULLIF($6, '')::jsonb)`,
		id.UUID(), sharedids.Real(), sharedids.Real().String(), "u/"+id.String()+".mp3", spec.sourceURL, spec.staleLibraryJSON); err != nil {
		t.Fatalf("insert ready track: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM tracks WHERE id = $1`, id.UUID())
	})
	if spec.evidence != nil {
		storeEvidenceRow(t, pool, id, *spec.evidence)
	}
	if spec.evidence == nil && spec.inPlaceFailures == 0 {
		return id
	}
	if _, err := pool.Exec(t.Context(),
		`INSERT INTO download_upgrade_state (track_id, in_place_failures) VALUES ($1, NULLIF($2::bigint, 0))
		 ON CONFLICT (track_id) DO UPDATE SET in_place_failures = EXCLUDED.in_place_failures`, id.UUID(), spec.inPlaceFailures); err != nil {
		t.Fatalf("insert upgrade state: %v", err)
	}
	return id
}

func storeEvidenceRow(t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId, evidence download.AcquisitionEvidence) {
	t.Helper()
	stage := download.NewDatabase(pool).AcquisitionEvidence().Stage(id, evidence)
	if err := database.InTx(t.Context(), pool, func(tx pgx.Tx) error { return stage.Run(t.Context(), tx) }); err != nil {
		t.Fatalf("store download's evidence row: %v", err)
	}
}

func sourceURL(id string) *string {
	url := "https://www.youtube.com/watch?v=" + id
	return &url
}

func evidenceOf(g download.Grade) *download.AcquisitionEvidence {
	return &download.AcquisitionEvidence{Grade: g}
}

type recordedEvidence struct {
	Grade      string
	Verdict    string
	Basis      string
	Score      float64
	Generation int
	Mismatch   bool
	Channel    string
}

func readEvidence(t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId) recordedEvidence {
	t.Helper()
	var evidence recordedEvidence
	err := pool.QueryRow(t.Context(), `
		SELECT COALESCE(e.grade, ''), COALESCE(e.verdict, ''), COALESCE(s.in_place_basis, ''), COALESCE(e.fingerprint_score, 0),
			COALESCE(s.in_place_generation, 0), COALESCE(e.user_upload_mismatch, false), COALESCE(e.channel, '')
		FROM tracks t
		LEFT JOIN download_acquisition_evidence e ON e.track_id = t.id
		LEFT JOIN download_upgrade_state s ON s.track_id = t.id WHERE t.id = $1`, id.UUID()).
		Scan(&evidence.Grade, &evidence.Verdict, &evidence.Basis, &evidence.Score, &evidence.Generation, &evidence.Mismatch, &evidence.Channel)
	if err != nil {
		t.Fatalf("read evidence: %v", err)
	}
	return evidence
}

func TestInPlaceRecorder_WithNoTriggerDownloadGradesFromItsOwnRowAndNotFromLibrarysStaleJSON(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, "103_download_acquisition_evidence.sql")
	recorder := newInPlaceRecorder(pool)
	id := insertUpgradableTrack(t, pool, readyTrackSpec{
		staleLibraryJSON: `{"grade":"A","verdict":"unknown","channel":"topic"}`,
		evidence:         &download.AcquisitionEvidence{Grade: "C", Verdict: "unknown", Channel: "topic"},
		sourceURL:        sourceURL("art"),
	})

	recorded, err := recorder.RecordInPlace(t.Context(), id, download.InPlaceRecord{
		AudioRef: download.AudioRef("u/" + id.String() + ".mp3"), Generation: 1, Verdict: "soft", Basis: "acoustid", Score: 0.8, Grade: "B",
	})

	if err != nil || !recorded {
		t.Fatalf("RecordInPlace = %v, %v, want it recorded", recorded, err)
	}
	want := recordedEvidence{Grade: "B", Verdict: "soft", Basis: "acoustid", Score: 0.8, Generation: 1, Channel: "topic"}
	if got := readEvidence(t, pool, id); got != want {
		t.Errorf("evidence = %+v, want %+v: B beats download's own C, though not library's stale A", got, want)
	}
}

func TestInPlaceRecorder_AFileReplacedMeanwhileWritesNeitherHalf(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.PoolMigratedThrough(t, "103_download_acquisition_evidence.sql")
	recorder := newInPlaceRecorder(pool)
	id := insertUpgradableTrack(t, pool, readyTrackSpec{evidence: evidenceOf("C"), sourceURL: sourceURL("art")})

	recorded, err := recorder.RecordInPlace(t.Context(), id, download.InPlaceRecord{AudioRef: "u/an-older-file.mp3", Generation: 1, Verdict: "hard", Grade: "A"})

	if err != nil || recorded {
		t.Fatalf("RecordInPlace = %v, %v, want not recorded and no error", recorded, err)
	}
	if got := readEvidence(t, pool, id); got != (recordedEvidence{Grade: "C"}) {
		t.Errorf("evidence = %+v, want grade C alone in both halves", got)
	}
}

func TestInPlaceRecorder_RecordInPlaceWritesTheVerdictAndGradeAndKeepsTheRestOfTheEvidence(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	recorder := newInPlaceRecorder(pool)
	id := insertUpgradableTrack(t, pool, readyTrackSpec{evidence: &download.AcquisitionEvidence{Grade: "C", Verdict: "unknown", Channel: "topic"}, sourceURL: sourceURL("art")})

	recorded, err := recorder.RecordInPlace(t.Context(), id, download.InPlaceRecord{
		AudioRef: download.AudioRef("u/" + id.String() + ".mp3"), Generation: 1, Verdict: "hard", Basis: "acoustid", Score: 0.97, Grade: "A",
	})

	if err != nil || !recorded {
		t.Fatalf("RecordInPlace = %v, %v, want it recorded", recorded, err)
	}
	want := recordedEvidence{Grade: "A", Verdict: "hard", Basis: "acoustid", Score: 0.97, Generation: 1, Channel: "topic"}
	if got := readEvidence(t, pool, id); got != want {
		t.Errorf("evidence = %+v, want %+v", got, want)
	}
}

func TestInPlaceRecorder_RecordInPlaceWithNoGradeOrVerdictOnlyStampsTheGeneration(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	recorder := newInPlaceRecorder(pool)
	id := insertUpgradableTrack(t, pool, readyTrackSpec{evidence: &download.AcquisitionEvidence{Grade: "C", Verdict: "unknown"}, sourceURL: sourceURL("art")})

	if _, err := recorder.RecordInPlace(t.Context(), id, download.InPlaceRecord{AudioRef: download.AudioRef("u/" + id.String() + ".mp3"), Generation: 1}); err != nil {
		t.Fatalf("RecordInPlace: %v", err)
	}

	want := recordedEvidence{Grade: "C", Verdict: "unknown", Generation: 1}
	if got := readEvidence(t, pool, id); got != want {
		t.Errorf("evidence = %+v, want %+v", got, want)
	}
}

func TestInPlaceRecorder_RecordInPlaceFlagsAMismatchedUserUploadWithoutRegrading(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	recorder := newInPlaceRecorder(pool)
	id := insertUpgradableTrack(t, pool, readyTrackSpec{evidence: evidenceOf("D")})

	if _, err := recorder.RecordInPlace(t.Context(), id, download.InPlaceRecord{
		AudioRef: download.AudioRef("u/" + id.String() + ".mp3"), Generation: 1, Verdict: "other_version", Basis: "acoustid", Score: 0.9, UserUploadMismatch: true,
	}); err != nil {
		t.Fatalf("RecordInPlace: %v", err)
	}

	want := recordedEvidence{Grade: "D", Verdict: "other_version", Basis: "acoustid", Score: 0.9, Generation: 1, Mismatch: true}
	if got := readEvidence(t, pool, id); got != want {
		t.Errorf("evidence = %+v, want %+v", got, want)
	}
}

func TestInPlaceRecorder_RecordInPlaceNeverLowersTheStoredGrade(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	recorder := newInPlaceRecorder(pool)
	id := insertUpgradableTrack(t, pool, readyTrackSpec{evidence: evidenceOf("C"), sourceURL: sourceURL("art")})
	ctx := t.Context()
	ref := download.AudioRef("u/" + id.String() + ".mp3")

	for _, grade := range []string{"F", "D", "C"} {
		if _, err := recorder.RecordInPlace(ctx, id, download.InPlaceRecord{AudioRef: ref, Generation: 1, Verdict: "other_version", Grade: grade}); err != nil {
			t.Fatalf("RecordInPlace %s: %v", grade, err)
		}
		if got := readEvidence(t, pool, id); got.Grade != "C" || got.Verdict != "other_version" {
			t.Errorf("after %s: evidence = %+v, want grade C kept and the verdict recorded", grade, got)
		}
	}
	if _, err := recorder.RecordInPlace(ctx, id, download.InPlaceRecord{AudioRef: ref, Generation: 1, Verdict: "preview", Basis: "preview", BitErrorRate: 0.06, Grade: "A"}); err != nil {
		t.Fatalf("RecordInPlace A: %v", err)
	}
	var rate float64
	if err := pool.QueryRow(ctx, `SELECT in_place_bit_error_rate FROM download_upgrade_state WHERE track_id = $1`, id.UUID()).Scan(&rate); err != nil {
		t.Fatalf("read bit error rate: %v", err)
	}
	if got := readEvidence(t, pool, id); got.Grade != "A" || got.Verdict != "preview" || rate != 0.06 {
		t.Errorf("evidence = %+v, rate = %v, want the raise to A with the preview verdict and its bit error rate", got, rate)
	}
}

func TestInPlaceRecorder_RecordInPlaceLowersTheGradeOnlyForAContradictionThatStands(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	recorder := newInPlaceRecorder(pool)
	id := insertUpgradableTrack(t, pool, readyTrackSpec{evidence: evidenceOf("C"), sourceURL: sourceURL("art")})

	recorded, err := recorder.RecordInPlace(t.Context(), id, download.InPlaceRecord{
		AudioRef: download.AudioRef("u/" + id.String() + ".mp3"), Generation: 1, Verdict: "other_version", Basis: "acoustid", Grade: "F", MayLower: true,
	})

	if err != nil || !recorded {
		t.Fatalf("RecordInPlace = %v, %v, want it recorded", recorded, err)
	}
	if got := readEvidence(t, pool, id); got.Grade != "F" || got.Verdict != "other_version" {
		t.Errorf("evidence = %+v, want the stored grade to tell the truth about the file: F", got)
	}
}

func TestInPlaceRecorder_RecordInPlaceIgnoresAFileThatChangedMeanwhile(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	recorder := newInPlaceRecorder(pool)
	id := insertUpgradableTrack(t, pool, readyTrackSpec{evidence: evidenceOf("C"), sourceURL: sourceURL("art")})

	recorded, err := recorder.RecordInPlace(t.Context(), id, download.InPlaceRecord{AudioRef: "u/replaced-since.mp3", Generation: 1, Verdict: "hard", Grade: "A"})

	if err != nil || recorded {
		t.Fatalf("RecordInPlace = %v, %v, want a verdict on an old file to be dropped", recorded, err)
	}
	if got := readEvidence(t, pool, id); got.Grade != "C" || got.Generation != 0 {
		t.Errorf("evidence = %+v, want the track untouched", got)
	}
}

func TestInPlaceRecorder_RecordInPlaceNeverReplacesAStoredBestAvailableGrade(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	recorder := newInPlaceRecorder(pool)
	id := insertUpgradableTrack(t, pool, readyTrackSpec{evidence: evidenceOf("best_available"), sourceURL: sourceURL("leak")})

	if _, err := recorder.RecordInPlace(t.Context(), id, download.InPlaceRecord{
		AudioRef: download.AudioRef("u/" + id.String() + ".mp3"), Generation: 1, Verdict: "contradicted", Basis: "acoustid", Grade: "F", MayLower: true,
	}); err != nil {
		t.Fatalf("RecordInPlace: %v", err)
	}

	if got := readEvidence(t, pool, id); got.Grade != "best_available" {
		t.Errorf("grade = %q, want best_available kept: it is never replaced", got.Grade)
	}
}

func TestInPlaceRecorder_RecordInPlaceLowersAWrongLengthGradeAToB(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	recorder := newInPlaceRecorder(pool)
	id := insertUpgradableTrack(t, pool, readyTrackSpec{evidence: evidenceOf("A"), sourceURL: sourceURL("art")})
	ref := download.AudioRef("u/" + id.String() + ".mp3")

	if _, err := recorder.RecordInPlace(t.Context(), id, download.InPlaceRecord{AudioRef: ref, Generation: 2, Verdict: "hard", Grade: "B"}); err != nil {
		t.Fatalf("RecordInPlace: %v", err)
	}
	if got := readEvidence(t, pool, id); got.Grade != "A" {
		t.Fatalf("grade = %q, want A kept: weaker evidence alone never lowers", got.Grade)
	}
	if _, err := recorder.RecordInPlace(t.Context(), id, download.InPlaceRecord{AudioRef: ref, Generation: 2, Verdict: "hard", Grade: "B", MayLower: true}); err != nil {
		t.Fatalf("RecordInPlace: %v", err)
	}

	if got := readEvidence(t, pool, id); got.Grade != "B" {
		t.Errorf("grade = %q, want B once the length contradicts the file", got.Grade)
	}
}

func TestInPlaceRecorder_RecordInPlaceClearsTheFailureCountSoANewGenerationStartsFresh(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	recorder := newInPlaceRecorder(pool)
	id := insertUpgradableTrack(t, pool, readyTrackSpec{evidence: evidenceOf("C"), inPlaceFailures: 2, sourceURL: sourceURL("art")})

	if _, err := recorder.RecordInPlace(t.Context(), id, download.InPlaceRecord{AudioRef: download.AudioRef("u/" + id.String() + ".mp3"), Generation: 2, Verdict: "hard", Grade: "A"}); err != nil {
		t.Fatalf("RecordInPlace: %v", err)
	}
	failures, err := recorder.NoteInPlaceError(t.Context(), id)

	if err != nil || failures != 1 {
		t.Errorf("failures after a recorded verdict = %d, %v, want 1: the count starts over", failures, err)
	}
}

func TestInPlaceRecorder_RecordInPlaceClearsAStaleAcoustIDScoreOnAPreviewVerdict(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	recorder := newInPlaceRecorder(pool)
	id := insertUpgradableTrack(t, pool, readyTrackSpec{evidence: &download.AcquisitionEvidence{Grade: "C", FingerprintScore: 0.9}, sourceURL: sourceURL("art")})

	if _, err := recorder.RecordInPlace(t.Context(), id, download.InPlaceRecord{
		AudioRef: download.AudioRef("u/" + id.String() + ".mp3"), Generation: 2, Verdict: "preview", Basis: "preview", BitErrorRate: 0.06,
	}); err != nil {
		t.Fatalf("RecordInPlace: %v", err)
	}

	if got := readEvidence(t, pool, id); got.Score != 0 || got.Verdict != "preview" {
		t.Errorf("evidence = %+v, want the old score cleared and the preview verdict recorded", got)
	}
}

const (
	oldReleaseLockCheckedFileSQL = `
SELECT 1 FROM tracks WHERE id = $1 AND audio_ref = $2 AND acquisition_status = $3
FOR NO KEY UPDATE`
	oldReleaseStoredGradeSQL   = `SELECT COALESCE(grade, '') FROM download_acquisition_evidence WHERE track_id = $1`
	oldReleaseMirrorVerdictSQL = `
UPDATE tracks
SET acquisition_evidence = (COALESCE(acquisition_evidence, '{}'::jsonb) - CASE WHEN $6::boolean
			THEN ARRAY['acoustid_score'] ELSE '{}'::text[] END) || jsonb_strip_nulls(jsonb_build_object(
		'verdict', NULLIF($3::text, ''),
		'acoustid_score', NULLIF($4::float8, 0),
		'grade', NULLIF($5::text, ''),
		'user_upload_mismatch', CASE WHEN $7::boolean THEN true END)),
	version = version + 1
WHERE id = $1 AND audio_ref = $2 AND acquisition_status = $8`
	oldReleaseRecordVerdictSQL = `
INSERT INTO download_acquisition_evidence AS e (track_id, verdict, fingerprint_score, grade, user_upload_mismatch)
VALUES ($1, $2, $3, NULLIF($4::text, ''), $5)
ON CONFLICT (track_id) DO UPDATE SET
	verdict = CASE WHEN $2::text = '' THEN e.verdict ELSE $2::text END,
	fingerprint_score = CASE WHEN $3::float8 <> 0 THEN $3::float8 WHEN $6::boolean THEN 0 ELSE e.fingerprint_score END,
	grade = COALESCE(NULLIF($4::text, ''), e.grade),
	user_upload_mismatch = e.user_upload_mismatch OR $5::boolean`
)

func oldReleaseRaisingVerdict(ctx context.Context, pool *pgxpool.Pool, id sharedids.TrackId, audioRef string, proposed download.Grade) (bool, error) {
	recorded := false
	err := database.InTx(ctx, pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, oldReleaseLockCheckedFileSQL, id.UUID(), audioRef, "ready")
		if err != nil {
			return fmt.Errorf("lock the checked file as 9dafdc2c6 does: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		var stored string
		if err := tx.QueryRow(ctx, oldReleaseStoredGradeSQL, id.UUID()).Scan(&stored); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("read the stored grade as 9dafdc2c6 does: %w", err)
		}
		current := download.Grade(stored)
		if current == "" {
			current = downloadtest.Ungraded
		}
		grade := ""
		if proposed.Beats(current) {
			grade = string(proposed)
		}
		if _, err := tx.Exec(ctx, oldReleaseMirrorVerdictSQL, id.UUID(), audioRef, "soft", 0.0, grade, false, false, "ready"); err != nil {
			return fmt.Errorf("mirror the verdict as 9dafdc2c6 does: %w", err)
		}
		if _, err := tx.Exec(ctx, oldReleaseRecordVerdictSQL, id.UUID(), "soft", 0.0, grade, false, false); err != nil {
			return fmt.Errorf("write the verdict as 9dafdc2c6 does: %w", err)
		}
		recorded = true
		return nil
	})
	return recorded, errtest.Surface(err)
}

type concurrentWrite struct {
	writer   string
	proposed download.Grade
	recorded bool
	err      error
}

func lockFailure(err error) string {
	var pgErr *pgconn.PgError
	switch {
	case errors.As(err, &pgErr) && (pgErr.Code == "40P01" || pgErr.Code == "55P03"):
		return "SQLSTATE " + pgErr.Code
	case errors.Is(err, context.DeadlineExceeded):
		return "a timeout"
	}
	return "an error"
}

func TestInPlaceRecorder_VerdictsOfBothReleasesRacingEachOtherAfterACompletionNeverDeadlockAndEndAsSomeSerialOrder(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	recorder := newInPlaceRecorder(pool)
	ledger := newLibraryTracks(library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()))
	evidence := download.NewDatabase(pool).AcquisitionEvidence()
	track := insertUnqueuedTrack(t, pool)
	claim := download.TrackClaim{TrackID: track.ID(), UserID: track.UserId(), Number: reclaimTrack(t.Context(), t, pool, track.ID())}
	const audioRef = "u/raced.mp3"
	completed := download.AcquisitionEvidence{Verdict: "hard", Grade: download.Grade("F")}
	proposals := []download.Grade{download.Grade("C"), download.Grade("B"), download.Grade("A"), download.Grade("C"), download.Grade("B"), download.Grade("A")}

	var mu sync.Mutex
	var writes []concurrentWrite
	note := func(w concurrentWrite) {
		mu.Lock()
		defer mu.Unlock()
		writes = append(writes, w)
	}
	verdictOnce := func(i int, proposed download.Grade) {
		if i%2 == 0 {
			recorded, err := recorder.RecordInPlace(t.Context(), track.ID(), download.InPlaceRecord{
				AudioRef: audioRef, Generation: 1, Verdict: "soft", Grade: string(proposed),
			})
			note(concurrentWrite{writer: "download's in-place verdict", proposed: proposed, recorded: recorded, err: err})
			return
		}
		recorded, err := oldReleaseRaisingVerdict(t.Context(), pool, track.ID(), audioRef, proposed)
		note(concurrentWrite{writer: "9dafdc2c6's verdict SQL", proposed: proposed, recorded: recorded, err: err})
	}

	completedOnce := make(chan struct{})
	writers := timingtest.NewGroup(t)
	writers.Go(t.Context(), func() {
		defer close(completedOnce)
		err := ledger.Complete(t.Context(), claim, download.Completion{AudioRef: audioRef, Confidence: 0.9, Evidence: &completed},
			evidence.Stage(track.ID(), completed))
		note(concurrentWrite{writer: "the completion", err: err})
	})
	for i, proposed := range proposals {
		writers.Go(t.Context(), func() {
			verdictOnce(i, proposed)
			<-completedOnce
			verdictOnce(i, proposed)
		})
	}
	writers.Wait()

	want := completed.Grade
	recordedBy := map[string]int{}
	for _, w := range writes {
		if w.err != nil {
			t.Fatalf("%s failed with %s: %v", w.writer, lockFailure(w.err), w.err)
		}
		if w.recorded {
			recordedBy[w.writer]++
		}
		if w.recorded && w.proposed.Beats(want) {
			want = w.proposed
		}
	}
	if recordedBy["download's in-place verdict"] == 0 || recordedBy["9dafdc2c6's verdict SQL"] == 0 {
		t.Fatalf("recorded verdicts by writer = %v, want both releases to have recorded some, or the race proves nothing", recordedBy)
	}
	got := readEvidence(t, pool, track.ID())
	if download.Grade(got.Grade) != want {
		t.Errorf("grade after the race = %q, want %q: the completion's F raised by every verdict recorded after it, in any order", got.Grade, want)
	}
}
