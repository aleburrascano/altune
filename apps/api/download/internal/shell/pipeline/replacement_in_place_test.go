package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/matching"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const verifyPerHour = 3600

type fixedChecker struct {
	finding matching.Finding
	err     error
	calls   int
}

func (c *fixedChecker) CheckInPlace(context.Context, *core.TrackSnapshot) (matching.Finding, error) {
	c.calls++
	return c.finding, c.err
}

type recordingInPlaceStore struct {
	mu       sync.Mutex
	records  []core.InPlaceRecord
	errCount int
}

func (s *recordingInPlaceStore) NoteInPlaceError(context.Context, ids.TrackId) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.errCount++
	return s.errCount, nil
}

func (s *recordingInPlaceStore) RecordInPlace(_ context.Context, _ ids.TrackId, record core.InPlaceRecord) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, record)
	return true, nil
}

var (
	replaceHardMatch = matching.Finding{Verdict: "hard", Fingerprint: core.FingerprintMatches, Basis: "acoustid", Score: 0.97}
	otherTake        = matching.Finding{Verdict: "other_version", Fingerprint: core.FingerprintContradicts, Basis: "acoustid", Score: 0.93}
	wrongSong        = matching.Finding{Verdict: "different_song", Fingerprint: core.FingerprintUnsupported, Basis: "acoustid", Score: 0.9}
	noAnswer         = matching.Finding{}
	softMatch        = matching.Finding{Verdict: "soft", Fingerprint: core.FingerprintApproximates, Basis: "acoustid", Score: 0.9}
	previewHit       = matching.Finding{Verdict: "preview", Fingerprint: core.FingerprintMatches, Basis: "preview", BitErrorRate: 0.06}
	looseHit         = matching.Finding{Verdict: "preview", Fingerprint: core.FingerprintApproximates, Basis: "preview", BitErrorRate: 0.15}
)

func (w *world) storedEvidence(evidence core.StoredEvidence) {
	w.edit(func(track *memory.LedgerTrack) { track.Evidence = evidence })
}

func (w *world) checkedRunner(cfg pipeline.RunnerConfig, checker pipeline.InPlaceProbe, recorder ports.InPlaceStore) *pipeline.Runner {
	return w.runnerChecking(cfg, events.NoopPublisher(), w.inPlaceCheck(verifyPerHour, pipeline.InPlacePorts{Checker: checker, Recorder: recorder}))
}

func (w *world) pacedRunner(pub events.Publisher, perHour int, wired pipeline.InPlacePorts) *pipeline.Runner {
	return w.runnerChecking(pipeline.RunnerConfig{MaxTries: 3}, pub, w.inPlaceCheck(perHour, wired))
}

func (w *world) inPlaceCheck(perHour int, wired pipeline.InPlacePorts) func(*pipeline.AcquireTrackAudioService) pipeline.InPlace {
	if wired.Now == nil {
		wired.Now = downloadtest.FixedNow
	}
	if wired.Sleep == nil {
		wired.Sleep = downloadtest.InstantSleep
	}
	return func(*pipeline.AcquireTrackAudioService) pipeline.InPlace {
		inPlace, err := pipeline.InPlaceCheckOf(wired, perHour)
		if err != nil {
			w.t.Fatalf("InPlaceCheckOf: %v", err)
		}
		return inPlace
	}
}

