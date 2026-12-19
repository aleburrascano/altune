package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/matching"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"altune/api/shared/ids/idstest"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/random"
	"altune/api/shared/redact"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
)

type fileWritingSearcher struct {
	mu        sync.Mutex
	writeFile bool
	err       error
	gotURL    string
	gotDir    string
	calls     int
}

func (s *fileWritingSearcher) Search(_ context.Context, _ string) ([]core.AudioCandidate, error) {
	return nil, nil
}

func (s *fileWritingSearcher) Name() core.SourceName { return "filewriting" }

func (s *fileWritingSearcher) Find(_ context.Context, _ core.FindRequest) ([]core.AudioCandidate, error) {
	return nil, nil
}

func (s *fileWritingSearcher) Fetch(ctx context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	return fetchedFrom(s.Download(ctx, c.URL, outDir))
}

func (s *fileWritingSearcher) Download(_ context.Context, url, outDir string) (string, error) {
	s.mu.Lock()
	s.calls++
	s.gotURL = url
	s.gotDir = outDir
	s.mu.Unlock()
	if s.err != nil {
		return "", s.err
	}
	path := filepath.Join(outDir, "track.mp3")
	if !s.writeFile {
		return path, nil
	}
	if err := writeFixture(path, []byte("audio-bytes")); err != nil {
		return "", err
	}
	return path, nil
}

func removeTempDirAfter(t *testing.T, ac *pipeline.AcquisitionContext) {
	t.Helper()
	t.Cleanup(func() { _ = os.RemoveAll(filepath.Dir(ac.TempPath)) })
}

func TestDownloadStep_Execute_Success(t *testing.T) {
	searcher := &fileWritingSearcher{writeFile: true}
	step := newTestDownloadStep(searcher)
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{downloadtest.Candidate("https://example.com/x")}}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	removeTempDirAfter(t, ac)

	if ac.TempPath == "" {
		t.Fatal("expected TempPath to be set")
	}
	if _, err := os.Stat(ac.TempPath); err != nil {
		t.Errorf("downloaded file should exist: %v", err)
	}
	if searcher.gotURL != "https://example.com/x" {
		t.Errorf("download URL = %q, want the selected candidate URL", searcher.gotURL)
	}
}

func TestDownloadStep_Execute_NoSelected(t *testing.T) {
	step := newTestDownloadStep(&fileWritingSearcher{})
	if _, err := step.Execute(t.Context(), &pipeline.AcquisitionContext{}, pipeline.AfterSelect{}); err == nil {
		t.Fatal("expected error when no candidate is selected")
	}
}

func TestConstructors_RefuseAMissingTempWorkspace(t *testing.T) {
	builders := map[string]func() error{
		"NewDownloadStep": func() error {
			_, err := pipeline.NewDownloadStep(pipeline.DownloadStepDeps{Timeout: clock.NewTimeout, Fetcher: previewingOrPlain(&fileWritingSearcher{}), Identifier: memory.NoopAudioIdentifier(), Lookup: memory.NoopRecordingLookup(), Prober: downloadtest.SilentAudioProber(), Skips: memory.NoopVerifySkipRecorder(), Limit: pipeline.Unlimited(), Now: clock.Now}, pipeline.DefaultDownloadSettings())
			return errtest.Surface(err)
		},
		"NewStoreStep": func() error {
			_, err := pipeline.NewStoreStep(pipeline.StoreStepDeps{Timeout: clock.NewTimeout, Prober: downloadtest.SilentAudioProber(), Orphans: pipeline.MustDirectDeleteOrphans(discardingDeleter{}), Refs: downloadtest.SilentAudioRefLookup(), Sleep: clock.Sleep, Unit: random.Real}, pipeline.StoreSettings{})
			return errtest.Surface(err)
		},
		"NewAcquireTrackAudioService": func() error {
			_, err := pipeline.NewAcquireTrackAudioService(pipeline.AcquireDeps{Verification: downloadtest.VerificationPorts(), Stages: downloadtest.StagePorts()}, pipeline.DefaultAcquireSettings())
			return errtest.Surface(err)
		},
	}
	for name, build := range builders {
		t.Run(name, func(t *testing.T) {
			err := build()

			if !errors.Is(err, pipeline.ErrMissingCollaborator) || !strings.Contains(err.Error(), name) || !strings.Contains(err.Error(), "workspace") {
				t.Errorf("%s error = %v, want ErrMissingCollaborator naming the constructor and the workspace", name, err)
			}
		})
	}
}

func TestConstructors_RefuseAMissingLedgerSourcesFetcherOrAudioStore(t *testing.T) {
	cases := map[string]func() error{
		"ledger": func() error {
			_, err := pipeline.NewAcquireTrackAudioService(pipeline.AcquireDeps{Sources: pipeline.NewSourceRegistry(), AudioStore: newFakeAudioStore(), Workspace: osWorkspace{}, Verification: downloadtest.VerificationPorts(), Stages: downloadtest.StagePorts()}, pipeline.DefaultAcquireSettings())
			return errtest.Surface(err)
		},
		"source registry": func() error {
			_, err := pipeline.NewAcquireTrackAudioService(pipeline.AcquireDeps{Ledger: memory.NewLedger(), AudioStore: newFakeAudioStore(), Workspace: osWorkspace{}, Verification: downloadtest.VerificationPorts(), Stages: downloadtest.StagePorts()}, pipeline.DefaultAcquireSettings())
			return errtest.Surface(err)
		},
		"audio store": func() error {
			_, err := pipeline.NewAcquireTrackAudioService(pipeline.AcquireDeps{Ledger: memory.NewLedger(), Sources: pipeline.NewSourceRegistry(), Workspace: osWorkspace{}, Verification: downloadtest.VerificationPorts(), Stages: downloadtest.StagePorts()}, pipeline.DefaultAcquireSettings())
			return errtest.Surface(err)
		},
		"fetcher": func() error {
			_, err := pipeline.NewDownloadStep(pipeline.DownloadStepDeps{Timeout: clock.NewTimeout, Workspace: osWorkspace{}, Identifier: memory.NoopAudioIdentifier(), Lookup: memory.NoopRecordingLookup(), Prober: downloadtest.SilentAudioProber(), Skips: memory.NoopVerifySkipRecorder(), Limit: pipeline.Unlimited(), Now: clock.Now}, pipeline.DefaultDownloadSettings())
			return errtest.Surface(err)
		},
		"sleeper": func() error {
			_, err := pipeline.NewStoreStep(pipeline.StoreStepDeps{Timeout: clock.NewTimeout, Store: newFakeAudioStore(), Workspace: osWorkspace{}, Prober: downloadtest.SilentAudioProber(), Orphans: pipeline.MustDirectDeleteOrphans(discardingDeleter{}), Refs: downloadtest.SilentAudioRefLookup(), Unit: random.Real}, pipeline.StoreSettings{})
			return errtest.Surface(err)
		},
		"jitter source": func() error {
			_, err := pipeline.NewStoreStep(pipeline.StoreStepDeps{Timeout: clock.NewTimeout, Store: newFakeAudioStore(), Workspace: osWorkspace{}, Prober: downloadtest.SilentAudioProber(), Orphans: pipeline.MustDirectDeleteOrphans(discardingDeleter{}), Refs: downloadtest.SilentAudioRefLookup(), Sleep: clock.Sleep}, pipeline.StoreSettings{})
			return errtest.Surface(err)
		},
		"clock": func() error {
			_, err := pipeline.NewDownloadStep(pipeline.DownloadStepDeps{Timeout: clock.NewTimeout, Fetcher: previewingOrPlain(&fileWritingSearcher{}), Workspace: osWorkspace{}, Identifier: memory.NoopAudioIdentifier(), Lookup: memory.NoopRecordingLookup(), Prober: downloadtest.SilentAudioProber(), Skips: memory.NoopVerifySkipRecorder(), Limit: pipeline.Unlimited()}, pipeline.DefaultDownloadSettings())
			return errtest.Surface(err)
		},
		"timeout clock download step": func() error {
			_, err := pipeline.NewDownloadStep(pipeline.DownloadStepDeps{Fetcher: previewingOrPlain(&fileWritingSearcher{}), Workspace: osWorkspace{}, Identifier: memory.NoopAudioIdentifier(), Lookup: memory.NoopRecordingLookup(), Prober: downloadtest.SilentAudioProber(), Skips: memory.NoopVerifySkipRecorder(), Limit: pipeline.Unlimited(), Now: clock.Now}, pipeline.DefaultDownloadSettings())
			return errtest.Surface(err)
		},
		"timeout clock store step": func() error {
			_, err := pipeline.NewStoreStep(pipeline.StoreStepDeps{Store: newFakeAudioStore(), Workspace: osWorkspace{}, Prober: downloadtest.SilentAudioProber(), Orphans: pipeline.MustDirectDeleteOrphans(discardingDeleter{}), Refs: downloadtest.SilentAudioRefLookup(), Sleep: clock.Sleep, Unit: random.Real}, pipeline.StoreSettings{})
			return errtest.Surface(err)
		},
		"audio store step audio store": func() error {
			_, err := pipeline.NewStoreStep(pipeline.StoreStepDeps{Timeout: clock.NewTimeout, Workspace: osWorkspace{}, Prober: downloadtest.SilentAudioProber(), Orphans: pipeline.MustDirectDeleteOrphans(discardingDeleter{}), Refs: downloadtest.SilentAudioRefLookup(), Sleep: clock.Sleep, Unit: random.Real}, pipeline.StoreSettings{})
			return errtest.Surface(err)
		},
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			missing := name
			for _, step := range []string{" step audio store", " download step", " store step"} {
				missing = strings.TrimSuffix(missing, step)
			}

			err := build()

			if !errors.Is(err, pipeline.ErrMissingCollaborator) || !strings.Contains(err.Error(), missing) {
				t.Errorf("error = %v, want ErrMissingCollaborator naming %q", err, name)
			}
		})
	}
}

func TestConstructors_RefuseAMissingVerificationPort(t *testing.T) {
	cases := map[string]func(*pipeline.VerificationPorts){
		"Identifier":      func(v *pipeline.VerificationPorts) { v.Identifier = nil },
		"RecordingLookup": func(v *pipeline.VerificationPorts) { v.RecordingLookup = nil },
		"Rerecordings":    func(v *pipeline.VerificationPorts) { v.Rerecordings = nil },
		"Previews":        func(v *pipeline.VerificationPorts) { v.Previews = nil },
		"Recordings":      func(v *pipeline.VerificationPorts) { v.Recordings = nil },
	}
	for field, drop := range cases {
		t.Run(field, func(t *testing.T) {
			wiring := downloadtest.VerificationPorts()
			drop(&wiring)

			_, err := pipeline.NewAcquireTrackAudioService(pipeline.AcquireDeps{Workspace: osWorkspace{}, Verification: wiring, Stages: downloadtest.StagePorts()}, pipeline.DefaultAcquireSettings())

			if !errors.Is(err, pipeline.ErrMissingCollaborator) || !strings.Contains(err.Error(), field) {
				t.Errorf("error = %v, want ErrMissingCollaborator naming %s", err, field)
			}
		})
	}
}

func TestConstructors_RefuseAMissingStagePort(t *testing.T) {
	cases := map[string]func(*pipeline.StagePorts){
		"Prober":        func(p *pipeline.StagePorts) { p.Prober = nil },
		"Tagger":        func(p *pipeline.StagePorts) { p.Tagger = nil },
		"Rejections":    func(p *pipeline.StagePorts) { p.Rejections = nil },
		"StoredAudio":   func(p *pipeline.StagePorts) { p.StoredAudio = nil },
		"Orphans":       func(p *pipeline.StagePorts) { p.Orphans = nil },
		"Skips":         func(p *pipeline.StagePorts) { p.Skips = nil },
		"SourceKeys":    func(p *pipeline.StagePorts) { p.SourceKeys = nil },
		"Events":        func(p *pipeline.StagePorts) { p.Events = nil },
		"DownloadLimit": func(p *pipeline.StagePorts) { p.DownloadLimit = nil },
		"Observer":      func(p *pipeline.StagePorts) { p.Observer = nil },
		"Sleep":         func(p *pipeline.StagePorts) { p.Sleep = nil },
		"Timeout":       func(p *pipeline.StagePorts) { p.Timeout = nil },
		"Now":           func(p *pipeline.StagePorts) { p.Now = nil },
		"Unit":          func(p *pipeline.StagePorts) { p.Unit = nil },
	}
	for field, drop := range cases {
		t.Run(field, func(t *testing.T) {
			stages := downloadtest.StagePorts()
			drop(&stages)

			_, err := pipeline.NewAcquireTrackAudioService(pipeline.AcquireDeps{Workspace: osWorkspace{}, Verification: downloadtest.VerificationPorts(), Stages: stages}, pipeline.DefaultAcquireSettings())

			if !errors.Is(err, pipeline.ErrMissingCollaborator) || !strings.Contains(err.Error(), field) {
				t.Errorf("error = %v, want ErrMissingCollaborator naming %s", err, field)
			}
		})
	}
}

func TestCoreSteps_RefuseAMissingCollaborator(t *testing.T) {
	_, err := pipeline.CoreSteps(pipeline.CoreStepDeps{Timeout: clock.NewTimeout, Sources: pipeline.NewSourceRegistry(), Now: clock.Now, Workspace: osWorkspace{}}, pipeline.DefaultDownloadSettings(), pipeline.StoreSettings{})

	for _, name := range []string{"identifier", "tagger", "prober", "download limit", "orphan recorder"} {
		if !errors.Is(err, pipeline.ErrMissingCollaborator) || !strings.Contains(err.Error(), name) {
			t.Errorf("error = %v, want ErrMissingCollaborator naming the %s", err, name)
		}
	}
}

