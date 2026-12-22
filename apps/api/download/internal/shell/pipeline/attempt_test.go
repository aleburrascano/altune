package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/attempts"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"altune/api/shared/ids/idstest"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/redact"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type sequenceFetcher struct {
	errs  []error
	calls int
}

func (f *sequenceFetcher) Fetch(_ context.Context, _ core.AudioCandidate, _ string) (core.FetchedAudio, error) {
	err := f.errs[f.calls]
	f.calls++
	return fetchedFrom("", err)
}

func TestDownloadStep_WidthOne_EarlierUnavailableSurvivesADifferentLastFailure(t *testing.T) {
	fetcher := &sequenceFetcher{errs: []error{
		&core.SourceUnavailableError{Source: "ytdlp", Err: errors.New("HTTP Error 429")},
		errors.New("exit 1"),
	}}
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{downloadtest.Candidate("u1"), downloadtest.Candidate("u2")}}

	_, err := newTestDownloadStep(fetcher, withTestVerifyWidth(1)).Execute(t.Context(), ac, pipeline.AfterSelect{})

	if code := failureCodeOf(&pipeline.StepError{Step: pipeline.StepNameDownload, Err: err}); code != music.FailureSourceUnavailable {
		t.Fatalf("failure code = %s, want %s", code, music.FailureSourceUnavailable)
	}
}

func TestDownloadStep_AllCandidatesWrongDuration_Errors(t *testing.T) {
	searcher := &fileWritingSearcher{writeFile: true}
	prober := &queueProber{durations: []float64{840}}
	step := newTestDownloadStep(searcher, withTestProber(prober))

	ac := &pipeline.AcquisitionContext{
		Track:  pipeline.TrackRef{Title: "How Sweet", Artist: "NewJeans", CatalogDuration: music.KnownTrackLength(226)},
		Ranked: []core.AudioCandidate{downloadtest.Candidate("https://youtube.com/watch?v=bloated", downloadtest.WithDuration(840))},
	}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err == nil {
		t.Fatal("expected an error when no candidate matches the expected duration")
	}
	if ac.TempPath != "" {
		t.Errorf("TempPath must stay empty when all candidates are rejected, got %q", ac.TempPath)
	}
}

type cancellingProber struct{ cancel context.CancelFunc }

func (p cancellingProber) ProbeDuration(_ context.Context, _ string) (music.TrackLength, error) {
	return music.KnownTrackLength(226), nil
}

func (p cancellingProber) ValidateDecodable(_ context.Context, _ string) error {
	p.cancel()
	return context.Canceled
}

func rejectionBasisOf(ac *pipeline.AcquisitionContext) core.RejectionBasis {
	return core.RejectionBasis{ExpectedSeconds: ac.ExpectedLength().Seconds(), ReferenceMBID: ac.Identity.MBID}
}

func TestDownloadStep_DecodeCancelled_RecordsNoLastingRejection(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestProber(cancellingProber{cancel: cancel}))
	ac := &pipeline.AcquisitionContext{
		Track:  pipeline.TrackRef{ID: ids.TrackIdFromUUID(idstest.Named("t1")), Title: "X", Artist: "Y", CatalogDuration: music.KnownTrackLength(226)},
		Ranked: []core.AudioCandidate{downloadtest.Candidate("https://youtube.com/watch?v=abc", downloadtest.WithDuration(226))},
	}

	_, err := step.Execute(ctx, ac, pipeline.AfterSelect{})

	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("Execute error = %v, want one wrapping context.Canceled", err)
	}
	if recs := pipeline.LastingRejections(ac.Rejections, ac.Track.ID, rejectionBasisOf(ac)); len(recs) != 0 {
		t.Errorf("lasting rejection records = %+v, want none for a cancelled decode", recs)
	}
}

func TestDownloadStep_DecodeFailureWithLiveContext_RecordsUndecodable(t *testing.T) {
	prober := &queueProber{
		durations:  []float64{226},
		decodeErrs: []error{errors.New("audio stream failed to decode")},
	}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestProber(prober))
	ac := &pipeline.AcquisitionContext{
		Track:  pipeline.TrackRef{ID: ids.TrackIdFromUUID(idstest.Named("t1")), Title: "X", Artist: "Y", CatalogDuration: music.KnownTrackLength(226)},
		Ranked: []core.AudioCandidate{downloadtest.Candidate("https://youtube.com/watch?v=abcabcabcab", downloadtest.WithDuration(226))},
	}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err == nil {
		t.Fatal("expected an error when the only candidate is undecodable")
	}
	recs := pipeline.LastingRejections(ac.Rejections, ac.Track.ID, rejectionBasisOf(ac))
	if len(recs) != 1 || recs[0].Reason != string(pipeline.RejectUndecodable) {
		t.Errorf("lasting rejection records = %+v, want one undecodable", recs)
	}
}