func TestInPlaceCheckOf_RefusesAMissingCheckerOrRecorder(t *testing.T) {
	if _, err := pipeline.InPlaceCheckOf(pipeline.InPlacePorts{Recorder: &recordingInPlaceStore{}, Now: downloadtest.FixedNow, Sleep: downloadtest.InstantSleep}, verifyPerHour); !errors.Is(err, pipeline.ErrMissingInPlacePort) {
		t.Errorf("nil checker: err = %v, want ErrMissingInPlacePort", err)
	}
	if _, err := pipeline.InPlaceCheckOf(pipeline.InPlacePorts{Checker: &fixedChecker{}, Now: downloadtest.FixedNow, Sleep: downloadtest.InstantSleep}, verifyPerHour); !errors.Is(err, pipeline.ErrMissingInPlacePort) {
		t.Errorf("nil recorder: err = %v, want ErrMissingInPlacePort", err)
	}
	if _, err := pipeline.InPlaceCheckOf(pipeline.InPlacePorts{Checker: &fixedChecker{}, Recorder: &recordingInPlaceStore{}, Sleep: downloadtest.InstantSleep}, verifyPerHour); !errors.Is(err, pipeline.ErrMissingInPlacePort) {
		t.Errorf("nil clock: err = %v, want ErrMissingInPlacePort", err)
	}
	if _, err := pipeline.InPlaceCheckOf(pipeline.InPlacePorts{Checker: &fixedChecker{}, Recorder: &recordingInPlaceStore{}, Now: downloadtest.FixedNow}, verifyPerHour); !errors.Is(err, pipeline.ErrMissingInPlacePort) {
		t.Errorf("nil sleeper: err = %v, want ErrMissingInPlacePort", err)
	}
}

func evidenceFor(g core.Grade, kind core.SourceKind) core.StoredEvidence {
	return core.StoredEvidence{Acquisition: core.AcquisitionEvidence{Grade: g, SourceKind: kind, PipelineGeneration: 1}}
}

func TestRunner_AnArtTrackGradedCWithAMatchingFingerprintBecomesAWithNoDownload(t *testing.T) {
	w := seed(t, core.GradeC)
	w.storedEvidence(evidenceFor(core.GradeC, core.OfficialAudio))
	recorder := &recordingInPlaceStore{}

	err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, &fixedChecker{finding: replaceHardMatch}, recorder).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})
	if err != nil {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}
	want := core.InPlaceRecord{AudioRef: originalRef, Generation: core.PipelineGeneration, Verdict: "hard", Basis: "acoustid", Score: 0.97, Grade: "A"}
	if len(recorder.records) != 1 || recorder.records[0] != want {
		t.Errorf("records = %+v, want exactly %+v", recorder.records, want)
	}
	if w.source.finds != 0 {
		t.Errorf("sources searched %d times, want 0: the file was proven in place", w.source.finds)
	}
	if row := w.committed(); *row.AudioRef != originalRef || len(w.audio.objects) != 1 {
		t.Errorf("audio_ref = %v, objects = %v, want the file untouched", row.AudioRef, w.audio.objects)
	}
}

func TestRunner_APreviewMatchProvesTheFileAsWellAsAFingerprint(t *testing.T) {
	w := seed(t, core.GradeD)
	w.storedEvidence(evidenceFor(core.GradeD, core.OfficialAudio))
	recorder := &recordingInPlaceStore{}

	if err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, &fixedChecker{finding: previewHit}, recorder).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}

	if len(recorder.records) != 1 || recorder.records[0].Grade != "A" || recorder.records[0].Basis != "preview" || recorder.records[0].Verdict != "preview" || recorder.records[0].BitErrorRate != 0.06 {
		t.Errorf("records = %+v, want grade A on the preview basis, verdict preview, with the bit error rate", recorder.records)
	}
	if w.source.finds != 0 {
		t.Errorf("sources searched %d times, want 0", w.source.finds)
	}
}

func TestRunner_AMismatchRecordsTheVerdictThenFallsThroughToReacquire(t *testing.T) {
	w := seed(t, core.GradeC)
	w.storedEvidence(evidenceFor(core.GradeC, core.OfficialAudio))
	recorder := &recordingInPlaceStore{}

	err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, &fixedChecker{finding: otherTake}, recorder).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})
	if err != nil {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}
	if len(recorder.records) != 1 || recorder.records[0].Grade != "F" || recorder.records[0].Verdict != "other_version" || !recorder.records[0].MayLower {
		t.Errorf("records = %+v, want the F verdict recorded", recorder.records)
	}
	if w.source.finds != 1 {
		t.Errorf("sources searched %d times, want 1: a failed check re-acquires", w.source.finds)
	}
	if row := w.committed(); *row.AudioRef == originalRef {
		t.Error("the better file should replace the one the fingerprint rejected")
	}
}