func TestNewDownloadStep_RefusesAMissingCollaborator(t *testing.T) {
	builders := map[string]func() error{
		"identifier": func() error {
			_, err := pipeline.NewDownloadStep(pipeline.DownloadStepDeps{Timeout: clock.NewTimeout, Workspace: osWorkspace{}, Lookup: memory.NoopRecordingLookup(), Prober: downloadtest.SilentAudioProber(), Skips: memory.NoopVerifySkipRecorder(), Limit: pipeline.Unlimited(), Now: clock.Now}, pipeline.DefaultDownloadSettings())
			return errtest.Surface(err)
		},
		"recording lookup": func() error {
			_, err := pipeline.NewDownloadStep(pipeline.DownloadStepDeps{Timeout: clock.NewTimeout, Workspace: osWorkspace{}, Identifier: memory.NoopAudioIdentifier(), Prober: downloadtest.SilentAudioProber(), Skips: memory.NoopVerifySkipRecorder(), Limit: pipeline.Unlimited(), Now: clock.Now}, pipeline.DefaultDownloadSettings())
			return errtest.Surface(err)
		},
		"prober": func() error {
			_, err := pipeline.NewDownloadStep(pipeline.DownloadStepDeps{Timeout: clock.NewTimeout, Workspace: osWorkspace{}, Identifier: memory.NoopAudioIdentifier(), Lookup: memory.NoopRecordingLookup(), Skips: memory.NoopVerifySkipRecorder(), Limit: pipeline.Unlimited(), Now: clock.Now}, pipeline.DefaultDownloadSettings())
			return errtest.Surface(err)
		},
		"skip recorder": func() error {
			_, err := pipeline.NewDownloadStep(pipeline.DownloadStepDeps{Timeout: clock.NewTimeout, Workspace: osWorkspace{}, Identifier: memory.NoopAudioIdentifier(), Lookup: memory.NoopRecordingLookup(), Prober: downloadtest.SilentAudioProber(), Limit: pipeline.Unlimited(), Now: clock.Now}, pipeline.DefaultDownloadSettings())
			return errtest.Surface(err)
		},
		"download limit": func() error {
			_, err := pipeline.NewDownloadStep(pipeline.DownloadStepDeps{Timeout: clock.NewTimeout, Workspace: osWorkspace{}, Identifier: memory.NoopAudioIdentifier(), Lookup: memory.NoopRecordingLookup(), Prober: downloadtest.SilentAudioProber(), Skips: memory.NoopVerifySkipRecorder(), Now: clock.Now}, pipeline.DefaultDownloadSettings())
			return errtest.Surface(err)
		},
	}
	for port, build := range builders {
		t.Run(port, func(t *testing.T) {
			err := build()

			if !errors.Is(err, pipeline.ErrMissingCollaborator) || !strings.Contains(err.Error(), port) {
				t.Errorf("error = %v, want ErrMissingCollaborator naming the %s", err, port)
			}
		})
	}
}

func TestDownloadStep_Execute_DownloadError_CleansTempDir(t *testing.T) {
	searcher := &fileWritingSearcher{err: errors.New("boom")}
	step := newTestDownloadStep(searcher)
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{downloadtest.Candidate("https://example.com/x")}}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err == nil {
		t.Fatal("expected download error")
	}
	if ac.TempPath != "" {
		t.Errorf("TempPath must stay empty on failure, got %q", ac.TempPath)
	}
	if _, err := os.Stat(searcher.gotDir); searcher.gotDir != "" && !os.IsNotExist(err) {
		t.Errorf("temp dir %q should be removed after a download error", searcher.gotDir)
	}
}

func TestDownloadStep_Rollback_RemovesTempFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "track.mp3")
	if err := writeFixture(file, []byte("x")); err != nil {
		t.Fatal(err)
	}

	step := newTestDownloadStep(&fileWritingSearcher{})
	if err := step.Rollback(t.Context(), &pipeline.AcquisitionContext{TempPath: file}); err != nil {
		t.Fatalf("Rollback error: %v", err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Error("temp file should be removed after rollback")
	}
}

type cancellingFetcher struct {
	cancel func()
	err    error
	calls  atomic.Int32
}

func (f *cancellingFetcher) Fetch(_ context.Context, _ core.AudioCandidate, _ string) (core.FetchedAudio, error) {
	f.calls.Add(1)
	if f.cancel != nil {
		f.cancel()
	}
	return fetchedFrom("", f.err)
}

func TestDownloadStep_CancelledMidLoop_ReportsCancellationAndStops(t *testing.T) {
	for _, tt := range []struct {
		name    string
		ctxErr  error
		newCtx  func() (context.Context, context.CancelFunc)
		fetch   error
		wantMax int
	}{
		{
			name:  "cancel mid-loop, adapter drops ctx cause",
			fetch: errors.New("yt-dlp: exit 1"),
			newCtx: func() (context.Context, context.CancelFunc) {
				return context.WithCancel(t.Context())
			},
			wantMax: pipeline.ProdVerifyWidth,
		},
		{
			name:  "cancel mid-loop, adapter wraps ctx cause",
			fetch: context.Canceled,
			newCtx: func() (context.Context, context.CancelFunc) {
				return context.WithCancel(t.Context())
			},
			wantMax: pipeline.ProdVerifyWidth,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := tt.newCtx()
			defer cancel()
			fetcher := &cancellingFetcher{cancel: cancel, err: tt.fetch}
			step := newTestDownloadStep(fetcher)
			ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{
				downloadtest.Candidate("https://example.com/a"),
				downloadtest.Candidate("https://example.com/b"),
				downloadtest.Candidate("https://example.com/c"),
			}}

			_, err := step.Execute(ctx, ac, pipeline.AfterSelect{})
			if err == nil {
				t.Fatal("expected an error from a cancelled download")
			}
			if got := pipeline.FailureCodeOf(&pipeline.StepError{Step: "download", Err: err}); got != string(music.FailureAcquisitionCancelled) {
				t.Errorf("failureReason = %q, want %q", got, music.FailureAcquisitionCancelled)
			}
			if got := int(fetcher.calls.Load()); got > tt.wantMax {
				t.Errorf("attempted %d candidates after cancellation, want <= %d (the one window already in flight)", got, tt.wantMax)
			}
		})
	}
}

func TestDownloadStep_CancelledOnLastCandidate_ReportsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	fetcher := &cancellingFetcher{cancel: cancel, err: errors.New("connection reset")}
	step := newTestDownloadStep(fetcher)
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{downloadtest.Candidate("https://example.com/only")}}

	_, err := step.Execute(ctx, ac, pipeline.AfterSelect{})
	if err == nil {
		t.Fatal("expected an error from a cancelled download")
	}
	if got := pipeline.FailureCodeOf(&pipeline.StepError{Step: "download", Err: err}); got != string(music.FailureAcquisitionCancelled) {
		t.Errorf("failureReason = %q, want %q", got, music.FailureAcquisitionCancelled)
	}
}

func TestDownloadStep_DeadlineExpiredBeforeStart_ReportsCancellation(t *testing.T) {
	ctx, cancel := context.WithDeadline(t.Context(), clock.Now().Add(-time.Second))
	defer cancel()
	fetcher := &cancellingFetcher{err: errors.New("unused")}
	step := newTestDownloadStep(fetcher)
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{downloadtest.Candidate("https://example.com/a")}}

	_, err := step.Execute(ctx, ac, pipeline.AfterSelect{})
	if err == nil {
		t.Fatal("expected an error from an expired deadline")
	}
	if got := pipeline.FailureCodeOf(&pipeline.StepError{Step: "download", Err: err}); got != string(music.FailureAcquisitionCancelled) {
		t.Errorf("failureReason = %q, want %q", got, music.FailureAcquisitionCancelled)
	}
	if fetcher.calls.Load() != 0 {
		t.Errorf("attempted %d candidates with an expired deadline, want 0", fetcher.calls.Load())
	}
}

func TestDownloadStep_GenuineFailure_KeepsDownloadReasonAndTriesAll(t *testing.T) {
	fetcher := &cancellingFetcher{err: errors.New("yt-dlp: exit 1")}
	step := newTestDownloadStep(fetcher)
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{
		downloadtest.Candidate("https://example.com/a"),
		downloadtest.Candidate("https://example.com/b"),
	}}

	_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})
	if err == nil {
		t.Fatal("expected a download error")
	}
	if got := pipeline.FailureCodeOf(&pipeline.StepError{Step: "download", Err: err}); got != string(music.FailureDownloadFailed) {
		t.Errorf("failureReason = %q, want %q", got, music.FailureDownloadFailed)
	}
	if fetcher.calls.Load() != 2 {
		t.Errorf("attempted %d candidates, want 2 (whole list under a live context)", fetcher.calls.Load())
	}
}

func TestDownloadStep_ImplausibleSearchDuration_IsSkippedBeforeFetch(t *testing.T) {
	const mix = "https://example.com/three-hour-mix"
	searcher := &fileWritingSearcher{writeFile: true}
	step := newTestDownloadStep(searcher)
	ac := &pipeline.AcquisitionContext{
		Track: pipeline.TrackRef{Title: "X", Artist: "Y", CatalogDuration: music.KnownTrackLength(200)},
		Ranked: []core.AudioCandidate{
			downloadtest.Candidate(mix, downloadtest.WithDuration(10800)),
			downloadtest.Candidate("https://example.com/track", downloadtest.WithDuration(201)),
		},
	}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	removeTempDirAfter(t, ac)

	if searcher.calls != 1 {
		t.Errorf("fetched %d candidates, want 1: the mix must never be downloaded", searcher.calls)
	}
	if searcher.gotURL != "https://example.com/track" {
		t.Errorf("fetched %q, want the candidate whose search duration is plausible", searcher.gotURL)
	}
	if len(ac.Rejections) != 1 {
		t.Fatalf("rejections = %+v, want exactly one, for the mix", ac.Rejections)
	}
	if got := ac.Rejections[0]; got.URL != mix || got.Stage != pipeline.RejectDuration {
		t.Errorf("rejection = %+v, want %q at stage %q", got, mix, pipeline.RejectDuration)
	}
}

func TestDownloadStep_CandidateSearchDurationCannotDisqualify_IsStillFetched(t *testing.T) {
	for _, tt := range []struct {
		name      string
		track     pipeline.TrackRef
		candidate core.AudioCandidate
	}{
		{
			name:      "search reported no duration",
			track:     pipeline.TrackRef{CatalogDuration: music.KnownTrackLength(200)},
			candidate: downloadtest.Candidate("https://example.com/x"),
		},
		{
			name:      "the track has no saved duration to compare against",
			track:     pipeline.TrackRef{},
			candidate: downloadtest.Candidate("https://example.com/x", downloadtest.WithDuration(10800)),
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			searcher := &fileWritingSearcher{writeFile: true}
			step := newTestDownloadStep(searcher)
			ac := &pipeline.AcquisitionContext{Track: tt.track, Ranked: []core.AudioCandidate{tt.candidate}}

			if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
				t.Fatalf("Execute error: %v", err)
			}
			removeTempDirAfter(t, ac)

			if searcher.calls != 1 {
				t.Errorf("fetched %d candidates, want 1", searcher.calls)
			}
			if len(ac.Rejections) != 0 {
				t.Errorf("rejections = %+v, want none", ac.Rejections)
			}
		})
	}
}

func TestDownloadStep_AResolvedCandidateFarFromTheTargetLength_IsSkippedBeforeFetch(t *testing.T) {
	const mix = "https://example.com/resolved-mix"
	searcher := &fileWritingSearcher{writeFile: true}
	step := newTestDownloadStep(searcher)
	ac := &pipeline.AcquisitionContext{
		Track: pipeline.TrackRef{Title: "X", Artist: "Y", CatalogDuration: music.KnownTrackLength(200)},
		Ranked: []core.AudioCandidate{
			downloadtest.Candidate(mix, downloadtest.WithDuration(10800), downloadtest.WithKind(core.KindOfficialAudio)),
			downloadtest.Candidate("https://example.com/track", downloadtest.WithDuration(201)),
		},
	}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	removeTempDirAfter(t, ac)

	if searcher.calls != 1 || searcher.gotURL != "https://example.com/track" {
		t.Errorf("fetched %d candidates, last %q, want only the track: the resolved 10800 s candidate must never be downloaded", searcher.calls, searcher.gotURL)
	}
	if len(ac.Rejections) != 1 {
		t.Fatalf("rejections = %+v, want exactly one, for the resolved candidate", ac.Rejections)
	}
	if got := ac.Rejections[0]; got.URL != mix || got.Stage != pipeline.RejectDuration {
		t.Errorf("rejection = %+v, want %q at stage %q", got, mix, pipeline.RejectDuration)
	}
}

func TestDownloadStep_SkippedCandidatesDoNotSpendTheAttemptBudget(t *testing.T) {
	ranked := make([]core.AudioCandidate, 0, pipeline.MaxDownloadAttempts+1)
	for i := 0; i < pipeline.MaxDownloadAttempts; i++ {
		ranked = append(ranked, downloadtest.Candidate("https://example.com/mix", downloadtest.WithDuration(10800)))
	}
	ranked = append(ranked, downloadtest.Candidate("https://example.com/track", downloadtest.WithDuration(200)))

	searcher := &fileWritingSearcher{writeFile: true}
	step := newTestDownloadStep(searcher)
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{CatalogDuration: music.KnownTrackLength(200)}, Ranked: ranked}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	removeTempDirAfter(t, ac)

	if searcher.gotURL != "https://example.com/track" {
		t.Errorf("fetched %q, want the candidate past %d skipped ones", searcher.gotURL, pipeline.MaxDownloadAttempts)
	}
}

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

type queueProber struct {
	mu         sync.Mutex
	durations  []float64
	calls      int
	decodeErrs []error
	decCalls   int
}