func TestDownloadStep_AllUndecodable_Errors(t *testing.T) {
	searcher := &fileWritingSearcher{writeFile: true}
	prober := &queueProber{
		durations:  []float64{226},
		decodeErrs: []error{errors.New("audio stream failed to decode")},
	}
	step := newTestDownloadStep(searcher, withTestProber(prober))

	ac := &pipeline.AcquisitionContext{
		Track:  pipeline.TrackRef{Title: "X", Artist: "Y", CatalogDuration: music.KnownTrackLength(226)},
		Ranked: []core.AudioCandidate{downloadtest.Candidate("https://youtube.com/watch?v=corruptAAAA", downloadtest.WithDuration(226))},
	}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err == nil {
		t.Fatal("expected an error when the only candidate is undecodable")
	}
	if ac.TempPath != "" {
		t.Errorf("TempPath must stay empty when the candidate is rejected, got %q", ac.TempPath)
	}
}

func searchThenDownloadRejectingAll(t *testing.T, down findOnlySource) (core.AcquisitionJob, error) {
	t.Helper()
	healthy := findOnlySource{
		name:       "healthy",
		candidates: []core.AudioCandidate{downloadtest.Candidate("https://example.com/a")},
		fetchErr:   errors.New("exit 1"),
	}
	registry := pipeline.NewSourceRegistry(down, healthy)
	ctx := t.Context()
	job := core.AcquisitionJob{Attempt: 1}
	ac := &pipeline.AcquisitionContext{Job: job}
	if _, err := pipeline.NewSearchStep(registry).Execute(ctx, ac, pipeline.PipelineStart{}); err != nil {
		t.Fatalf("search: %v", err)
	}
	ac.Ranked = ac.Candidates
	_, err := newTestDownloadStep(registry).Execute(ctx, ac, pipeline.AfterSelect{})
	if err == nil {
		t.Fatal("expected a download error")
	}
	return job, errtest.Surface(err)
}

func TestDownloadStep_SearchOutageWithAllSurvivorsRejected_IsRetryable(t *testing.T) {
	down := findOnlySource{name: "down", err: &core.SourceUnavailableError{Source: "down", Err: errors.New("429")}}

	job, err := searchThenDownloadRejectingAll(t, down)

	if !core.IsSourceUnavailable(err) || !pipeline.WillRetry(job, err) {
		t.Fatalf("err = %v, want a retryable source-unavailable failure", err)
	}
}

func TestDownloadStep_HealthySourcesAllRejected_StaysPermanent(t *testing.T) {
	quiet := findOnlySource{name: "quiet"}

	job, err := searchThenDownloadRejectingAll(t, quiet)

	if core.IsSourceUnavailable(err) || pipeline.WillRetry(job, err) {
		t.Fatalf("err = %v, want a permanent failure", err)
	}
}

func TestDownloadStep_CleanHoldBeatsAHigherRankedOtherVersionHold(t *testing.T) {
	fetcher := newGatedFetcher(nil)
	identifier := &urlIdentifier{fetcher: fetcher, matches: map[string]core.RecordingMatch{"edit": hardMatch()}}
	ac := heldTrackContext(
		downloadtest.Candidate(
			"edit",
			downloadtest.WithTitle("Sunglasses at Night (Radio Edit)"),
			downloadtest.WithChannel("Corey Hart - Topic"),
			downloadtest.WithDuration(236),
		),
		downloadtest.Candidate(
			"clean",
			downloadtest.WithTitle("Sunglasses at Night"),
			downloadtest.WithChannel("Corey Hart - Topic"),
			downloadtest.WithDuration(236),
		),
	)
	step := newTestDownloadStep(fetcher, withTestIdentifier(identifier))

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	if ac.Selected == nil || ac.Selected.URL != "clean" {
		t.Fatalf("selected = %+v, want the clean hold", ac.Selected)
	}
	if !ac.BestEffort || ac.Provenance() != music.ProvenanceBestEffort {
		t.Errorf("a held selection must be best_effort, got BestEffort=%v provenance=%q", ac.BestEffort, ac.Provenance())
	}
	if _, err := os.Stat(fetcher.dirOf("edit")); !os.IsNotExist(err) {
		t.Errorf("the displaced other-version hold's temp dir should be removed, stat err = %v", err)
	}
}