func TestRunner_AFingerprintThatNeverAnswersFallsThroughToReacquireWithoutChangingTheGrade(t *testing.T) {
	w := seed(t, core.GradeC)
	w.storedEvidence(evidenceFor(core.GradeC, core.OfficialAudio))
	recorder := &recordingInPlaceStore{}

	if err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, &fixedChecker{finding: noAnswer}, recorder).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil && !errors.Is(err, pipeline.ErrKept) {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}

	if len(recorder.records) != 1 || recorder.records[0].Grade != "" || recorder.records[0].Generation != core.PipelineGeneration {
		t.Errorf("records = %+v, want the generation stamped and the grade left alone", recorder.records)
	}
	if w.source.finds != 1 {
		t.Errorf("sources searched %d times, want 1", w.source.finds)
	}
}

func TestRunner_AMatchOnAnUnofficialSourceIsBAndStillLooksForAnOfficialOne(t *testing.T) {
	w := seed(t, core.GradeC)
	w.storedEvidence(evidenceFor(core.GradeC, core.FanUpload))
	recorder := &recordingInPlaceStore{}

	if err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, &fixedChecker{finding: replaceHardMatch}, recorder).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil && !errors.Is(err, pipeline.ErrKept) {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}

	if len(recorder.records) != 1 || recorder.records[0].Grade != "B" {
		t.Errorf("records = %+v, want B for a proven fan upload", recorder.records)
	}
	if w.source.finds != 1 {
		t.Errorf("sources searched %d times, want 1: B is still below A", w.source.finds)
	}
}

func TestRunner_ATrackCheckedThisGenerationIsNotCheckedAgain(t *testing.T) {
	w := seed(t, core.GradeC)
	w.storedEvidence(judgedEvidence(core.GradeC, core.PipelineGeneration))
	checker := &fixedChecker{finding: replaceHardMatch}

	if err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, checker, &recordingInPlaceStore{}).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil && !errors.Is(err, pipeline.ErrKept) {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}

	if checker.calls != 0 || w.source.finds != 1 {
		t.Errorf("checks = %d, searches = %d, want 0 checks and a straight re-acquire", checker.calls, w.source.finds)
	}
}

func TestRunner_AUserUploadThatMatchesIsGradedAUserAndNeverReplaced(t *testing.T) {
	w := seed(t, core.GradeD)
	w.asUserUpload()
	recorder := &recordingInPlaceStore{}

	if err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, &fixedChecker{finding: replaceHardMatch}, recorder).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}

	if len(recorder.records) != 1 || recorder.records[0].Grade != "A_user" || recorder.records[0].UserUploadMismatch {
		t.Errorf("records = %+v, want grade A_user", recorder.records)
	}
	if w.source.finds != 0 || *w.committed().AudioRef != originalRef || len(w.audio.objects) != 1 {
		t.Errorf("searches = %d, objects = %v, want the user's file untouched", w.source.finds, w.audio.objects)
	}
}

func TestRunner_AUserUploadThatDoesNotMatchIsFlaggedAndNeverReplaced(t *testing.T) {
	for name, finding := range map[string]matching.Finding{"another version": otherTake, "another song": wrongSong} {
		t.Run(name, func(t *testing.T) {
			w := seed(t, core.GradeD)
			w.asUserUpload()
			recorder := &recordingInPlaceStore{}

			if err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, &fixedChecker{finding: finding}, recorder).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil {
				t.Fatalf("ExecuteUpgrade: %v", err)
			}

			if len(recorder.records) != 1 || !recorder.records[0].UserUploadMismatch || recorder.records[0].Grade != "" {
				t.Errorf("records = %+v, want the mismatch flagged and the grade left alone", recorder.records)
			}
			if w.source.finds != 0 || *w.committed().AudioRef != originalRef || len(w.audio.objects) != 1 {
				t.Errorf("searches = %d, objects = %v, want the user's file untouched", w.source.finds, w.audio.objects)
			}
		})
	}
}

