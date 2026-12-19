package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestFailureReason(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"search", &pipeline.StepError{Step: "search", Err: errors.New("no candidates found")}, "no_match_found"},
		{"select", &pipeline.StepError{Step: "select", Err: errors.New("no candidates passed matching gates")}, "no_match_found"},
		{"download", &pipeline.StepError{Step: "download", Err: errors.New("yt-dlp download: exit 1 (stderr: /home/secret/cookies.txt)")}, "download_failed"},
		{"store", &pipeline.StepError{Step: "store", Err: errors.New("store audio: disk full")}, "storage_failed"},
		{"cancelled (pipeline wrap)", fmt.Errorf("pipeline cancelled: %w", context.Canceled), "acquisition_cancelled"},
		{"cancelled (deadline, wrapped in step)", &pipeline.StepError{Step: "download", Err: fmt.Errorf("no candidate produced acceptable audio: %w", context.DeadlineExceeded)}, "acquisition_cancelled"},
		{"unknown step", &pipeline.StepError{Step: "update_track", Err: errors.New("persist track update: boom")}, "acquisition_failed"},
		{"download throttled on every candidate", &pipeline.StepError{Step: "download", Err: fmt.Errorf(
			"no candidate produced acceptable audio: %w",
			&core.SourceUnavailableError{Source: "ytdlp", Err: errors.New("yt-dlp download: exit status 1 (stderr: HTTP Error 429: Too Many Requests)")},
		)}, "source_unavailable"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pipeline.FailureCodeOf(tt.err)
			if got != tt.want {
				t.Errorf("FailureCodeOf(%q) = %q, want %q", tt.err, got, tt.want)
			}
		})
	}
}

func TestStepName_IsTheOneItsFailureCodeIsKeyedOn(t *testing.T) {
	tests := []struct {
		step     interface{ Name() pipeline.StepName }
		wantName string
		wantCode music.FailureCode
	}{
		{pipeline.NewSearchStep(nil), "search", music.FailureNoMatchFound},
		{pipeline.NewSelectStep(), "select", music.FailureNoMatchFound},
		{mustNewDownloadStep(&fileWritingSearcher{}, scratchfiles.New(), memory.NoopAudioIdentifier(), memory.NoopRecordingLookup(), downloadtest.SilentAudioProber(), memory.NoopVerifySkipRecorder(), pipeline.Unlimited()), "download", music.FailureDownloadFailed},
		{mustNewTagStep(memory.NoopAudioTagger()), "tag", music.FailureAcquisitionFailed},
		{mustNewStoreStep(newFakeAudioStore(), scratchfiles.New(), downloadtest.SilentAudioProber(), pipeline.MustDirectDeleteOrphans(&objectStore{objects: map[core.AudioRef]string{}}), downloadtest.SilentAudioRefLookup()), "store", music.FailureStorageFailed},
		{pipeline.NewUpdateTrackStep(pipeline.UpdateTrackDeps{Evidence: evidence.NewCodec(), Now: clock.Now}, ids.UserId{}, ids.TrackId{}), "update_track", music.FailureAcquisitionFailed},
	}

	for _, tt := range tests {
		t.Run(tt.wantName, func(t *testing.T) {
			name := tt.step.Name()
			code := pipeline.FailureCodeOf(&pipeline.StepError{Step: name, Err: errors.New("boom")})

			if string(name) != tt.wantName {
				t.Errorf("Name() = %q, want %q", name, tt.wantName)
			}
			if code != string(tt.wantCode) {
				t.Errorf("failure code for step %q = %q, want %q", name, code, tt.wantCode)
			}
		})
	}
}

func TestFailureReason_MessageTextAloneIsNotCancellation(t *testing.T) {
	err := errors.New("pipeline cancelled: context canceled")
	if got := pipeline.FailureCodeOf(err); got == "acquisition_cancelled" {
		t.Errorf("FailureCodeOf classified a plain string as cancellation via message text: %q", got)
	}
}