func TestDownloadStep_OtherVersionOfTheWrongLengthIsNeverStored(t *testing.T) {
	fetcher := newGatedFetcher(nil)
	ac := heldTrackContext(downloadtest.Candidate(
		"edit",
		downloadtest.WithTitle("Sunglasses at Night (Radio Edit)"),
		downloadtest.WithChannel("Corey Hart - Topic"),
		downloadtest.WithDuration(236),
	))
	prober := scriptedProber{duration: 245}
	step := newTestDownloadStep(fetcher, withTestProber(prober))

	_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})

	if !errors.Is(err, pipeline.ErrNoConfidentMatch) {
		t.Fatalf("err = %v, want ErrNoConfidentMatch", err)
	}
}

func TestDownloadStep_EveryCandidateTimingOutIsTransient(t *testing.T) {
	fetcher := &scriptedSourceFetcher{hangURL: "u1", calls: map[core.SourceName]int{}}
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{downloadtest.Candidate("u1", downloadtest.WithSource("ytmusic"))}}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	_, err := newTestDownloadStep(fetcher, withTestCandidateTimeout(20*time.Millisecond)).Execute(ctx, ac, pipeline.AfterSelect{})

	if code := failureCodeOf(&pipeline.StepError{Step: pipeline.StepNameDownload, Err: err}); code != music.FailureSourceUnavailable {
		t.Fatalf("failure code = %s, want %s (err=%v)", code, music.FailureSourceUnavailable, err)
	}
	if !pipeline.WillRetry(core.AcquisitionJob{Attempt: 1}, err) {
		t.Fatalf("willRetry = false for %v", err)
	}
}

func TestDownloadStep_UnavailableSourceIsFetchedOncePerJob(t *testing.T) {
	for _, width := range []int{1, 2} {
		t.Run(fmt.Sprintf("width%d", width), func(t *testing.T) {
			fetcher := &scriptedSourceFetcher{unavailable: "ytdlp", calls: map[core.SourceName]int{}}
			ranked := make([]core.AudioCandidate, 8)
			for i := range ranked {
				ranked[i] = downloadtest.Candidate(fmt.Sprintf("u%d", i), downloadtest.WithSource("ytdlp"))
			}
			ac := &pipeline.AcquisitionContext{Ranked: ranked}

			_, err := newTestDownloadStep(fetcher, withTestVerifyWidth(width)).Execute(t.Context(), ac, pipeline.AfterSelect{})

			if code := failureCodeOf(&pipeline.StepError{Step: pipeline.StepNameDownload, Err: err}); code != music.FailureSourceUnavailable {
				t.Fatalf("failure code = %s, want %s", code, music.FailureSourceUnavailable)
			}
			want := width
			if got := fetcher.calls["ytdlp"]; got != want {
				t.Errorf("fetch calls = %d, want %d", got, want)
			}
		})
	}
}

func assertNoCookiePathInText(t *testing.T, logs, wantMsg string) {
	t.Helper()
	if !strings.Contains(logs, wantMsg) {
		t.Fatalf("expected log %q, got:\n%s", wantMsg, logs)
	}
	if strings.Contains(logs, secretCookiePath) || strings.Contains(logs, "/run/secrets") {
		t.Fatalf("cookie file path leaked into logs:\n%s", logs)
	}
	if !strings.Contains(logs, "exit status 1") {
		t.Fatalf("redaction dropped the diagnostic error text:\n%s", logs)
	}
}

func TestDownloadStep_ACandidatesDownloadErrorNamesTheCandidateAndRedactsTheCookiePath(t *testing.T) {
	logs := logging.CaptureText(t, slog.LevelDebug)
	step := newTestDownloadStep(&fileWritingSearcher{err: ytdlpCookieErr()})
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{downloadtest.Candidate("https://example.com/x", downloadtest.WithSource("youtube"))}}

	_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})

	if err == nil {
		t.Fatal("expected download error")
	}
	if strings.Contains(logs.String(), "exit status 1") {
		t.Errorf("the step logged the error it returns:\n%s", logs.String())
	}
	reported := redact.LogError(err)
	assertNoCookiePathInText(t, reported, "https://example.com/x from youtube")
}