func (p *queueProber) ProbeDuration(_ context.Context, _ string) (music.TrackLength, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	d := p.durations[p.calls]
	p.calls++
	return music.KnownTrackLength(d), nil
}

func (p *queueProber) ValidateDecodable(_ context.Context, _ string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	var err error
	if p.decCalls < len(p.decodeErrs) {
		err = p.decodeErrs[p.decCalls]
	}
	p.decCalls++
	return err
}

func TestDownloadStep_WidthOne_ProbeQueueVerifiesAndFallsBack(t *testing.T) {
	searcher := &fileWritingSearcher{writeFile: true}
	prober := &queueProber{durations: []float64{840, 227}}
	step := newTestDownloadStep(searcher, withTestProber(prober), withTestVerifyWidth(1))

	ac := &pipeline.AcquisitionContext{
		Track: pipeline.TrackRef{Title: "How Sweet", Artist: "NewJeans", CatalogDuration: music.KnownTrackLength(226)},
		Ranked: []core.AudioCandidate{
			downloadtest.Candidate("https://youtube.com/watch?v=bloated", downloadtest.WithDuration(0)),
			downloadtest.Candidate("https://youtube.com/watch?v=correct", downloadtest.WithDuration(227)),
		},
	}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	removeTempDirAfter(t, ac)

	if prober.calls != 2 {
		t.Errorf("expected both candidates probed, got %d probe calls", prober.calls)
	}
	if ac.Selected == nil || ac.Selected.URL != "https://youtube.com/watch?v=correct" {
		t.Fatalf("expected the correct-length candidate selected, got %+v", ac.Selected)
	}
	if ac.TempPath == "" {
		t.Error("expected TempPath set for the accepted candidate")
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

func TestDownloadStep_AnOfficialTrackIsCheckedAgainstItsOwnLength(t *testing.T) {
	cases := map[string]struct {
		target      float64
		fileSeconds float64
		accepted    bool
	}{
		"file matches the official length and the target":               {target: 168, fileSeconds: 168, accepted: true},
		"file is shorter than the official length":                      {target: 168, fileSeconds: 122, accepted: false},
		"file matches the official length but is off the target length": {target: 122, fileSeconds: 168, accepted: false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
				withTestProber(&queueProber{durations: []float64{tc.fileSeconds}}))
			ac := &pipeline.AcquisitionContext{
				Track: pipeline.TrackRef{Title: "Demigod", Artist: "SLAYR", CatalogDuration: music.KnownTrackLength(tc.target)},
				Ranked: []core.AudioCandidate{
					downloadtest.Candidate(
						"https://music.youtube.com/watch?v=official",
						downloadtest.WithDuration(168),
						downloadtest.WithKind(core.KindOfficialAudio),
					),
				},
			}

			_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})
			if ac.TempPath != "" {
				removeTempDirAfter(t, ac)
			}
			if accepted := err == nil && ac.TempPath != ""; accepted != tc.accepted {
				t.Fatalf("accepted = %v (err %v), want %v", accepted, err, tc.accepted)
			}
		})
	}
}

func TestDownloadStep_AResolvedTrackMustMatchTheTargetLength(t *testing.T) {
	cases := map[string]struct {
		byline      float64
		fileSeconds float64
		accepted    bool
	}{
		"file matches its byline but is 30 s off the catalog length": {byline: 294, fileSeconds: 294, accepted: false},
		"file matches its byline and the catalog length":             {byline: 264, fileSeconds: 264, accepted: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
				withTestProber(&queueProber{durations: []float64{tc.fileSeconds}}))
			ac := &pipeline.AcquisitionContext{
				Track: pipeline.TrackRef{Title: "Human", Artist: "The Human League", CatalogDuration: music.KnownTrackLength(264)},
				Ranked: []core.AudioCandidate{
					downloadtest.Candidate(
						"https://music.youtube.com/watch?v=art",
						downloadtest.WithDuration(tc.byline),
						downloadtest.WithKind(core.KindOfficialAudio),
					),
				},
			}

			_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})
			if ac.TempPath != "" {
				removeTempDirAfter(t, ac)
			}
			if accepted := err == nil && ac.TempPath != ""; accepted != tc.accepted {
				t.Fatalf("accepted = %v (err %v), want %v", accepted, err, tc.accepted)
			}
		})
	}
}

func TestDownloadStep_AProbedFileOffTheTargetLengthIsRejectedAfterDownload(t *testing.T) {
	art := downloadtest.Candidate(
		"https://music.youtube.com/watch?v=art",
		downloadtest.WithDuration(275),
		downloadtest.WithKind(core.KindOfficialAudio),
	)
	searcher := &fileWritingSearcher{writeFile: true}
	step := newTestDownloadStep(searcher, withTestProber(&queueProber{durations: []float64{283}}))
	ac := &pipeline.AcquisitionContext{
		Track:  pipeline.TrackRef{Title: "Human", Artist: "The Human League", CatalogDuration: music.KnownTrackLength(264)},
		Ranked: []core.AudioCandidate{art},
	}

	_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})
	if ac.TempPath != "" {
		removeTempDirAfter(t, ac)
	}

	if err == nil || ac.TempPath != "" {
		t.Fatalf("err = %v, TempPath = %q, want the file rejected", err, ac.TempPath)
	}
	if searcher.calls != 1 {
		t.Errorf("fetched %d candidates, want 1: the byline is within tolerance of the target, so only the probed file can fail", searcher.calls)
	}
	if len(ac.Rejections) != 1 || ac.Rejections[0].Stage != pipeline.RejectDuration || ac.Rejections[0].Reason != "duration 283s vs expected 264s" {
		t.Errorf("rejections = %+v, want one duration rejection naming the 264 s target", ac.Rejections)
	}
}

func TestDownloadStep_NoExpectedDuration_SkipsVerification(t *testing.T) {
	searcher := &fileWritingSearcher{writeFile: true}
	prober := &queueProber{durations: []float64{840}}
	step := newTestDownloadStep(searcher, withTestProber(prober))

	ac := &pipeline.AcquisitionContext{
		Track:  pipeline.TrackRef{Title: "Unknown", Artist: "Artist", CatalogDuration: music.TrackLength{}},
		Ranked: []core.AudioCandidate{downloadtest.Candidate("https://youtube.com/watch?v=whatever", downloadtest.WithDuration(840))},
	}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	removeTempDirAfter(t, ac)

	if prober.calls != 0 {
		t.Errorf("expected no probing when expected duration is unknown, got %d calls", prober.calls)
	}
	if ac.TempPath == "" {
		t.Error("expected the first candidate accepted unverified")
	}
}

func TestDownloadStep_WidthOne_DecodeQueueRejectsUndecodableAudio(t *testing.T) {
	searcher := &fileWritingSearcher{writeFile: true}
	prober := &queueProber{
		durations:  []float64{226, 226},
		decodeErrs: []error{errors.New("audio stream failed to decode"), nil},
	}
	step := newTestDownloadStep(searcher, withTestProber(prober), withTestVerifyWidth(1))

	ac := &pipeline.AcquisitionContext{
		Track: pipeline.TrackRef{Title: "X", Artist: "Y", CatalogDuration: music.KnownTrackLength(226)},
		Ranked: []core.AudioCandidate{
			downloadtest.Candidate("https://youtube.com/watch?v=corruptAAAA", downloadtest.WithDuration(226)),
			downloadtest.Candidate("https://youtube.com/watch?v=goodAAAAAAA", downloadtest.WithDuration(226)),
		},
	}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	removeTempDirAfter(t, ac)

	if ac.Selected == nil || ac.Selected.URL != "https://youtube.com/watch?v=goodAAAAAAA" {
		t.Fatalf("expected corrupt candidate rejected and decodable one accepted, got %+v", ac.Selected)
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

func lengthsOf(ac *pipeline.AcquisitionContext) matching.LengthPolicy {
	if ac.Identity.ReferenceDoubted {
		return matching.DoubtedLengthPolicy(ac.Track.CatalogDuration)
	}
	return matching.NewLengthPolicy(ac.Track.CatalogDuration, ac.Identity.Duration)
}

func provenISRCOf(ac *pipeline.AcquisitionContext) (core.ISRC, core.ProofSource) {
	return matching.ProveISRC(matching.ProofFacts{
		CatalogISRC: ac.Track.ISRC,
		CatalogMBID: ac.Track.CatalogMBID,
		Identity:    ac.Identity,
		HardVerdict: ac.Verdict.Kind == matching.VerdictHard,
		Surviving:   ac.Verdict.Surviving,
	})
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

const (
	logTestTrackID = "11111111-2222-3333-4444-555555555555"
	logTestSource  = "soundcloud"
)

var logTestTrack = ids.TrackIdFromUUID(uuid.MustParse(logTestTrackID))

type scriptedProber struct {
	duration  float64
	probeErr  error
	decodeErr error
}

func (p scriptedProber) ProbeDuration(context.Context, string) (music.TrackLength, error) {
	if p.probeErr != nil {
		return music.TrackLength{}, p.probeErr
	}
	length, err := music.TrackLengthOf(p.duration)
	return length, errtest.Surface(err)
}

func (p scriptedProber) ValidateDecodable(context.Context, string) error { return p.decodeErr }

func logTestCandidate() core.AudioCandidate {
	return downloadtest.Candidate(
		"https://soundcloud.com/artist/song",
		downloadtest.WithTitle("Artist - Song"),
		downloadtest.WithSource(logTestSource),
	)
}

func logTestDownloadContext() *pipeline.AcquisitionContext {
	return &pipeline.AcquisitionContext{
		Track:  pipeline.TrackRef{ID: logTestTrack, Title: "Song", Artist: "Artist", CatalogDuration: music.KnownTrackLength(200)},
		Ranked: []core.AudioCandidate{logTestCandidate()},
	}
}

func TestCandidateLogs_StampTrackIDAndSource(t *testing.T) {
	identityCtx := func() *pipeline.AcquisitionContext {
		ac := logTestDownloadContext()
		ac.Track.CatalogDuration = music.TrackLength{}
		ac.Identity = core.ResolvedRecording{MBID: "mb-want"}
		return ac
	}

	tests := []struct {
		name  string
		msg   string
		attrs map[string]any
		run   func(ctx context.Context, t *testing.T)
	}{
		{
			name: "search exclusion",
			msg:  "acquisition.candidate_excluded",
			run: func(ctx context.Context, t *testing.T) {
				c := logTestCandidate()
				other := downloadtest.Candidate("https://soundcloud.com/artist/other", downloadtest.WithSource(logTestSource))
				step := pipeline.NewSearchStep(downloadtest.PlainFinder(&downloadtest.FakeAudioSearcher{Results: []core.AudioCandidate{c, other}}))
				ac := &pipeline.AcquisitionContext{
					Track:   pipeline.TrackRef{ID: logTestTrack, Title: "Song", Artist: "Artist"},
					Replace: pipeline.ReplaceState{ExcludeKeys: []core.SourceKey{sourcekey.Of(c.URL)}},
				}
				_, _ = step.Execute(ctx, ac, pipeline.PipelineStart{})
			},
		},
		{
			name: "candidate evaluation",
			msg:  "candidate_evaluated",
			run: func(ctx context.Context, t *testing.T) {
				ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{ID: logTestTrack, Title: "Song", Artist: "Artist"}}
				searched, _ := pipeline.NewSearchStep(downloadtest.PlainFinder(&downloadtest.FakeAudioSearcher{Results: []core.AudioCandidate{logTestCandidate()}})).Execute(ctx, ac, pipeline.PipelineStart{})
				_, _ = pipeline.NewSelectStep().Execute(ctx, ac, searched)
			},
		},
		{
			name: "probe failure",
			msg:  "acquisition.probe_failed_accepting",
			run: func(ctx context.Context, t *testing.T) {
				runDownloadForLog(ctx, t, logTestDownloadContext(),
					withTestProber(scriptedProber{probeErr: errors.New("probe boom")}))
			},
		},
		{
			name:  "duration rejection",
			msg:   "acquisition.candidate_rejected_duration",
			attrs: map[string]any{"track_id": logTestTrackID, "source": logTestSource, "authoritative": false},
			run: func(ctx context.Context, t *testing.T) {
				runDownloadForLog(ctx, t, logTestDownloadContext(),
					withTestProber(scriptedProber{duration: 30}))
			},
		},
		{
			name:  "duration rejection against a resolved length",
			msg:   "acquisition.candidate_rejected_duration",
			attrs: map[string]any{"track_id": logTestTrackID, "source": logTestSource, "authoritative": true},
			run: func(ctx context.Context, t *testing.T) {
				ac := logTestDownloadContext()
				ac.Identity = core.ResolvedRecording{Duration: music.KnownTrackLength(200)}
				runDownloadForLog(ctx, t, ac, withTestProber(scriptedProber{duration: 30}))
			},
		},
		{
			name: "undecodable rejection",
			msg:  "acquisition.candidate_rejected_undecodable",
			run: func(ctx context.Context, t *testing.T) {
				runDownloadForLog(ctx, t, logTestDownloadContext(),
					withTestProber(scriptedProber{duration: 200, decodeErr: errors.New("decode boom")}))
			},
		},
		{
			name: "identify failure",
			msg:  "acquisition.identify_failed",
			run: func(ctx context.Context, t *testing.T) {
				runDownloadForLog(ctx, t, identityCtx(),
					withTestIdentifier(&stubIdentifier{err: errors.New("acoustid boom")}))
			},
		},
		{
			name: "identify unknown",
			msg:  "acquisition.identify_unknown",
			run: func(ctx context.Context, t *testing.T) {
				runDownloadForLog(ctx, t, identityCtx(),
					withTestIdentifier(&stubIdentifier{}))
			},
		},
		{
			name: "identify uncorroborated",
			msg:  "acquisition.identify_uncorroborated",
			run: func(ctx context.Context, t *testing.T) {
				runDownloadForLog(ctx, t, identityCtx(),
					withTestIdentifier(&stubIdentifier{match: core.RecordingMatch{MBIDs: []core.MBID{"mb-other"}}}))
			},
		},
		{
			name: "contradicted rejection",
			msg:  "acquisition.audio_verdict",
			attrs: map[string]any{
				"track_id": logTestTrackID, "candidate_url": logTestCandidate().URL, "verdict": string(matching.VerdictContradicted),
			},
			run: func(ctx context.Context, t *testing.T) {
				ac := identityCtx()
				ac.Ranked[0].Title = "Artist - Song (Live)"
				runDownloadForLog(ctx, t, ac,
					withTestIdentifier(&stubIdentifier{match: differentSongMatch()}))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs := logging.CaptureJSON(t, slog.LevelDebug)
			tt.run(t.Context(), t)

			rec := downloadtest.FindLogRecord(t, logs, tt.msg)
			want := tt.attrs
			if want == nil {
				want = map[string]any{"track_id": logTestTrackID, "source": logTestSource}
			}
			for key, value := range want {
				if got := rec[key]; got != value {
					t.Errorf("%s %s = %v, want %v; record: %v", tt.msg, key, got, value, rec)
				}
			}
		})
	}
}

func runDownloadForLog(ctx context.Context, t *testing.T, ac *pipeline.AcquisitionContext, opts ...any) {
	t.Helper()
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, opts...)
	_, _ = step.Execute(ctx, ac, pipeline.AfterSelect{})
	if ac.TempPath != "" {
		_ = os.RemoveAll(filepath.Dir(ac.TempPath))
	}
}

type stubIdentifier struct {
	mu    sync.Mutex
	match core.RecordingMatch
	err   error
	calls int
}

func (s *stubIdentifier) Identify(context.Context, string, music.TrackLength) (core.RecordingMatch, error) {
	s.mu.Lock()
	s.calls++
	s.mu.Unlock()
	return s.match, s.err
}

func downloadContext(mbid string) *pipeline.AcquisitionContext {
	return &pipeline.AcquisitionContext{
		Track:    pipeline.TrackRef{Title: "Sunglasses at Night", Artist: "Corey Hart"},
		Identity: core.ResolvedRecording{MBID: core.MBID(mbid)},
		Ranked: []core.AudioCandidate{
			downloadtest.Candidate("https://youtube.com/watch?v=first000000"),
			downloadtest.Candidate("https://youtube.com/watch?v=second00000"),
		},
	}
}

func referenceMatch() core.RecordingMatch {
	return core.RecordingMatch{
		FingerprintID: "ac-master", MBIDs: []core.MBID{"mb-master"}, Score: 0.98,
		Results: linkedResults(core.LinkedRecording{MBID: "mb-master", Title: "Sunglasses at Night", Artists: []string{"Corey Hart"}}),
	}
}

func differentSongMatch() core.RecordingMatch {
	return core.RecordingMatch{
		FingerprintID: "ac-other", MBIDs: []core.MBID{"mb-other"}, Score: 0.98,
		Results: linkedResults(core.LinkedRecording{MBID: "mb-other", Title: "Take On Me", Artists: []string{"a-ha"}}),
	}
}

func TestDownloadStep_RejectsAudioFingerprintedAsADifferentSong(t *testing.T) {
	identifier := &stubIdentifier{match: differentSongMatch()}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestIdentifier(identifier))
	ac := downloadContext("mb-master")
	for i := range ac.Ranked {
		ac.Ranked[i].Title = "Corey Hart - Sunglasses at Night (Live)"
	}

	_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})
	if err == nil {
		t.Fatal("expected every candidate rejected: the fingerprint links a different song and the title names another version")
	}
	if !strings.Contains(err.Error(), "contradicted") || !strings.Contains(err.Error(), "another recording") {
		t.Errorf("error = %q, want the contradiction naming the other recording", err)
	}
	if identifier.calls != 2 {
		t.Errorf("identify calls = %d, want both candidates fingerprinted and rejected", identifier.calls)
	}
	if ac.TempPath != "" {
		t.Errorf("TempPath must stay empty when the fingerprint rejects, got %q", ac.TempPath)
	}
}