func pendingSong() memory.LedgerTrack {
	return memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{
		ID: ids.NewTrackId(), UserId: ids.NewUserId(ids.Real()),
		Title: "Song", Artist: "Artist", Album: "Album", Status: core.TrackPending,
	}}
}

func acquireService(ledger *memory.Ledger, registry *pipeline.SourceRegistry, store ports.AudioWriter) *downloadtest.AcquisitionServices {
	return downloadtest.NewAcquisitionServices(pipeline.AcquireDeps{Ledger: ledger, Sources: registry, AudioStore: store, Workspace: scratchfiles.New(), Verification: downloadtest.VerificationPorts(), Stages: noStages(deletingFrom(store))}, pipeline.DefaultAcquireSettings())
}

func persistedCode(t *testing.T, ledger *memory.Ledger, id ids.TrackId) music.FailureCode {
	t.Helper()
	got, ok := ledger.Track(id)
	if !ok || got.Status != core.TrackFailed {
		t.Fatalf("track = %+v, want it failed", got)
	}
	code, _ := music.SplitFailureReason(got.FailureReason)
	return code
}

func TestExecute_SourceThatCouldNotAnswer_IsNotReportedAsNoMatch(t *testing.T) {
	tests := []struct {
		name      string
		searchErr error
		want      music.FailureCode
	}{
		{
			name: "every source throttled",
			searchErr: &core.SourceUnavailableError{
				Source: "ytdlp",
				Err:    errors.New("yt-dlp search: exit status 1 (stderr: HTTP Error 429: Too Many Requests)"),
			},
			want: music.FailureSourceUnavailable,
		},
		{
			name:      "the source answered and had nothing",
			searchErr: errors.New("yt-dlp search: 3 lines, 0 parsable"),
			want:      music.FailureNoMatchFound,
		},
		{
			name: "the source found nothing",
			want: music.FailureNoMatchFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			track := pendingSong()
			ledger := memory.NewLedger(track)
			svc := acquireService(ledger, pipeline.NewSourceRegistry(&downloadtest.AnsweringSource{Source: "ytdlp", FindErr: tt.searchErr}), &objectStore{objects: map[core.AudioRef]string{}})

			_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: track.UserId, TrackID: track.ID})

			if code := persistedCode(t, ledger, track.ID); code != tt.want {
				t.Errorf("persisted failure code = %q, want %q", code, tt.want)
			}
		})
	}
}

func TestExecute_AStoreThatFailsWithTheContextLiveKeepsTheStorageReason(t *testing.T) {
	userID, trackID := ids.NewUserId(ids.Real()), ids.NewTrackId()
	ledger := memory.NewLedger(memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{
		ID: trackID, UserId: userID, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours", Status: core.TrackPending,
	}})
	store := &objectStore{objects: map[core.AudioRef]string{}, storeErr: errors.New("put object: connection reset")}
	svc := acquireService(ledger, pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), store)

	err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: userID, TrackID: trackID})

	if got := pipeline.FailureCodeOf(err); got != string(music.FailureStorageFailed) {
		t.Errorf("FailureCodeOf(%v) = %q, want %q", err, got, music.FailureStorageFailed)
	}
	if code := persistedCode(t, ledger, trackID); code != music.FailureStorageFailed {
		t.Errorf("persisted failure code = %q, want %q", code, music.FailureStorageFailed)
	}
}

func TestFailureReason_DropsInternalDetails(t *testing.T) {
	err := &pipeline.StepError{Step: "download", Err: errors.New("yt-dlp download: exit 1 (stderr: /home/secret/cookies.txt)")}
	if reason := pipeline.FailureCodeOf(err); strings.Contains(reason, "cookies") || strings.Contains(reason, "/home") {
		t.Errorf("failure reason leaked internal details: %q", reason)
	}
}