func TestRunner_AUserUploadWithNoAnswerOrOnlyASoftOneIsNeitherGradedNorFlagged(t *testing.T) {
	for name, finding := range map[string]matching.Finding{"no answer": noAnswer, "soft": softMatch} {
		t.Run(name, func(t *testing.T) {
			w := seed(t, core.GradeD)
			w.asUserUpload()
			recorder := &recordingInPlaceStore{}

			if err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, &fixedChecker{finding: finding}, recorder).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil {
				t.Fatalf("ExecuteUpgrade: %v", err)
			}

			if len(recorder.records) != 1 || recorder.records[0].Grade != "" || recorder.records[0].UserUploadMismatch {
				t.Errorf("records = %+v, want only the generation stamped", recorder.records)
			}
			if w.source.finds != 0 {
				t.Errorf("searches = %d, want 0 for a user's file", w.source.finds)
			}
		})
	}
}

func TestRunner_ACheckThatFailsRecordsNothingAndReportsTheError(t *testing.T) {
	w := seed(t, core.GradeC)
	w.storedEvidence(evidenceFor(core.GradeC, core.OfficialAudio))
	recorder := &recordingInPlaceStore{}
	acoustIDDown := errors.New("acoustid unreachable")

	err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, &fixedChecker{err: acoustIDDown}, recorder).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})

	if !errors.Is(err, acoustIDDown) {
		t.Errorf("ExecuteUpgrade = %v, want the outage reported", err)
	}
	if len(recorder.records) != 0 || w.source.finds != 0 {
		t.Errorf("records = %+v, searches = %d, want nothing recorded and no download on a failed check", recorder.records, w.source.finds)
	}
	if recorder.errCount != 1 {
		t.Errorf("failures noted = %d, want 1 so the track waits its turn and the count grows", recorder.errCount)
	}
}

func TestRunner_AfterThreeFailedChecksTheTrackFallsThroughToReacquire(t *testing.T) {
	w := seed(t, core.GradeC)
	w.storedEvidence(evidenceFor(core.GradeC, core.OfficialAudio))
	recorder := &recordingInPlaceStore{}
	runner := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, &fixedChecker{err: errors.New("fpcalc cannot decode")}, recorder)

	for try := 1; try <= 2; try++ {
		if err := runner.ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err == nil {
			t.Fatalf("try %d: ExecuteUpgrade = nil, want the failed check reported", try)
		}
	}
	if w.source.finds != 0 {
		t.Fatalf("sources searched %d times before the third failure, want 0", w.source.finds)
	}
	if err := runner.ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil && !errors.Is(err, pipeline.ErrKept) {
		t.Fatalf("third try: %v", err)
	}

	if w.source.finds != 1 {
		t.Errorf("sources searched %d times, want 1 once the check has failed three times", w.source.finds)
	}
	if len(recorder.records) != 1 || recorder.records[0].Generation != core.PipelineGeneration || recorder.records[0].Grade != "" {
		t.Errorf("records = %+v, want the generation stamped so the check is not repeated", recorder.records)
	}
}