func TestDownloadStep_AcceptsAudioFingerprintedAsTheReferenceRecording(t *testing.T) {
	identifier := &stubIdentifier{match: referenceMatch()}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestIdentifier(identifier))
	ac := downloadContext("mb-master")

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("audio linked to the reference recording must be accepted: %v", err)
	}
	removeTempDirAfter(t, ac)

	if !ac.IdentityVerified {
		t.Error("a Hard verdict is the strongest claim available and must mark the track verified")
	}
}

func TestDownloadStep_NeverRejectsAudioTheFingerprintCannotLink(t *testing.T) {
	identifier := &stubIdentifier{
		match: core.RecordingMatch{FingerprintID: "ac-unrelated", MBIDs: []core.MBID{"mb-unrelated"}},
	}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestIdentifier(identifier))
	ac := downloadContext("mb-master")
	ac.Track.CatalogDuration = music.KnownTrackLength(236)
	ac.Ranked = []core.AudioCandidate{downloadtest.Candidate(
		"https://youtube.com/watch?v=first000000",
		downloadtest.WithChannel("Corey Hart"),
		downloadtest.WithDuration(236),
	)}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("an unlinked fingerprint is Unknown, never a rejection; the long tail must stay acquirable: %v", err)
	}
	removeTempDirAfter(t, ac)

	if ac.IdentityVerified {
		t.Error("accepting without evidence must not claim verification")
	}
	if ac.Provenance() != music.ProvenanceBestEffort {
		t.Errorf("provenance = %q, want best_effort", ac.Provenance())
	}
}

func TestDownloadStep_UnknownAudioIsAccepted(t *testing.T) {
	identifier := &stubIdentifier{}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestIdentifier(identifier))
	ac := downloadContext("mb-master")
	ac.Track.CatalogDuration = music.KnownTrackLength(236)
	ac.Ranked = []core.AudioCandidate{downloadtest.Candidate(
		"https://youtube.com/watch?v=first000000",
		downloadtest.WithChannel("Corey Hart"),
		downloadtest.WithDuration(236),
	)}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("AcoustID coverage is crowd-sourced; unknown audio must be accepted: %v", err)
	}
	removeTempDirAfter(t, ac)

	if ac.Provenance() != music.ProvenanceBestEffort {
		t.Errorf("provenance = %q, want best_effort", ac.Provenance())
	}
}

func TestDownloadStep_IdentifierErrorIsFailOpen(t *testing.T) {
	identifier := &stubIdentifier{err: errors.New("acoustid down")}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestIdentifier(identifier))
	ac := downloadContext("mb-master")

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("acquisition must never block on a broken validator: %v", err)
	}
	removeTempDirAfter(t, ac)
}

func TestDownloadStep_NoExpectedMBIDSkipsIdentificationEntirely(t *testing.T) {
	identifier := &stubIdentifier{match: core.RecordingMatch{FingerprintID: "ac-whatever"}}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestIdentifier(identifier))
	ac := downloadContext("")

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	if identifier.calls != 0 {
		t.Errorf("identify calls = %d, want 0 with nothing to compare against", identifier.calls)
	}
}

func TestDownloadStep_WidthOne_RejectionWalksToTheNextCandidate(t *testing.T) {
	identifier := &rejectFirstIdentifier{}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestIdentifier(identifier), withTestVerifyWidth(1))
	ac := downloadContext("mb-master")

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("a rejected candidate must not end the walk: %v", err)
	}
	removeTempDirAfter(t, ac)

	if ac.Selected == nil || ac.Selected.URL != "https://youtube.com/watch?v=second00000" {
		t.Fatalf("selected = %+v, want the second candidate", ac.Selected)
	}
}

type rejectFirstIdentifier struct {
	calls int
}

func (r *rejectFirstIdentifier) Identify(context.Context, string, music.TrackLength) (core.RecordingMatch, error) {
	r.calls++
	if r.calls == 1 {
		return differentSongMatch(), nil
	}
	return referenceMatch(), nil
}

func linkedResults(recordings ...core.LinkedRecording) []core.FingerprintHit {
	return []core.FingerprintHit{{ID: "ac-audio", Score: 0.97, Recordings: recordings}}
}

func TestDownloadStep_WidthOne_LiveOnlyLinksRejectedThenCleanCandidateVerified(t *testing.T) {
	live := core.RecordingMatch{
		FingerprintID: "ac-live", MBIDs: []core.MBID{"mb-live"}, Score: 0.97,
		Results: linkedResults(core.LinkedRecording{MBID: "mb-live", Title: "Nessun dorma (live)"}),
	}
	clean := core.RecordingMatch{
		FingerprintID: "ac-studio", MBIDs: []core.MBID{"mb-studio"}, Score: 0.98,
		Results: linkedResults(core.LinkedRecording{MBID: "mb-studio", Title: "Nessun dorma"}),
	}
	identifier := &sequenceIdentifier{matches: []core.RecordingMatch{live, clean}}
	liveFacts := &stubVersionLookup{facts: map[string]core.RecordingFacts{"mb-live": {MBID: "mb-live", Title: "Nessun dorma", Disambiguation: "live"}}}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestIdentifier(identifier), withTestLookup(liveFacts), withTestVerifyWidth(1))
	ac := downloadContext("mb-studio")
	ac.Track.Title = "Nessun dorma"
	ac.Ranked[0].Title = "Nessun dorma (Live)"
	ac.Ranked[1].Title = "Nessun dorma"

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	if len(ac.Rejections) != 1 || ac.Rejections[0].Stage != pipeline.RejectFingerprint || !strings.HasPrefix(ac.Rejections[0].Reason, "contradicted") {
		t.Errorf("rejections = %+v, want one fingerprint rejection as contradicted: the live link and the live title agree", ac.Rejections)
	}
	if ac.Provenance() != music.ProvenanceVerified || ac.Verdict.Kind != matching.VerdictHard {
		t.Errorf("provenance = %v, verdict = %v, want verified and hard", ac.Provenance(), ac.Verdict.Kind)
	}
}

func TestDownloadStep_LinksToAnotherSongAreRejected(t *testing.T) {
	match := core.RecordingMatch{
		FingerprintID: "ac-x", MBIDs: []core.MBID{"mb-x"}, Score: 0.9,
		Results: linkedResults(core.LinkedRecording{MBID: "mb-x", Title: "Something Else Entirely"}),
	}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestIdentifier(&stubIdentifier{match: match}))
	ac := downloadContext("mb-master")
	for i := range ac.Ranked {
		ac.Ranked[i].Title = "Corey Hart - Sunglasses at Night (Live)"
	}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err == nil {
		t.Fatal("expected every candidate rejected: another song linked and another version titled")
	}
	if len(ac.Rejections) == 0 || !strings.HasPrefix(ac.Rejections[0].Reason, "contradicted") {
		t.Errorf("rejections = %+v, want a contradicted reason", ac.Rejections)
	}
}

func TestDownloadStep_LogsAudioVerdictForEveryDecision(t *testing.T) {
	logs := logging.CaptureJSON(t, slog.LevelDebug)
	match := core.RecordingMatch{
		FingerprintID: "ac-a", MBIDs: []core.MBID{"mb-master"}, Score: 0.97,
		Results: linkedResults(core.LinkedRecording{MBID: "mb-master", Title: "Sunglasses at Night"}),
	}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestIdentifier(&stubIdentifier{match: match}))
	ac := downloadContext("mb-master")

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	rec := downloadtest.FindLogRecord(t, logs, "acquisition.audio_verdict")
	if rec["verdict"] != "hard" || rec["score"] != 0.97 {
		t.Errorf("audio_verdict record = %v, want verdict hard, score 0.97", rec)
	}
}

type sequenceIdentifier struct {
	matches []core.RecordingMatch
	calls   int
}

func (s *sequenceIdentifier) Identify(context.Context, string, music.TrackLength) (core.RecordingMatch, error) {
	match := s.matches[min(s.calls, len(s.matches)-1)]
	s.calls++
	return match, nil
}

type previewingFetcher struct {
	fileWritingSearcher
	previewErr  error
	previewDirs []string
}

func (f *previewingFetcher) PreviewFetcherFor(core.AudioCandidate) (ports.PreviewFetcher, bool) {
	return f, true
}

func (f *previewingFetcher) FetchPreview(_ context.Context, _ core.AudioCandidate, outDir string, _ int) (string, error) {
	f.previewDirs = append(f.previewDirs, outDir)
	if f.previewErr != nil {
		return "", f.previewErr
	}
	path := filepath.Join(outDir, "preview.mp3")
	return path, writeFixture(path, []byte("preview-bytes"))
}

type durationRecordingIdentifier struct {
	match     core.RecordingMatch
	durations []float64
}

func (d *durationRecordingIdentifier) Identify(_ context.Context, _ string, hint music.TrackLength) (core.RecordingMatch, error) {
	d.durations = append(d.durations, hint.Seconds())
	return d.match, nil
}

func previewMatch(mbid, title string) core.RecordingMatch {
	return core.RecordingMatch{
		FingerprintID: core.FingerprintID("ac-" + mbid), MBIDs: []core.MBID{core.MBID(mbid)}, Score: 0.98,
		Results: linkedResults(core.LinkedRecording{MBID: core.MBID(mbid), Title: title}),
	}
}

func previewContext() *pipeline.AcquisitionContext {
	ac := downloadContext("mb-studio")
	ac.Track.Title = "Nessun dorma"
	ac.Ranked = ac.Ranked[:1]
	ac.Ranked[0].Duration = music.KnownTrackLength(250)
	return ac
}