func TestDownloadStep_TheErrorOfEveryFailedCandidateReachesTheStepError(t *testing.T) {
	step := newTestDownloadStep(&fileWritingSearcher{err: errors.New("fetch boom")})
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{
		downloadtest.Candidate("https://example.com/first", downloadtest.WithSource("youtube")),
		downloadtest.Candidate("https://example.com/second", downloadtest.WithSource("youtube")),
	}}

	_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})

	if err == nil || !strings.Contains(err.Error(), "https://example.com/first") || !strings.Contains(err.Error(), "https://example.com/second") {
		t.Errorf("step error = %v, want both candidates' failures in it", err)
	}
}

func TestDownloadStep_AnOtherVersionWithNoKnownLengthIsNeverStored(t *testing.T) {
	fetcher := newGatedFetcher(nil)
	ac := heldTrackContext(downloadtest.Candidate(
		"edit",
		downloadtest.WithTitle("Sunglasses at Night (Radio Edit)"),
		downloadtest.WithChannel("Corey Hart - Topic"),
		downloadtest.WithDuration(236),
	))
	ac.Track.CatalogDuration = music.TrackLength{}
	step := newTestDownloadStep(fetcher, withTestProber(scriptedProber{duration: 236}))

	_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})

	if !errors.Is(err, pipeline.ErrNoConfidentMatch) {
		t.Fatalf("err = %v, want ErrNoConfidentMatch", err)
	}
}

func TestDownloadStep_AFingerprintedOtherVersionWithNoKnownLengthIsNeverStored(t *testing.T) {
	fetcher := newGatedFetcher(nil)
	identifier := &urlIdentifier{fetcher: fetcher, matches: map[string]core.RecordingMatch{"edit": hardMatch()}}
	ac := heldTrackContext(downloadtest.Candidate(
		"edit",
		downloadtest.WithTitle("Sunglasses at Night (Radio Edit)"),
		downloadtest.WithChannel("Corey Hart - Topic"),
		downloadtest.WithDuration(236),
	))
	ac.Track.CatalogDuration = music.TrackLength{}
	step := newTestDownloadStep(fetcher, withTestIdentifier(identifier), withTestProber(scriptedProber{duration: 236}))

	_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})

	if !errors.Is(err, pipeline.ErrNoConfidentMatch) {
		t.Fatalf("err = %v, want ErrNoConfidentMatch", err)
	}
}

func TestDownloadStep_AnOtherVersionIsStoredOrRejectedByItsProbedLength(t *testing.T) {
	tests := []struct {
		name       string
		probed     float64
		rejected   bool
		wantReason string
	}{
		{"on length is stored", 203, false, ""},
		{"exactly the 6s allowance long is stored", 206, false, ""},
		{"exactly the 6s allowance short is stored", 194, false, ""},
		{"just past the allowance long is rejected as an other version", 206.5, true, fmt.Sprintf(attempts.OtherVersionOffLengthFmt, 6.5)},
		{"just past the allowance short is rejected as an other version", 193.5, true, fmt.Sprintf(attempts.OtherVersionOffLengthFmt, -6.5)},
		{"inside the loose window but past the allowance is rejected as an other version", 214, true, fmt.Sprintf(attempts.OtherVersionOffLengthFmt, 14.0)},
		{"30s off is rejected", 230, true, ""},
		{"no probed length is rejected", 0, true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ac := heldTrackContext(downloadtest.Candidate(
				"edit",
				downloadtest.WithTitle("Song (Radio Edit)"),
				downloadtest.WithChannel("Artist - Topic"),
				downloadtest.WithDuration(200),
			))
			ac.Track = pipeline.TrackRef{Title: "Song", Artist: "Artist", CatalogDuration: music.KnownTrackLength(200)}
			step := newTestDownloadStep(newGatedFetcher(nil), withTestProber(scriptedProber{duration: tt.probed}), withTestStepFloor(0))

			_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})

			switch {
			case !tt.rejected:
				if err != nil {
					t.Fatalf("Execute = %v, want the other version stored", err)
				}
			case err == nil:
				t.Fatal("Execute = nil, want the other version refused")
			case tt.wantReason != "":
				if len(ac.Rejections) != 1 || ac.Rejections[0].Reason != tt.wantReason {
					t.Errorf("rejections = %+v, want one with reason %q", ac.Rejections, tt.wantReason)
				}
			}
		})
	}
}