func TestRunner_APreviewMatchAboveTheOfficialCutGradesBAndStillLooksForABetterSource(t *testing.T) {
	w := seed(t, core.GradeD)
	w.storedEvidence(evidenceFor(core.GradeD, core.OfficialAudio))
	recorder := &recordingInPlaceStore{}

	if err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, &fixedChecker{finding: looseHit}, recorder).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil && !errors.Is(err, pipeline.ErrKept) {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}

	if len(recorder.records) != 1 || recorder.records[0].Grade != "B" || recorder.records[0].Verdict != "preview" || recorder.records[0].BitErrorRate != 0.15 {
		t.Errorf("records = %+v, want B with the preview verdict and the bit error rate kept", recorder.records)
	}
	if w.source.finds != 1 {
		t.Errorf("sources searched %d times, want 1: B is below A", w.source.finds)
	}
}

func judgedEvidence(g core.Grade, inPlaceGeneration int) core.StoredEvidence {
	return core.StoredEvidence{
		Acquisition: core.AcquisitionEvidence{Grade: g, SourceKind: core.OfficialAudio},
		Upgrade:     core.UpgradeProgress{InPlaceGeneration: inPlaceGeneration},
	}
}

func TestRunner_ATrackGradedBestAvailableIsNeitherCheckedNorReplaced(t *testing.T) {
	w := seed(t, core.BestAvailable)
	w.storedEvidence(judgedEvidence(core.BestAvailable, 0))
	checker := &fixedChecker{finding: otherTake}
	recorder := &recordingInPlaceStore{}

	err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, checker, recorder).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})

	if err != nil || checker.calls != 0 || len(recorder.records) != 0 || w.source.finds != 0 {
		t.Errorf("err = %v, checks = %d, records = %+v, searches = %d, want the track left alone", err, checker.calls, recorder.records, w.source.finds)
	}
	if row := w.committed(); *row.AudioRef != originalRef {
		t.Errorf("audio_ref = %v, want the original file", row.AudioRef)
	}
}

func TestRunner_AGradeATrackNotYetCheckedThisGenerationIsCheckedAndKeptWhenNothingStandsAgainstIt(t *testing.T) {
	w := seed(t, core.GradeA)
	w.storedEvidence(judgedEvidence(core.GradeA, 0))
	checker := &fixedChecker{finding: noAnswer}
	recorder := &recordingInPlaceStore{}

	err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, checker, recorder).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})

	if err != nil || checker.calls != 1 || w.source.finds != 0 {
		t.Errorf("err = %v, checks = %d, searches = %d, want one check and no re-acquire: unknown changes nothing", err, checker.calls, w.source.finds)
	}
	if len(recorder.records) != 1 || recorder.records[0].Grade != "" || recorder.records[0].Generation != core.PipelineGeneration {
		t.Errorf("records = %+v, want the generation stamped and the grade left alone", recorder.records)
	}
}

func TestRunner_AGradeATrackCheckedThisGenerationIsSkipped(t *testing.T) {
	w := seed(t, core.GradeA)
	w.storedEvidence(judgedEvidence(core.GradeA, core.PipelineGeneration))
	checker := &fixedChecker{finding: otherTake}

	err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, checker, &recordingInPlaceStore{}).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})

	if err != nil || checker.calls != 0 || w.source.finds != 0 {
		t.Errorf("err = %v, checks = %d, searches = %d, want the top grade skipped", err, checker.calls, w.source.finds)
	}
}

func TestRunner_AWrongLengthGradeAIsLoweredAndReacquired(t *testing.T) {
	w := seed(t, core.GradeA)
	w.storedEvidence(judgedEvidence(core.GradeA, 0))
	wrongLength := matching.Finding{Verdict: "hard", Fingerprint: core.FingerprintApproximates, Basis: "acoustid", Score: 0.97, Lowers: true}
	recorder := &recordingInPlaceStore{}

	err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, &fixedChecker{finding: wrongLength}, recorder).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})

	if err != nil && !errors.Is(err, pipeline.ErrKept) {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}
	if len(recorder.records) != 1 || recorder.records[0].Grade != "B" || !recorder.records[0].MayLower {
		t.Errorf("records = %+v, want B recorded with permission to lower the stored A", recorder.records)
	}
	if w.source.finds != 1 {
		t.Errorf("sources searched %d times, want 1: a lowered grade is repaired by the lane", w.source.finds)
	}
}