func TestDownloadStep_PreviewOtherVersionRejectsWithoutFullFetch(t *testing.T) {
	fetcher := &previewingFetcher{fileWritingSearcher: fileWritingSearcher{writeFile: true}}
	identifier := &durationRecordingIdentifier{match: previewMatch("mb-live", "Nessun dorma (live)")}
	liveFacts := &stubVersionLookup{facts: map[string]core.RecordingFacts{"mb-live": {MBID: "mb-live", Title: "Nessun dorma", Disambiguation: "live"}}}
	step := newTestDownloadStep(fetcher, withTestIdentifier(identifier), withTestLookup(liveFacts))
	ac := previewContext()
	ac.Ranked[0].Title = "Nessun dorma (Live)"

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err == nil {
		t.Fatal("expected the live preview to reject the only candidate")
	}

	if fetcher.calls != 0 {
		t.Errorf("full fetches = %d, want 0 after a rejecting preview", fetcher.calls)
	}
	if len(ac.Rejections) != 1 || !strings.HasPrefix(ac.Rejections[0].Reason, "contradicted") {
		t.Errorf("rejections = %+v, want one contradicted rejection", ac.Rejections)
	}
}

func TestDownloadStep_AcceptedPreviewIsFollowedByOneFullFetchAndNoSecondIdentify(t *testing.T) {
	fetcher := &previewingFetcher{fileWritingSearcher: fileWritingSearcher{writeFile: true}}
	identifier := &durationRecordingIdentifier{match: previewMatch("mb-studio", "Nessun dorma")}
	step := newTestDownloadStep(fetcher, withTestIdentifier(identifier))
	ac := previewContext()

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	if fetcher.calls != 1 || len(identifier.durations) != 1 {
		t.Errorf("full fetches = %d, identify calls = %d, want 1 and 1", fetcher.calls, len(identifier.durations))
	}
	if ac.Verdict.Kind != matching.VerdictHard || !ac.IdentityVerified {
		t.Errorf("verdict = %q identity = %v, want the preview's hard verdict carried over", ac.Verdict.Kind, ac.IdentityVerified)
	}
	if _, err := os.Stat(fetcher.previewDirs[0]); !os.IsNotExist(err) {
		t.Errorf("preview dir still present: %v", err)
	}
}

func TestDownloadStep_FailedPreviewFallsBackToTheFullPath(t *testing.T) {
	fetcher := &previewingFetcher{fileWritingSearcher: fileWritingSearcher{writeFile: true}, previewErr: errors.New("boom")}
	identifier := &durationRecordingIdentifier{match: previewMatch("mb-studio", "Nessun dorma")}
	step := newTestDownloadStep(fetcher, withTestIdentifier(identifier))
	ac := previewContext()

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	if fetcher.calls != 1 || len(identifier.durations) != 1 {
		t.Errorf("full fetches = %d, identify calls = %d, want the full path to run once", fetcher.calls, len(identifier.durations))
	}
}

func TestDownloadStep_PreviewIdentifyCarriesTheCandidatesFullDuration(t *testing.T) {
	fetcher := &previewingFetcher{fileWritingSearcher: fileWritingSearcher{writeFile: true}}
	identifier := &durationRecordingIdentifier{match: previewMatch("mb-studio", "Nessun dorma")}
	step := newTestDownloadStep(fetcher, withTestIdentifier(identifier))
	ac := previewContext()

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	if len(identifier.durations) != 1 || identifier.durations[0] != 250 {
		t.Errorf("identify duration hints = %v, want [250]", identifier.durations)
	}
}

type gatedFetcher struct {
	mu       sync.Mutex
	dirs     map[string]string
	gates    map[string]chan struct{}
	started  chan string
	finished chan string
	inFlight atomic.Int32
	peak     atomic.Int32
}

func newGatedFetcher(gates map[string]chan struct{}) *gatedFetcher {
	return &gatedFetcher{dirs: map[string]string{}, gates: gates, started: make(chan string, 64), finished: make(chan string, 64)}
}

func (f *gatedFetcher) Fetch(_ context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	now := f.inFlight.Add(1)
	defer func() {
		f.inFlight.Add(-1)
		f.finished <- c.URL
	}()
	for {
		peak := f.peak.Load()
		if now <= peak || f.peak.CompareAndSwap(peak, now) {
			break
		}
	}
	f.mu.Lock()
	f.dirs[c.URL] = outDir
	f.mu.Unlock()
	f.started <- c.URL
	if gate := f.gates[c.URL]; gate != nil {
		<-gate
	}
	path := filepath.Join(outDir, "track.mp3")
	return fetchedFrom(path, writeFixture(path, []byte("audio")))
}

func (f *gatedFetcher) dirOf(url string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.dirs[url]
}

func TestDownloadStep_WindowedKeepsBestRankedAcceptedEvenWhenLowerRankFinishesFirst(t *testing.T) {
	rank1Gate := make(chan struct{})
	fetcher := newGatedFetcher(map[string]chan struct{}{"rank1": rank1Gate})
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{downloadtest.Candidate("rank1"), downloadtest.Candidate("rank2")}}
	done := make(chan error, 1)

	go func() {
		_, err := newTestDownloadStep(fetcher, withTestVerifyWidth(2)).Execute(t.Context(), ac, pipeline.AfterSelect{})
		done <- err
	}()
	for range 2 {
		<-fetcher.started
	}
	<-fetcher.finished
	close(rank1Gate)

	if err := <-done; err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	removeTempDirAfter(t, ac)
	if ac.Selected == nil || ac.Selected.URL != "rank1" {
		t.Fatalf("selected = %+v, want rank1", ac.Selected)
	}
	if _, err := os.Stat(fetcher.dirOf("rank2")); !os.IsNotExist(err) {
		t.Errorf("losing accepted attempt's temp dir should be removed, stat err = %v", err)
	}
}

func TestDownloadStep_SharedLimiterCapsInFlightFetchesAcrossExecutes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { sharedLimiterCapsInFlightFetches(t) })
}

func sharedLimiterCapsInFlightFetches(t *testing.T) {
	gate := make(chan struct{})
	fetcher := newGatedFetcher(map[string]chan struct{}{"a": gate, "b": gate})
	limiter := pipeline.MustLimitedTo(6)
	wg := timingtest.NewGroup(t)
	execute := func(step *pipeline.DownloadStep, urls ...string) {
		ranked := make([]core.AudioCandidate, 0, len(urls))
		for _, u := range urls {
			ranked = append(ranked, downloadtest.Candidate(u))
		}
		ac := &pipeline.AcquisitionContext{Ranked: ranked}
		if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err == nil {
			_ = os.RemoveAll(filepath.Dir(ac.TempPath))
		}
	}

	for range 3 {
		wg.Go(t.Context(), func() {
			execute(newTestDownloadStep(fetcher, withTestVerifyWidth(2), withTestLimit(limiter)), "a", "b")
		})
	}
	for range 6 {
		<-fetcher.started
	}
	wg.Go(t.Context(), func() { execute(newTestDownloadStep(fetcher, withTestLimit(limiter)), "seventh") })

	synctest.Wait()
	select {
	case <-fetcher.started:
		t.Fatal("seventh fetch started while six were in flight")
	default:
	}
	close(gate)
	wg.Wait()

	if peak := fetcher.peak.Load(); peak > 6 {
		t.Errorf("peak in-flight fetches = %d, want <= 6", peak)
	}
}

type gateRecorder struct {
	mu    sync.Mutex
	gates []string
}

func (r *gateRecorder) RecordVerifySkip(gate string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gates = append(r.gates, gate)
}

func assertWindowSkips(t *testing.T, gates []string, want string) {
	t.Helper()
	if len(gates) < 1 || len(gates) > 2 {
		t.Fatalf("recorded gates = %v, want one %s per attempt that ran (1 winner, plus the discarded window candidate if not yet cancelled)", gates, want)
	}
	for _, g := range gates {
		if g != want {
			t.Errorf("recorded gates = %v, want only %s", gates, want)
		}
	}
}

func TestDownloadStep_IdentifierErrorRecordsAnIdentifyFailedSkip(t *testing.T) {
	rec := &gateRecorder{}
	identifier := &stubIdentifier{err: errors.New("acoustid down")}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
		withTestIdentifier(identifier), withTestSkips(rec))
	ac := downloadContext("mb-master")
	ac.Track.CatalogDuration = music.KnownTrackLength(200)

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	assertWindowSkips(t, rec.gates, "identify_failed")
}

func TestDownloadStep_FailedPreviewIdentifyRecordsAPreviewFallbackSkip(t *testing.T) {
	rec := &gateRecorder{}
	fetcher := &previewingFetcher{fileWritingSearcher: fileWritingSearcher{writeFile: true}, previewErr: errors.New("boom")}
	identifier := &durationRecordingIdentifier{match: previewMatch("mb-studio", "Nessun dorma")}
	step := newTestDownloadStep(fetcher, withTestIdentifier(identifier), withTestSkips(rec))
	ac := previewContext()
	ac.Track.CatalogDuration = music.KnownTrackLength(250)

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	if len(rec.gates) != 1 || rec.gates[0] != "preview_fallback" {
		t.Errorf("recorded gates = %v, want [preview_fallback]", rec.gates)
	}
}

func TestDownloadStep_ThrottledIdentifyLogsThrottledAndLeavesIdentityUnverified(t *testing.T) {
	logs := logging.CaptureJSON(t, slog.LevelDebug)
	ac := logTestDownloadContext()
	ac.Track.CatalogDuration = music.TrackLength{}
	ac.Identity = core.ResolvedRecording{MBID: "mb-want"}
	throttled := fmt.Errorf("acoustid lookup: %w", core.ErrIdentifyThrottled)

	runDownloadForLog(t.Context(), t, ac,
		withTestIdentifier(&stubIdentifier{err: throttled}))

	downloadtest.FindLogRecord(t, logs, "acquisition.identify_throttled")
	if strings.Contains(logs.String(), "acquisition.identify_failed") {
		t.Errorf("throttle logged as identify_failed: %s", logs.String())
	}
	if ac.IdentityVerified {
		t.Error("IdentityVerified = true, want false after a throttled lookup")
	}
}

func TestDownloadStep_ThrottledPreviewLogsThrottledNotPreviewFallback(t *testing.T) {
	logs := logging.CaptureJSON(t, slog.LevelDebug)
	fetcher := &previewingFetcher{fileWritingSearcher: fileWritingSearcher{writeFile: true}}
	identifier := &stubIdentifier{err: fmt.Errorf("acoustid lookup: %w", core.ErrIdentifyThrottled)}
	step := newTestDownloadStep(fetcher, withTestIdentifier(identifier))
	ac := previewContext()

	_, _ = step.Execute(t.Context(), ac, pipeline.AfterSelect{})
	if ac.TempPath != "" {
		_ = os.RemoveAll(filepath.Dir(ac.TempPath))
	}

	downloadtest.FindLogRecord(t, logs, "acquisition.identify_throttled")
	if strings.Contains(logs.String(), "acquisition.preview_fallback") {
		t.Errorf("throttle logged as preview_fallback: %s", logs.String())
	}
}

type nestedLayoutFetcher struct{}

func (nestedLayoutFetcher) Fetch(_ context.Context, _ core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	dir := filepath.Join(outDir, "Artist", "Album")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fetchedFrom("", err)
	}
	path := filepath.Join(dir, "track.flac")
	return fetchedFrom(path, writeFixture(path, []byte("audio-bytes")))
}

func TestDownloadStep_Execute_NestedLayout_RollbackLeavesNoTempRoot(t *testing.T) {
	step := newTestDownloadStep(nestedLayoutFetcher{})
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{downloadtest.Candidate("https://example.com/x")}}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	root := ac.TempDir
	if !strings.HasPrefix(filepath.Base(root), core.TempDirPrefix) || filepath.Dir(root) != os.TempDir() {
		t.Fatalf("TempDir = %q, want the %s* MkdirTemp root", root, core.TempDirPrefix)
	}

	if err := step.Rollback(t.Context(), ac); err != nil {
		t.Fatalf("Rollback error: %v", err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Errorf("temp root %q should be gone after rollback, stat err = %v", root, err)
	}
}

type findOnlySource struct {
	name       core.SourceName
	candidates []core.AudioCandidate
	err        error
	fetchErr   error
}

func (s findOnlySource) Name() core.SourceName { return s.name }

func (s findOnlySource) Find(context.Context, core.FindRequest) ([]core.AudioCandidate, error) {
	return s.candidates, s.err
}