func TestFailureReason_EveryCodeIsKnownToCatalog(t *testing.T) {
	errs := []error{
		errors.New("pipeline cancelled: context canceled"),
		errors.New("unexpected"),
	}
	for _, step := range []pipeline.StepName{"search", "select", "download", "tag", "store", "update_track", "unknown"} {
		errs = append(errs, &pipeline.StepError{Step: step, Err: errors.New("boom")})
	}
	for _, err := range errs {
		code := music.FailureCode(pipeline.FailureCodeOf(err))
		if !code.Known() {
			t.Errorf("FailureCodeOf(%q) = %q, not a catalog failure code", err, code)
		}
		reason := music.JoinFailureReason(code, "all 1 candidate rejected (1 identity)")
		if got, want := music.FailureMessage(&reason), music.FailureMessage(new(string(code))); got != want {
			t.Errorf("summary suffix changed message for %q: %q, want %q", code, got, want)
		}
	}
}

func TestFailureReason_WrappedContextErrorIsCancellationForEveryStep(t *testing.T) {
	for _, step := range []pipeline.StepName{"search", "select", "download", "tag", "store", "update_track"} {
		for _, ctxErr := range []error{context.Canceled, context.DeadlineExceeded} {
			err := &pipeline.StepError{Step: step, Err: errors.Join(errors.New("adapter failed"), ctxErr)}
			if got := pipeline.FailureCodeOf(err); got != string(music.FailureAcquisitionCancelled) {
				t.Errorf("FailureCodeOf(%s, %v) = %q, want %q", step, ctxErr, got, music.FailureAcquisitionCancelled)
			}
		}
	}
}

func TestFailureReason_DownloadStepWrappingNoConfidentMatch(t *testing.T) {
	err := &pipeline.StepError{Step: "download", Err: fmt.Errorf("select: %w", pipeline.ErrNoConfidentMatch)}

	got := pipeline.FailureCodeOf(err)

	if got != "no_confident_match" {
		t.Errorf("FailureCodeOf = %q, want no_confident_match", got)
	}
	if msg := music.FailureMessage(&got); msg != "Couldn't find this track" {
		t.Errorf("FailureMessage = %q, want %q", msg, "Couldn't find this track")
	}
	if !music.FailureNoConfidentMatch.Known() {
		t.Error("FailureNoConfidentMatch is not Known()")
	}
}

func TestExecute_AFirstTierOutageSurvivesAnEmptyFallback(t *testing.T) {
	track := pendingSong()
	ledger := memory.NewLedger(track)
	svc := acquireService(ledger, downloadtest.FirstTierOutage(), &objectStore{objects: map[core.AudioRef]string{}})

	execErr := svc.Execute(t.Context(), core.AcquisitionJob{UserID: track.UserId, TrackID: track.ID})

	if got := pipeline.FailureCodeOf(execErr); got != string(music.FailureSourceUnavailable) {
		t.Errorf("failure code = %q, want source_unavailable: the first tier was down, not empty", got)
	}
}

func TestExecute_ABrokenSearchBesideEmptyResultsIsNotNoMatch(t *testing.T) {
	track := pendingSong()
	ledger := memory.NewLedger(track)
	svc := acquireService(ledger, downloadtest.BrokenSearchBesideEmptyResults(), &objectStore{objects: map[core.AudioRef]string{}})

	execErr := svc.Execute(t.Context(), core.AcquisitionJob{UserID: track.UserId, TrackID: track.ID})

	if got := pipeline.FailureCodeOf(execErr); got != string(music.FailureAcquisitionFailed) {
		t.Errorf("failure code = %q, want acquisition_failed", got)
	}
	if code := persistedCode(t, ledger, track.ID); code != music.FailureAcquisitionFailed {
		t.Errorf("persisted failure code = %q, want acquisition_failed", code)
	}
}

func TestFailureCode_OwnTimeoutIsReportedAsSourceUnavailable(t *testing.T) {
	err := fmt.Errorf("%w: %w", pipeline.ErrAcquisitionTimedOut, &pipeline.StepError{Step: "download", Err: context.DeadlineExceeded})

	if got := pipeline.FailureCodeOf(err); got != "source_unavailable" {
		t.Errorf("FailureCodeOf = %q, want source_unavailable", got)
	}
}