func TestRunner_AProvenButNotLoweringFindingNeverLowersAStoredGrade(t *testing.T) {
	w := seed(t, core.GradeA)
	w.storedEvidence(judgedEvidence(core.GradeA, 0))
	recorder := &recordingInPlaceStore{}

	err := w.checkedRunner(pipeline.RunnerConfig{MaxTries: 3}, &fixedChecker{finding: softMatch}, recorder).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})

	if err != nil || w.source.finds != 0 {
		t.Errorf("err = %v, searches = %d, want the stored A kept: weaker evidence now does not lower it", err, w.source.finds)
	}
	if len(recorder.records) != 1 || recorder.records[0].MayLower {
		t.Errorf("records = %+v, want no permission to lower", recorder.records)
	}
}

type deletedTrackInPlaceStore struct{ recordingInPlaceStore }

func (*deletedTrackInPlaceStore) NoteInPlaceError(context.Context, ids.TrackId) (int, error) {
	return 0, fmt.Errorf("note in place failure: %w", core.ErrTrackMissing)
}

func TestRunner_ATrackDeletedBeforeItsFailedCheckIsNotedEndsAsALostLeaseAndPublishesNothing(t *testing.T) {
	logs := logging.CaptureText(t, slog.LevelInfo)
	w, published := seed(t, core.GradeC), &publisher{}
	recorder := &deletedTrackInPlaceStore{}

	err := w.pacedRunner(published, 1, pipeline.InPlacePorts{Checker: &fixedChecker{err: errors.New("no file")}, Recorder: recorder}).
		ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})

	if !errors.Is(err, core.ErrLeaseLost) || w.source.finds != 0 || len(recorder.records) != 0 || published.published != 0 {
		t.Errorf("ExecuteUpgrade = %v after %d searches, %d verdicts and %d events, want ErrLeaseLost and nothing done for a deleted track", err, w.source.finds, len(recorder.records), published.published)
	}
	wantTrackMissingAtInfo(t, logs.String(), w.trackId)
}

type unmatchedInPlaceStore struct {
	recordingInPlaceStore
	meanwhile func()
}

func (s *unmatchedInPlaceStore) RecordInPlace(context.Context, ids.TrackId, core.InPlaceRecord) (bool, error) {
	s.meanwhile()
	return false, nil
}

const fileChangedAtInfo = "level=INFO msg=acquisition.upgrade_in_place_file_changed"

type unmatchedVerdict struct {
	finding      matching.Finding
	userUpload   bool
	wantSearches int
}

func unmatchedVerdicts() map[string]unmatchedVerdict {
	return map[string]unmatchedVerdict{
		"a proven file":          {finding: replaceHardMatch},
		"a wrong file":           {finding: otherTake, wantSearches: 1},
		"a proven user upload":   {finding: replaceHardMatch, userUpload: true},
		"a file nobody can tell": {finding: noAnswer, wantSearches: 1},
	}
}

type unmatchedRun struct {
	err       error
	logged    string
	published int
}

func (v unmatchedVerdict) run(w *world, meanwhile func()) unmatchedRun {
	logs, published := logging.CaptureText(w.t, slog.LevelInfo), &publisher{}
	w.storedEvidence(evidenceFor(core.GradeC, core.OfficialAudio))
	if v.userUpload {
		w.asUserUpload()
	}
	wired := pipeline.InPlacePorts{Checker: &fixedChecker{finding: v.finding}, Recorder: &unmatchedInPlaceStore{meanwhile: meanwhile}}
	err := w.pacedRunner(published, 1, wired).ExecuteUpgrade(w.t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})
	return unmatchedRun{err: err, logged: logs.String(), published: published.published}
}