func (s findOnlySource) Fetch(context.Context, core.AudioCandidate, string) (core.FetchedAudio, error) {
	return fetchedFrom("", s.fetchErr)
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

type urlIdentifier struct {
	fetcher *gatedFetcher
	matches map[string]core.RecordingMatch
}

func (i *urlIdentifier) Identify(_ context.Context, path string, _ music.TrackLength) (core.RecordingMatch, error) {
	for url, match := range i.matches {
		if i.fetcher.dirOf(url) == filepath.Dir(path) {
			return match, nil
		}
	}
	return core.RecordingMatch{}, nil
}

func hardMatch() core.RecordingMatch {
	return core.RecordingMatch{
		FingerprintID: "ac-a", MBIDs: []core.MBID{"mb-master"}, Score: 0.97,
		Results: linkedResults(core.LinkedRecording{MBID: "mb-master", Title: "Sunglasses at Night"}),
	}
}

func heldTrackContext(ranked ...core.AudioCandidate) *pipeline.AcquisitionContext {
	return &pipeline.AcquisitionContext{
		Track:    pipeline.TrackRef{Title: "Sunglasses at Night", Artist: "Corey Hart", CatalogDuration: music.KnownTrackLength(236)},
		Identity: core.ResolvedRecording{MBID: "mb-master"},
		Ranked:   ranked,
	}
}

func TestDownloadStep_WalksPastUnknownFingerprintToALaterHardMatch(t *testing.T) {
	for _, width := range []int{1, 2} {
		t.Run(fmt.Sprintf("width %d", width), func(t *testing.T) {
			fetcher := newGatedFetcher(nil)
			identifier := &urlIdentifier{fetcher: fetcher, matches: map[string]core.RecordingMatch{"hard": hardMatch()}}
			ac := heldTrackContext(
				downloadtest.Candidate(
					"unknown",
					downloadtest.WithChannel("Corey Hart - Topic"),
					downloadtest.WithDuration(236),
				),
				downloadtest.Candidate("hard", downloadtest.WithChannel("someone"), downloadtest.WithDuration(236)),
			)
			step := newTestDownloadStep(fetcher, withTestIdentifier(identifier), withTestVerifyWidth(width))

			if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
				t.Fatalf("Execute: %v", err)
			}
			removeTempDirAfter(t, ac)

			if ac.Selected == nil || ac.Selected.URL != "hard" {
				t.Fatalf("selected = %+v, want the hard match", ac.Selected)
			}
			if got := ac.Provenance(); got != music.ProvenanceVerified {
				t.Errorf("provenance = %q, want verified", got)
			}
			if _, err := os.Stat(fetcher.dirOf("unknown")); !os.IsNotExist(err) {
				t.Errorf("the held unknown candidate's temp dir should be removed, stat err = %v", err)
			}
		})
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

func TestDownloadStep_HeldCandidateBelowTheFloorFailsAsNoConfidentMatch(t *testing.T) {
	fetcher := newGatedFetcher(nil)
	ac := heldTrackContext(downloadtest.Candidate("reupload", downloadtest.WithChannel("chill uploads"), downloadtest.WithDuration(256)))
	step := newTestDownloadStep(fetcher, withTestIdentifier(&urlIdentifier{fetcher: fetcher}))

	_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})

	if !errors.Is(err, pipeline.ErrNoConfidentMatch) {
		t.Fatalf("err = %v, want ErrNoConfidentMatch", err)
	}
	if _, statErr := os.Stat(fetcher.dirOf("reupload")); !os.IsNotExist(statErr) {
		t.Errorf("the refused hold's temp dir should be removed, stat err = %v", statErr)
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

func TestDownloadStep_EveryCandidateImplausibleFailsAsNoConfidentMatch(t *testing.T) {
	ac := heldTrackContext(downloadtest.Candidate("far", downloadtest.WithDuration(100)))
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true})

	_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})

	if !errors.Is(err, pipeline.ErrNoConfidentMatch) {
		t.Fatalf("err = %v, want ErrNoConfidentMatch", err)
	}
}

type panickingFetcher struct {
	inner *gatedFetcher
	url   string
}

func (f *panickingFetcher) Fetch(ctx context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	if c.URL == f.url {
		f.inner.mu.Lock()
		f.inner.dirs[c.URL] = outDir
		f.inner.mu.Unlock()
		panic("fetcher exploded")
	}
	return f.inner.Fetch(ctx, c, outDir)
}

func TestDownloadStep_WindowedPanickingAttemptIsRejectedAndOthersStillWin(t *testing.T) {
	inner := newGatedFetcher(nil)
	fetcher := &panickingFetcher{inner: inner, url: "rank1"}
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{downloadtest.Candidate("rank1"), downloadtest.Candidate("rank2")}}

	_, err := newTestDownloadStep(fetcher, withTestVerifyWidth(2)).Execute(t.Context(), ac, pipeline.AfterSelect{})
	if err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	removeTempDirAfter(t, ac)
	if ac.Selected == nil || ac.Selected.URL != "rank2" {
		t.Fatalf("selected = %+v, want rank2", ac.Selected)
	}
	if _, statErr := os.Stat(inner.dirOf("rank1")); !os.IsNotExist(statErr) {
		t.Errorf("panicked attempt's temp dir should be removed, stat err = %v", statErr)
	}
}

func TestDownloadStep_WindowedAllAttemptsPanickingReturnsErrorNotCrash(t *testing.T) {
	inner := newGatedFetcher(nil)
	fetcher := &panickingFetcher{inner: inner, url: "only"}
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{downloadtest.Candidate("only")}}

	_, err := newTestDownloadStep(fetcher, withTestVerifyWidth(2)).Execute(t.Context(), ac, pipeline.AfterSelect{})

	if err == nil {
		t.Fatal("Execute should fail when every attempt panics")
	}
	if _, statErr := os.Stat(inner.dirOf("only")); !os.IsNotExist(statErr) {
		t.Errorf("temp dir should be removed, stat err = %v", statErr)
	}
	if ac.TempPath != "" {
		t.Errorf("TempPath = %q, want it empty when every attempt panicked", ac.TempPath)
	}
}

func TestDownloadStep_ProbeErrorIsAcceptedAndRecordsAProbeFailedSkip(t *testing.T) {
	rec := &gateRecorder{}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
		withTestProber(scriptedProber{probeErr: errors.New("probe boom")}), withTestSkips(rec))
	ac := downloadContext("")
	ac.Track.CatalogDuration = music.KnownTrackLength(200)

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	if ac.TempPath == "" {
		t.Error("probe error should still accept the candidate")
	}
	assertWindowSkips(t, rec.gates, core.SkipProbeFailed)
}

func TestDownloadStep_AProbeNoRecordingCanHaveIsAProbeFailureAndNothingIsRecordedAsTheLength(t *testing.T) {
	for name, probed := range map[string]float64{"above seven days": 8 * 24 * 60 * 60, "negative": -3, "not a number": math.NaN()} {
		t.Run(name, func(t *testing.T) {
			rec := &gateRecorder{}
			step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
				withTestProber(scriptedProber{duration: probed}), withTestSkips(rec))
			ac := downloadContext("")
			ac.Track.CatalogDuration = music.KnownTrackLength(200)

			if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
				t.Fatalf("Execute: %v", err)
			}
			removeTempDirAfter(t, ac)

			if ac.TempPath == "" {
				t.Error("an implausible probe is a probe failure, which still accepts the candidate")
			}
			if ac.ProbedDuration.Known() || ac.DurationVerified {
				t.Errorf("probed length = %v s, duration verified = %v, want neither recorded", ac.ProbedDuration.Seconds(), ac.DurationVerified)
			}
			assertWindowSkips(t, rec.gates, core.SkipProbeFailed)
		})
	}
}

func TestDownloadStep_APlausibleProbeIsRecordedAsTheProbedLength(t *testing.T) {
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestProber(scriptedProber{duration: 201.5}))
	ac := downloadContext("")
	ac.Track.CatalogDuration = music.KnownTrackLength(200)

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	if got := ac.ProbedDuration.Seconds(); got != 201.5 {
		t.Errorf("probed length = %v s, want 201.5", got)
	}
}

func TestDownloadStep_UnknownDurationIsAcceptedAndRecordsANoDurationSkip(t *testing.T) {
	rec := &gateRecorder{}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
		withTestProber(scriptedProber{duration: 200}), withTestSkips(rec))
	ac := downloadContext("")
	ac.Track.CatalogDuration = music.TrackLength{}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	if ac.TempPath == "" {
		t.Error("unknown duration should still accept the candidate")
	}
	assertWindowSkips(t, rec.gates, core.SkipNoDuration)
}

func TestDownloadStep_SuccessfulProbeRecordsNoSkip(t *testing.T) {
	rec := &gateRecorder{}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
		withTestProber(scriptedProber{duration: 200}), withTestSkips(rec))
	ac := downloadContext("")
	ac.Track.CatalogDuration = music.KnownTrackLength(200)

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	if len(rec.gates) != 0 {
		t.Errorf("recorded gates = %v, want none", rec.gates)
	}
}

type scriptedSourceFetcher struct {
	hangURL     string
	unavailable core.SourceName
	mu          sync.Mutex
	calls       map[core.SourceName]int
}

func (f *scriptedSourceFetcher) Fetch(ctx context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	f.mu.Lock()
	f.calls[c.Source]++
	f.mu.Unlock()
	if c.URL == f.hangURL {
		<-ctx.Done()
		return fetchedFrom("", ctx.Err())
	}
	if c.Source == f.unavailable {
		return fetchedFrom("", &core.SourceUnavailableError{Source: c.Source, Err: errors.New("HTTP Error 429")})
	}
	path := filepath.Join(outDir, "track.mp3")
	return fetchedFrom(path, writeFixture(path, []byte("audio-bytes")))
}

func TestDownloadStep_HungFirstCandidateDoesNotStarveFallbackSource(t *testing.T) {
	fetcher := &scriptedSourceFetcher{hangURL: "u1", calls: map[core.SourceName]int{}}
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{
		downloadtest.Candidate("u1", downloadtest.WithSource("ytmusic")),
		downloadtest.Candidate("u2", downloadtest.WithSource("ytdlp")),
	}}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	_, err := newTestDownloadStep(fetcher, withTestCandidateTimeout(50*time.Millisecond)).Execute(ctx, ac, pipeline.AfterSelect{})
	if err != nil {
		t.Fatalf("Execute = %v, want the second source to be stored", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(ac.TempDir) })
	if ac.Selected == nil || ac.Selected.URL != "u2" {
		t.Fatalf("selected = %+v, want u2", ac.Selected)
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

func TestDownloadStep_WorkspaceRejectedCandidateLeavesNoLiveDir(t *testing.T) {
	ws := newCreationRecordingWorkspace()
	step := mustNewDownloadStep(&fileWritingSearcher{err: errors.New("boom")}, ws, memory.NoopAudioIdentifier(), memory.NoopRecordingLookup(), downloadtest.SilentAudioProber(), memory.NoopVerifySkipRecorder(), pipeline.Unlimited())
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{downloadtest.Candidate("https://example.com/x")}}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err == nil {
		t.Fatal("expected download error")
	}

	if len(ws.createdDirs()) != 1 {
		t.Fatalf("created = %v, want one dir", ws.createdDirs())
	}
	if live := ws.liveDirs(); len(live) != 0 {
		t.Errorf("live dirs after rejection = %v, want none", live)
	}
}

func TestDownloadStep_WorkspaceWindowRemovesLoserAndKeepsWinnerUntilCleanup(t *testing.T) {
	ws := newCreationRecordingWorkspace()
	rank1Gate := make(chan struct{})
	fetcher := newGatedFetcher(map[string]chan struct{}{"rank1": rank1Gate})
	ac := &pipeline.AcquisitionContext{Ranked: []core.AudioCandidate{downloadtest.Candidate("rank1"), downloadtest.Candidate("rank2")}}
	done := make(chan error, 1)

	go func() {
		_, err := mustNewDownloadStep(fetcher, ws, memory.NoopAudioIdentifier(), memory.NoopRecordingLookup(), downloadtest.SilentAudioProber(), memory.NoopVerifySkipRecorder(), pipeline.Unlimited(), withTestVerifyWidth(2)).Execute(t.Context(), ac, pipeline.AfterSelect{})
		done <- err
	}()
	for range 2 {
		<-fetcher.started
	}
	<-fetcher.finished
	close(rank1Gate)
	if err := <-done; err != nil {
		t.Fatalf("Execute error: %v", err)
	}

	winner, loser := fetcher.dirOf("rank1"), fetcher.dirOf("rank2")
	if ac.TempDir != winner {
		t.Fatalf("TempDir = %q, want winner dir %q", ac.TempDir, winner)
	}
	if ws.removedCount(loser) != 1 {
		t.Errorf("loser dir removed %d times during the step, want 1", ws.removedCount(loser))
	}
	if ws.removedCount(winner) != 0 {
		t.Errorf("winner dir removed during the step")
	}
	if _, err := os.Stat(winner); err != nil {
		t.Errorf("winner dir should survive until cleanup: %v", err)
	}

	pipeline.CleanupTemp(t.Context(), ws, ac)

	if ws.removedCount(winner) != 1 {
		t.Errorf("winner dir removed %d times by CleanupTemp, want 1", ws.removedCount(winner))
	}
	if _, err := os.Stat(winner); !os.IsNotExist(err) {
		t.Errorf("winner dir should be gone after CleanupTemp, stat err = %v", err)
	}
}

func TestDownloadStep_WorkspacePreviewDirCreatedAndRemovedAfterIdentify(t *testing.T) {
	ws := newCreationRecordingWorkspace()
	fetcher := &previewingFetcher{fileWritingSearcher: fileWritingSearcher{writeFile: true}}
	identifier := &durationRecordingIdentifier{match: previewMatch("mb-live", "Nessun dorma (live)")}
	step := mustNewDownloadStep(fetcher, ws, identifier, memory.NoopRecordingLookup(), downloadtest.SilentAudioProber(), memory.NoopVerifySkipRecorder(), pipeline.Unlimited())

	if _, err := step.Execute(t.Context(), previewContext(), pipeline.AfterSelect{}); err == nil {
		t.Fatal("expected the live preview to reject the only candidate")
	}

	if len(fetcher.previewDirs) != 1 {
		t.Fatalf("preview dirs = %v, want one", fetcher.previewDirs)
	}
	preview := fetcher.previewDirs[0]
	if !strings.HasPrefix(filepath.Base(preview), core.TempDirPrefix+"preview-") {
		t.Errorf("preview dir %q, want a %spreview-* dir", preview, core.TempDirPrefix)
	}
	if ws.removedCount(preview) != 1 {
		t.Errorf("preview dir removed %d times, want 1", ws.removedCount(preview))
	}
	if _, err := os.Stat(preview); !os.IsNotExist(err) {
		t.Errorf("preview dir should be gone, stat err = %v", err)
	}
}