type formatByURLFetcher struct {
	formats map[string]core.SourceFormat
}

func (f *formatByURLFetcher) Fetch(_ context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	path := filepath.Join(outDir, "track.mp3")
	if err := writeFixture(path, []byte("audio-bytes")); err != nil {
		return core.FetchedAudio{}, err
	}
	return core.FetchedAudio{Path: path, Format: f.formats[c.URL]}, nil
}

func selectedAmongMuxedAndAudioOnly(t *testing.T, width int, muxedKind core.CandidateKind) string {
	t.Helper()
	const muxedURL, audioOnlyURL = "https://youtube.com/watch?v=muxed0000000", "https://soundcloud.com/a/audio"
	fetcher := &formatByURLFetcher{formats: map[string]core.SourceFormat{
		muxedURL:     {ID: "18", Kbps: 96},
		audioOnlyURL: {ID: "hls_aac_160k", Kbps: 160},
	}}
	step := mustNewDownloadStep(pipeline.DownloadStepDeps{Fetcher: previewingOrPlain(fetcher), Workspace: osWorkspace{}, Identifier: &stubIdentifier{match: referenceMatch()}}, withTestVerifyWidth(width))
	ac := downloadContext("mb-master")
	ac.Ranked = []core.AudioCandidate{downloadtest.Candidate(muxedURL, downloadtest.WithKind(muxedKind)), downloadtest.Candidate(audioOnlyURL, downloadtest.WithKind(core.KindUpload))}
	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	removeTempDirAfter(t, ac)
	return ac.Selected.URL
}

func TestDownloadStep_AMuxedFallbackYieldsToAnAudioOnlyStreamOfTheSameGrade(t *testing.T) {
	for _, width := range []int{1, 2} {
		if got := selectedAmongMuxedAndAudioOnly(t, width, core.KindUpload); got != "https://soundcloud.com/a/audio" {
			t.Errorf("width %d: selected %s, want the audio-only candidate", width, got)
		}
	}
}

func TestDownloadStep_AMuxedFallbackOfAHigherGradeIsKept(t *testing.T) {
	for _, width := range []int{1, 2} {
		if got := selectedAmongMuxedAndAudioOnly(t, width, core.KindOfficialAudio); got != "https://youtube.com/watch?v=muxed0000000" {
			t.Errorf("width %d: selected %s, want the higher-graded muxed candidate", width, got)
		}
	}
}

func TestDownloadStep_WhenEveryCandidateIsMuxedTheFirstAcceptedFileIsStored(t *testing.T) {
	const firstURL, secondURL = "https://youtube.com/watch?v=first0000000", "https://youtube.com/watch?v=second000000"
	for _, width := range []int{1, 2} {
		fetcher := &formatByURLFetcher{formats: map[string]core.SourceFormat{
			firstURL:  {ID: "18", Kbps: 96},
			secondURL: {ID: "18", Kbps: 96},
		}}
		step := mustNewDownloadStep(pipeline.DownloadStepDeps{Fetcher: previewingOrPlain(fetcher), Workspace: osWorkspace{}, Identifier: &stubIdentifier{match: referenceMatch()}}, withTestVerifyWidth(width))
		ac := downloadContext("mb-master")
		ac.Ranked = []core.AudioCandidate{downloadtest.Candidate(firstURL, downloadtest.WithKind(core.KindUpload)), downloadtest.Candidate(secondURL, downloadtest.WithKind(core.KindUpload))}
		if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
			t.Fatalf("width %d: Execute error: %v", width, err)
		}
		if ac.Selected.URL != firstURL {
			t.Errorf("width %d: selected %s, want the first accepted muxed file", width, ac.Selected.URL)
		}
		if _, err := os.Stat(ac.TempPath); err != nil {
			t.Errorf("width %d: stored file missing: %v", width, err)
		}
		_ = os.RemoveAll(filepath.Dir(ac.TempPath))
	}
}