func TestRunner_ATrackDeletedDuringASuccessfulCheckEndsAsALostLeaseAndPublishesNothing(t *testing.T) {
	for name, verdict := range unmatchedVerdicts() {
		t.Run(name, func(t *testing.T) {
			w := seed(t, core.GradeC)

			got := verdict.run(w, func() { w.tracks.DeleteTrack(w.trackId) })

			if !errors.Is(got.err, core.ErrLeaseLost) || w.source.finds != 0 || got.published != 0 {
				t.Errorf("ExecuteUpgrade = %v after %d searches and %d events, want ErrLeaseLost and nothing done for a deleted track", got.err, w.source.finds, got.published)
			}
			if strings.Contains(got.logged, fileChangedAtInfo) {
				t.Errorf("logged %q, want no changed file: there is no track to have one", got.logged)
			}
			wantTrackMissingAtInfo(t, got.logged, w.trackId)
		})
	}
}

func TestRunner_AFileChangedDuringItsCheckIsLoggedAndTheRunGoesOn(t *testing.T) {
	for name, verdict := range unmatchedVerdicts() {
		t.Run(name, func(t *testing.T) {
			w := seed(t, core.GradeC)

			got := verdict.run(w, func() {})

			if settled := verdict.wantSearches == 0; errors.Is(got.err, core.ErrLeaseLost) || (settled && got.err != nil) || w.source.finds != verdict.wantSearches {
				t.Errorf("ExecuteUpgrade = %v after %d searches, want %d searches and no lost lease: the track still exists", got.err, w.source.finds, verdict.wantSearches)
			}
			if !strings.Contains(got.logged, fileChangedAtInfo+" track_id="+w.trackId.String()) || strings.Contains(got.logged, "acquisition.track_missing") {
				t.Errorf("logged %q, want the changed file and no missing track", got.logged)
			}
		})
	}
}

func TestRunner_InPlaceChecksAreSpreadEvenlyOverTheHour(t *testing.T) {
	now := downloadtest.FixedNow()
	var waits []time.Duration
	w, checker := seed(t, core.GradeC), &fixedChecker{finding: replaceHardMatch}
	w.storedEvidence(evidenceFor(core.GradeC, core.OfficialAudio))
	runner := w.pacedRunner(events.NoopPublisher(), 60, pipeline.InPlacePorts{
		Checker: checker, Recorder: &recordingInPlaceStore{}, Now: func() time.Time { return now },
		Sleep: func(_ context.Context, wait time.Duration) error { waits = append(waits, wait); return nil },
	})
	upgrade := func() {
		if err := runner.ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil {
			t.Fatalf("ExecuteUpgrade: %v", err)
		}
	}

	upgrade()
	upgrade()
	upgrade()
	now = now.Add(10 * time.Minute)
	upgrade()

	if want := []time.Duration{0, time.Minute, 2 * time.Minute, 0}; !slices.Equal(waits, want) || checker.calls != len(want) {
		t.Errorf("waits = %v before %d checks, want %v: 60 an hour is one a minute, and a slot long past is free", waits, checker.calls, want)
	}
}

func TestRunner_ACheckWhoseWaitForASlotIsCancelledNeverRuns(t *testing.T) {
	w, checker := seed(t, core.GradeC), &fixedChecker{finding: replaceHardMatch}
	w.storedEvidence(evidenceFor(core.GradeC, core.OfficialAudio))
	runner := w.pacedRunner(events.NoopPublisher(), 60, pipeline.InPlacePorts{
		Checker: checker, Recorder: &recordingInPlaceStore{},
		Sleep: func(context.Context, time.Duration) error { return context.Canceled },
	})

	err := runner.ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})

	if !errors.Is(err, context.Canceled) || checker.calls != 0 || w.source.finds != 0 {
		t.Errorf("ExecuteUpgrade = %v after %d checks and %d searches, want the cancel and neither", err, checker.calls, w.source.finds)
	}
}