func TestDownloadStep_WorkspaceRollbackWithOnlyTempPathRemovesThatFile(t *testing.T) {
	ws := newCreationRecordingWorkspace()
	file := filepath.Join(t.TempDir(), "track.mp3")
	if err := writeFixture(file, []byte("x")); err != nil {
		t.Fatal(err)
	}

	step := mustNewDownloadStep(&fileWritingSearcher{}, ws, memory.NoopAudioIdentifier(), memory.NoopRecordingLookup(), downloadtest.SilentAudioProber(), memory.NoopVerifySkipRecorder(), pipeline.Unlimited())
	if err := step.Rollback(t.Context(), &pipeline.AcquisitionContext{TempPath: file}); err != nil {
		t.Fatalf("Rollback error: %v", err)
	}

	if got := ws.removedPaths(); len(got) != 1 || got[0] != file {
		t.Errorf("removed = %v, want exactly [%s]", got, file)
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

type stubVersionLookup struct {
	mu    sync.Mutex
	facts map[string]core.RecordingFacts
	err   error
	calls []string
}

func (s *stubVersionLookup) RecordingByMBID(_ context.Context, mbid core.MBID) (core.RecordingFacts, bool, error) {
	s.mu.Lock()
	s.calls = append(s.calls, string(mbid))
	s.mu.Unlock()
	if s.err != nil {
		return core.RecordingFacts{}, false, s.err
	}
	facts, found := s.facts[string(mbid)]
	return facts, found, nil
}

func plainTitledLinks(mbids ...string) core.RecordingMatch {
	recordings := make([]core.LinkedRecording, 0, len(mbids))
	linked := make([]core.MBID, len(mbids))
	for i, mbid := range mbids {
		linked[i] = core.MBID(mbid)
		recordings = append(recordings, core.LinkedRecording{MBID: linked[i], Title: "Sunglasses at Night", Artists: []string{"Corey Hart"}})
	}
	return core.RecordingMatch{FingerprintID: "ac-linked", MBIDs: linked, Score: 0.97, Results: linkedResults(recordings...)}
}

func TestDownloadStep_SoftNeedsTheSameVersionLabels(t *testing.T) {
	plain := core.RecordingFacts{MBID: "mb-linked", Title: "Sunglasses at Night"}
	acoustic := core.RecordingFacts{MBID: "mb-linked", Title: "Sunglasses at Night", Disambiguation: "acoustic"}
	remastered := core.RecordingFacts{MBID: "mb-linked", Title: "Sunglasses at Night", Disambiguation: "remastered"}
	factsLookup := func(facts core.RecordingFacts) *stubVersionLookup {
		return &stubVersionLookup{facts: map[string]core.RecordingFacts{string(facts.MBID): facts}}
	}
	tests := []struct {
		name         string
		lookup       *stubVersionLookup
		title        string
		wantReject   string
		wantVerdict  matching.StoredVerdict
		wantVerified bool
	}{
		{"an acoustic disambiguation with an acoustic title is another version", factsLookup(acoustic), "Sunglasses at Night (Acoustic)", "contradicted", "", false},
		{"matching labels are soft", factsLookup(plain), "", "", matching.VerdictSoft, false},
		{"a remaster disambiguation is the same version", factsLookup(remastered), "", "", matching.VerdictSoft, false},
		{"a failed lookup is not soft", &stubVersionLookup{err: errors.New("musicbrainz down")}, "", "", matching.VerdictUnknown, false},
		{"an unknown recording is not soft", &stubVersionLookup{}, "", "", matching.VerdictUnknown, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
				withTestIdentifier(&stubIdentifier{match: plainTitledLinks("mb-linked")}), withTestLookup(tt.lookup))
			ac := downloadContext("mb-master")
			retitleRanked(ac, tt.title)

			_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})
			switch {
			case tt.wantReject != "":
				requireRejectedAs(t, err, ac, tt.wantReject)
			case tt.wantVerdict == matching.VerdictUnknown:
				requireHeldBelowTheFloor(t, err)
			default:
				verdict, verified := acceptedVerdict(t, err, ac)
				if verdict != tt.wantVerdict {
					t.Errorf("verdict = %q, want %q", verdict, tt.wantVerdict)
				}
				if verified != tt.wantVerified {
					t.Errorf("verified = %v, want %v", verified, tt.wantVerified)
				}
			}
		})
	}
}

func requireRejectedAs(t *testing.T, err error, ac *pipeline.AcquisitionContext, wantReject string) {
	t.Helper()
	if err == nil || len(ac.Rejections) == 0 || !strings.HasPrefix(ac.Rejections[0].Reason, wantReject) {
		t.Fatalf("err = %v, rejections = %+v, want every candidate rejected as %q", err, ac.Rejections, wantReject)
	}
}

func requireHeldBelowTheFloor(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, pipeline.ErrNoConfidentMatch) {
		t.Fatalf("err = %v, want an unverified match held below the confidence floor", err)
	}
}

func retitleRanked(ac *pipeline.AcquisitionContext, title string) {
	for i := range ac.Ranked {
		ac.Ranked[i].Title = title
	}
}

func acceptedVerdict(t *testing.T, err error, ac *pipeline.AcquisitionContext) (matching.StoredVerdict, bool) {
	t.Helper()
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)
	return ac.Verdict.Kind, ac.Provenance() == music.ProvenanceVerified
}

func TestDownloadStep_ASoftVerdictIsAcceptedButNotIdentityVerified(t *testing.T) {
	tests := []struct {
		name        string
		catalog     float64
		wantProvens music.DownloadProvenance
	}{
		{"a corroborated length is corroborated", 180, music.ProvenanceCorroborated},
		{"an uncorroborated length is best effort", 0, music.ProvenanceBestEffort},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lookup := &stubVersionLookup{facts: map[string]core.RecordingFacts{
				"mb-linked": {MBID: "mb-linked", Title: "Sunglasses at Night"},
			}}
			step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
				withTestIdentifier(&stubIdentifier{match: plainTitledLinks("mb-linked")}), withTestLookup(lookup),
				withTestProber(&queueProber{durations: []float64{180, 180}}))
			ac := downloadContext("mb-master")
			ac.Track.CatalogDuration = music.KnownTrackLength(tt.catalog)
			ac.Identity.Duration = music.KnownTrackLength(tt.catalog)
			retitleRanked(ac, "")

			if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
				t.Fatalf("Execute: %v", err)
			}
			removeTempDirAfter(t, ac)
			if ac.Verdict.Kind != matching.VerdictSoft {
				t.Errorf("verdict = %q, want soft", ac.Verdict.Kind)
			}
			if ac.IdentityVerified {
				t.Error("IdentityVerified = true, want false on a soft verdict")
			}
			if got := ac.Provenance(); got != tt.wantProvens {
				t.Errorf("provenance = %q, want %q", got, tt.wantProvens)
			}
		})
	}
}

func fourLinksOneOfThemAnotherTitle() core.RecordingMatch {
	match := plainTitledLinks("mb-1", "mb-2", "mb-3", "mb-4")
	match.Results[0].Recordings[3].Title = "Take On Me"
	return match
}

func TestDownloadStep_WidthOne_VersionLookupsAreCappedAndCachedPerJob(t *testing.T) {
	acoustic := func(mbid string) core.RecordingFacts {
		return core.RecordingFacts{MBID: core.MBID(mbid), Title: "Sunglasses at Night", Disambiguation: "acoustic"}
	}
	lookup := &stubVersionLookup{facts: map[string]core.RecordingFacts{
		"mb-1": acoustic("mb-1"), "mb-2": acoustic("mb-2"), "mb-3": acoustic("mb-3"), "mb-4": acoustic("mb-4"),
	}}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
		withTestIdentifier(&stubIdentifier{match: fourLinksOneOfThemAnotherTitle()}), withTestLookup(lookup), withTestVerifyWidth(1))
	ac := downloadContext("mb-master")
	for i := range ac.Ranked {
		ac.Ranked[i].Title = "Sunglasses at Night (Acoustic)"
	}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err == nil {
		t.Fatal("expected every candidate rejected as another version")
	}
	if len(ac.Rejections) != 2 {
		t.Fatalf("rejections = %+v, want one per candidate", ac.Rejections)
	}
	if want := []string{"mb-1", "mb-2", "mb-3"}; !equalStrings(lookup.calls, want) {
		t.Errorf("lookups = %v, want %v: three per candidate, the second candidate served from the job's cache", lookup.calls, want)
	}
}

func versionLookupsFor(t *testing.T, match core.RecordingMatch, otherTitled ...int) []string {
	t.Helper()
	for _, i := range otherTitled {
		match.Results[0].Recordings[i].Title = "Take On Me"
		match.Results[0].Recordings[i].Artists = []string{"a-ha"}
	}
	lookup := &stubVersionLookup{facts: map[string]core.RecordingFacts{}}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
		withTestIdentifier(&stubIdentifier{match: match}), withTestLookup(lookup), withTestVerifyWidth(1))
	ac := downloadContext("mb-master")
	ac.Identity.MBIDs = []core.MBID{"mb-merged"}
	ac.Ranked = ac.Ranked[:1]
	t.Cleanup(func() { _ = os.RemoveAll(filepath.Dir(ac.TempPath)) })

	_, _ = step.Execute(t.Context(), ac, pipeline.AfterSelect{})
	return lookup.calls
}

func TestDownloadStep_VersionLookupsSkipTheBoundRecordingsAndStartWithTheSameTitle(t *testing.T) {
	calls := versionLookupsFor(t, plainTitledLinks("mb-other", "mb-master", "mb-merged", "mb-dup"), 0)

	if want := []string{"mb-dup", "mb-other"}; !equalStrings(calls, want) {
		t.Errorf("lookups = %v, want %v: the same-title link first, then the other, never the bound or merged recording", calls, want)
	}
}

func TestDownloadStep_AVersionLookupSpendsOneOfTheCandidatesLookupsPerRecording(t *testing.T) {
	calls := versionLookupsFor(t, plainTitledLinks("mb-dup", "mb-o1", "mb-o2", "mb-o3"), 1, 2, 3)

	if want := []string{"mb-dup", "mb-o1", "mb-o2"}; !equalStrings(calls, want) {
		t.Errorf("lookups = %v, want %v: a same-title link is one lookup, not two, so three distinct recordings fit the cap", calls, want)
	}
}

func equalStrings(a, b []string) bool {
	return len(a) == len(b) && strings.Join(a, "\x00") == strings.Join(b, "\x00")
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

func TestDownloadStep_AFingerprintNamingAnotherSongIsOneSourceSoItIsHeldAndNeverRejected(t *testing.T) {
	identifier := &stubIdentifier{match: differentSongMatch()}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestIdentifier(identifier))
	ac := downloadContext("mb-master")

	_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})

	if !errors.Is(err, pipeline.ErrNoConfidentMatch) || len(ac.Rejections) != 0 || identifier.calls != 2 {
		t.Errorf("err = %v, rejections = %+v, identify calls = %d, want both candidates fingerprinted and held, none rejected", err, ac.Rejections, identifier.calls)
	}
}

func TestDownloadStep_AFingerprintNamingAnotherSongAndATitleWithOtherVersionTagsContradict(t *testing.T) {
	identifier := &stubIdentifier{match: differentSongMatch()}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestIdentifier(identifier))
	ac := downloadContext("mb-master")
	ac.Ranked = []core.AudioCandidate{downloadtest.Candidate(
		"https://youtube.com/watch?v=live0000000",
		downloadtest.WithTitle("Corey Hart - Sunglasses at Night (Live)"),
	)}

	_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})

	if err == nil || len(ac.Rejections) != 1 || ac.Rejections[0].Stage != pipeline.RejectFingerprint || !strings.HasPrefix(ac.Rejections[0].Reason, "contradicted") {
		t.Errorf("err = %v, rejections = %+v, want one fingerprint rejection: two sources agree the file is something else", err, ac.Rejections)
	}
}

func TestDownloadStep_TheGradeOfAVerifiedFileIsTheJudgesAndFollowsTheSource(t *testing.T) {
	cases := map[string]struct {
		candidate core.AudioCandidate
		want      string
	}{
		"an art track": {downloadtest.Candidate(
			"https://music.youtube.com/watch?v=art00000000",
			downloadtest.WithTitle("Sunglasses at Night"),
			downloadtest.WithKind(core.KindOfficialAudio),
		), "A"},
		"a fan upload": {downloadtest.Candidate(
			"https://youtube.com/watch?v=fan00000000",
			downloadtest.WithTitle("Sunglasses at Night"),
			downloadtest.WithKind(core.KindUpload),
			downloadtest.WithChannel("Some Fan"),
		), "B"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestIdentifier(&stubIdentifier{match: referenceMatch()}))
			ac := downloadContext("mb-master")
			ac.Ranked = []core.AudioCandidate{tc.candidate}

			if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
				t.Fatalf("Execute: %v", err)
			}
			removeTempDirAfter(t, ac)

			if got := string(ac.CollectEvidence().Grade); got != tc.want {
				t.Errorf("grade = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDownloadStep_ATrackWithNoCatalogIdentityIsGradedBestAvailable(t *testing.T) {
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true})
	ac := &pipeline.AcquisitionContext{
		Track: pipeline.TrackRef{Title: "Leaked Song", Artist: "Corey Hart"},
		Ranked: []core.AudioCandidate{downloadtest.Candidate(
			"https://youtube.com/watch?v=leak0000000",
			downloadtest.WithTitle("Leaked Song"),
			downloadtest.WithKind(core.KindOfficialAudio),
		)},
	}

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	if got := string(ac.CollectEvidence().Grade); got != "best_available" {
		t.Errorf("grade = %q, want best_available: nothing in the catalog to judge the audio against", got)
	}
}

func TestDownloadStep_ASameTitleLinkWhoseVersionWasNeverLookedUpIsNeverLikely(t *testing.T) {
	match := plainTitledLinks("mb-linked")
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestIdentifier(&stubIdentifier{match: match}))
	ac := downloadContext("mb-master")

	_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})

	if !errors.Is(err, pipeline.ErrNoConfidentMatch) || ac.IdentityVerified {
		t.Errorf("err = %v, identity verified = %v, want the unverifiable duplicate held as unknown", err, ac.IdentityVerified)
	}
}

func TestDownloadStep_ALinkWithNoMBIDNamesNothingSoItNeverContradicts(t *testing.T) {
	match := core.RecordingMatch{
		FingerprintID: "ac-nameless", Score: 0.97,
		Results: linkedResults(core.LinkedRecording{Title: "Take On Me", Artists: []string{"a-ha"}}),
	}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true}, withTestIdentifier(&stubIdentifier{match: match}))
	ac := downloadContext("mb-master")
	ac.Ranked = []core.AudioCandidate{downloadtest.Candidate(
		"https://youtube.com/watch?v=live0000000",
		downloadtest.WithTitle("Corey Hart - Sunglasses at Night (Live)"),
	)}

	_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})

	if len(ac.Rejections) != 0 || !errors.Is(err, pipeline.ErrNoConfidentMatch) {
		t.Errorf("err = %v, rejections = %+v, want the nameless link ignored and the lone title tag held as unknown", err, ac.Rejections)
	}
}

func TestDownloadStep_AZeroFloorIsUsedAsGiven(t *testing.T) {
	fetcher := newGatedFetcher(nil)
	ac := heldTrackContext(downloadtest.Candidate("reupload", downloadtest.WithChannel("chill uploads"), downloadtest.WithDuration(236)))
	step := newTestDownloadStep(fetcher, withTestIdentifier(&urlIdentifier{fetcher: fetcher}), withTestStepFloor(0))

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("a floor of 0 should store the held candidate, got %v", err)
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
		{"just past the allowance long is rejected as an other version", 206.5, true, fmt.Sprintf(pipeline.RejectOtherVersionOffLengthFmt, 6.5)},
		{"just past the allowance short is rejected as an other version", 193.5, true, fmt.Sprintf(pipeline.RejectOtherVersionOffLengthFmt, -6.5)},
		{"inside the loose window but past the allowance is rejected as an other version", 214, true, fmt.Sprintf(pipeline.RejectOtherVersionOffLengthFmt, 14.0)},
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

type windowSiblingFetcher struct{ *gatedFetcher }

func (f windowSiblingFetcher) PreviewFetcherFor(core.AudioCandidate) (ports.PreviewFetcher, bool) {
	return f, true
}

func (f windowSiblingFetcher) FetchPreview(_ context.Context, c core.AudioCandidate, outDir string, _ int) (string, error) {
	path := filepath.Join(outDir, "preview-"+c.URL+".mp3")
	return path, writeFixture(path, []byte("preview-bytes"))
}

type cancelledSiblingIdentifier struct {
	fetcher       *gatedFetcher
	rank2Started  chan struct{}
	rank2Starting sync.Once
}

func (i *cancelledSiblingIdentifier) Identify(ctx context.Context, path string, _ music.TrackLength) (core.RecordingMatch, error) {
	if strings.Contains(path, "rank2") || filepath.Dir(path) == i.fetcher.dirOf("rank2") {
		i.rank2Starting.Do(func() { close(i.rank2Started) })
		<-ctx.Done()
		return core.RecordingMatch{}, ctx.Err()
	}
	<-i.rank2Started
	return hardMatch(), nil
}

type cancelledSiblingProber struct{ fetcher *gatedFetcher }

func (p cancelledSiblingProber) ProbeDuration(ctx context.Context, path string) (music.TrackLength, error) {
	if filepath.Dir(path) == p.fetcher.dirOf("rank2") {
		<-ctx.Done()
		return music.TrackLength{}, ctx.Err()
	}
	return music.KnownTrackLength(236), nil
}

func (p cancelledSiblingProber) ValidateDecodable(context.Context, string) error { return nil }

func TestDownloadStep_ACancelledWindowSiblingRecordsNoVerifySkip(t *testing.T) {
	fetcher := newGatedFetcher(nil)
	identifier := &cancelledSiblingIdentifier{fetcher: fetcher, rank2Started: make(chan struct{})}
	rec := &gateRecorder{}
	ac := heldTrackContext(
		downloadtest.Candidate(
			"rank1",
			downloadtest.WithChannel("Corey Hart - Topic"),
			downloadtest.WithDuration(236),
		),
		downloadtest.Candidate(
			"rank2",
			downloadtest.WithChannel("Corey Hart - Topic"),
			downloadtest.WithDuration(236),
		),
	)
	step := newTestDownloadStep(windowSiblingFetcher{fetcher},
		withTestIdentifier(identifier), withTestProber(cancelledSiblingProber{fetcher: fetcher}),
		withTestSkips(rec), withTestVerifyWidth(2))
	logs := logging.CaptureJSON(t, slog.LevelDebug)

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	if ac.Selected == nil || ac.Selected.URL != "rank1" {
		t.Fatalf("selected = %+v, want rank1", ac.Selected)
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if len(rec.gates) != 0 {
		t.Errorf("recorded gates = %v, want none for a sibling cancelled by the win", rec.gates)
	}
	for _, event := range []string{"acquisition.probe_failed_accepting", "acquisition.preview_fallback", "acquisition.identify_failed"} {
		if strings.Contains(logs.String(), event) {
			t.Errorf("logged %s for a cancelled sibling", event)
		}
	}
}

func TestDownloadStep_AProbeFailureOnALiveAttemptIsStillASkip(t *testing.T) {
	rec := &gateRecorder{}
	prober := scriptedProber{probeErr: errors.New("ffprobe exploded")}
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
		withTestProber(prober), withTestSkips(rec), withTestVerifyWidth(1))
	ac := heldTrackContext(downloadtest.Candidate("only", downloadtest.WithDuration(236)))

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	assertWindowSkips(t, rec.gates, core.SkipProbeFailed)
}

func TestDownloadStep_ConcurrentCandidatesShareOneVersionLookup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lookup := &gatedVersionLookup{started: make(chan struct{}), release: make(chan struct{})}
		step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
			withTestIdentifier(&stubIdentifier{match: plainTitledLinks("mb-linked")}), withTestLookup(lookup), withTestVerifyWidth(2))
		ac := downloadContext("mb-master")
		for i := range ac.Ranked {
			ac.Ranked[i].Title = ""
		}
		done := make(chan error, 1)
		go func() {
			_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})
			done <- err
		}()
		<-lookup.started
		synctest.Wait()
		close(lookup.release)

		if err := <-done; err != nil {
			t.Fatalf("Execute: %v", err)
		}
		removeTempDirAfter(t, ac)

		if got := lookup.calls.Load(); got != 1 {
			t.Errorf("lookups = %d, want 1: both candidates share one MusicBrainz call", got)
		}
	})
}

type gatedVersionLookup struct {
	started chan struct{}
	release chan struct{}
	calls   atomic.Int32
}

func (g *gatedVersionLookup) RecordingByMBID(ctx context.Context, mbid core.MBID) (core.RecordingFacts, bool, error) {
	if g.calls.Add(1) == 1 {
		close(g.started)
	}
	select {
	case <-g.release:
		return core.RecordingFacts{MBID: mbid, Title: "Sunglasses at Night"}, true, nil
	case <-ctx.Done():
		return core.RecordingFacts{}, false, ctx.Err()
	}
}

func TestDownloadStep_ALookupSharedWithACancelledJobStillAnswersTheOtherJob(t *testing.T) {
	logs := logging.CaptureJSON(t, slog.LevelDebug)
	synctest.Test(t, func(t *testing.T) {
		lookup := &gatedVersionLookup{started: make(chan struct{}), release: make(chan struct{})}
		step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
			withTestIdentifier(&stubIdentifier{match: plainTitledLinks("mb-linked")}), withTestLookup(lookup), withTestVerifyWidth(1))
		run := func(ctx context.Context) <-chan struct{} {
			done := make(chan struct{})
			ac := downloadContext("mb-master")
			ac.Ranked = ac.Ranked[:1]
			ac.Ranked[0].Title = ""
			go func() {
				defer close(done)
				_, _ = step.Execute(ctx, ac, pipeline.AfterSelect{})
				if ac.TempPath != "" {
					_ = os.RemoveAll(filepath.Dir(ac.TempPath))
				}
			}()
			return done
		}
		leaderCtx, cancelLeader := context.WithCancel(t.Context())
		leader := run(leaderCtx)
		<-lookup.started
		synctest.Wait()
		follower := run(t.Context())
		synctest.Wait()

		cancelLeader()
		synctest.Wait()
		close(lookup.release)
		<-leader
		<-follower

		if got := lookup.calls.Load(); got != 1 {
			t.Errorf("lookups = %d, want 1: the second job shares the first job's call", got)
		}
	})
	if failed := strings.Count(logs.String(), "acquisition.version_lookup_failed"); failed > 1 {
		t.Errorf("%d lookups failed, want at most the cancelled job's own: the other job must not inherit its cancellation:\n%s", failed, logs.String())
	}
}

type panickingVersionLookup struct{}

func (panickingVersionLookup) RecordingByMBID(context.Context, core.MBID) (core.RecordingFacts, bool, error) {
	panic("lookup exploded")
}

func TestDownloadStep_APanickingVersionLookupFailsOnlyThatLookup(t *testing.T) {
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
		withTestIdentifier(&stubIdentifier{match: plainTitledLinks("mb-linked")}), withTestLookup(panickingVersionLookup{}), withTestVerifyWidth(1))
	ac := downloadContext("mb-master")
	ac.Ranked = ac.Ranked[:1]
	ac.Ranked[0].Title = ""
	removeTempDirAfter(t, ac)

	_, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{})

	if err != nil && strings.Contains(err.Error(), "panic") {
		t.Fatalf("Execute: %v, want the lookup's panic contained as a missing fact", err)
	}
}

func TestDownloadStep_AnEmptyFingerprintIsAVerifySkip(t *testing.T) {
	logs := logging.CaptureJSON(t, slog.LevelDebug)
	rec := &gateRecorder{}
	empty := fmt.Errorf("/tmp/x.mp3: %w", core.ErrEmptyFingerprint)
	step := newTestDownloadStep(&fileWritingSearcher{writeFile: true},
		withTestIdentifier(&stubIdentifier{err: empty}), withTestSkips(rec))
	ac := downloadContext("mb-master")
	ac.Track.CatalogDuration = music.KnownTrackLength(200)

	if _, err := step.Execute(t.Context(), ac, pipeline.AfterSelect{}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	removeTempDirAfter(t, ac)

	assertWindowSkips(t, rec.gates, "identify_failed")
	downloadtest.FindLogRecord(t, logs, "acquisition.identify_failed")
	if strings.Contains(logs.String(), "acquisition.identify_unknown") {
		t.Errorf("empty fingerprint logged as identify_unknown: %s", logs.String())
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
	step := mustNewDownloadStep(fetcher, osWorkspace{}, &stubIdentifier{match: referenceMatch()}, memory.NoopRecordingLookup(), downloadtest.SilentAudioProber(), memory.NoopVerifySkipRecorder(), pipeline.Unlimited(), withTestVerifyWidth(width))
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
		step := mustNewDownloadStep(fetcher, osWorkspace{}, &stubIdentifier{match: referenceMatch()}, memory.NoopRecordingLookup(), downloadtest.SilentAudioProber(), memory.NoopVerifySkipRecorder(), pipeline.Unlimited(), withTestVerifyWidth(width))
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

func TestResolvedIdentity_StandingInTheDarkCatalogLengthConflictReachesTheReaders(t *testing.T) {
	const isrc, mbid = "USAAA2400001", "standing-in-the-dark-live"
	resolver := downloadtest.RecordedResolver(
		[]music.RecordingIdentity{{Title: "Standing In The Dark (Live)", Artist: "Artist", ISRC: isrc, RecordingMBID: mbid, DurationSeconds: 197}},
		[]core.ISRCRecording{{MBID: mbid, Duration: music.KnownTrackLength(197)}}, nil)
	ac := &pipeline.AcquisitionContext{
		Track:   pipeline.TrackRef{Title: "Standing In The Dark (Live)", Artist: "Artist", ISRC: isrc, CatalogDuration: music.KnownTrackLength(300)},
		Verdict: matching.AudioVerdict{Kind: matching.VerdictHard, Surviving: []core.LinkedRecording{{MBID: mbid}}},
	}

	pipeline.ResolveIdentity(t.Context(), resolver, ac)

	if ac.Identity.ReferenceDoubted || ac.Identity.Duration != music.KnownTrackLength(197) {
		t.Fatalf("identity = %+v, want the 197s reference undoubted", ac.Identity)
	}
	if got := lengthsOf(ac).Resolved(); got != music.KnownTrackLength(197) {
		t.Errorf("resolved length = %v, want 197", got)
	}
	if lengthsOf(ac).Corroborated() {
		t.Error("lengths corroborated = true, want false: catalog 300s and reference 197s still disagree")
	}
	ac.Track.ISRC = ""
	if got, source := provenISRCOf(ac); got != isrc || source != core.ProofFingerprint {
		t.Errorf("proven ISRC = (%q, %q), want (%q, fingerprint): with the catalog's own ISRC set aside, the surviving recording on the undoubted reference proves it", got, source, isrc)
	}
}

func TestDownloadStep_RollbackLogsAScratchFolderItCouldNotRemove(t *testing.T) {
	logs := logging.CaptureJSON(t, slog.LevelDebug)
	step := mustNewDownloadStep(&fileWritingSearcher{}, failingRemoveWorkspace{}, memory.NoopAudioIdentifier(), memory.NoopRecordingLookup(), downloadtest.SilentAudioProber(), memory.NoopVerifySkipRecorder(), pipeline.Unlimited())

	if err := step.Rollback(t.Context(), &pipeline.AcquisitionContext{TempDir: "/tmp/altune-acquire-x"}); err != nil {
		t.Fatalf("Rollback: %v, want nil", err)
	}

	downloadtest.FindLogRecord(t, logs, "temp_cleanup_failed")
}
