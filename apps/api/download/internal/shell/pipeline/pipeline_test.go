package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/ids/idstest"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/random"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func coreStepsOver(sources *pipeline.SourceRegistry, store *objectStore, workspace ports.ScratchFolder) pipeline.Pipeline {
	steps, err := pipeline.CoreSteps(pipeline.CoreStepDeps{Timeout: clock.NewTimeout, Sources: sources, Tagger: memory.NoopAudioTagger(), Store: store, Prober: downloadtest.SilentAudioProber(), Identifier: memory.NoopAudioIdentifier(), Lookup: memory.NoopRecordingLookup(), Skips: memory.NoopVerifySkipRecorder(), Orphans: pipeline.MustDirectDeleteOrphans(store), Refs: downloadtest.SilentAudioRefLookup(), Sleep: downloadtest.InstantSleep, Unit: random.Real, Now: downloadtest.FixedNow, Workspace: workspace, Limit: pipeline.Unlimited()}, pipeline.DefaultDownloadSettings(), pipeline.StoreSettings{})
	if err != nil {
		panic(err)
	}
	return steps
}

func TestBuildAudioRef_TakesItsExtensionFromTheDownloadedFile(t *testing.T) {
	tests := []struct {
		name     string
		track    pipeline.TrackRef
		tempPath string
		want     string
	}{
		{
			name:     "basic",
			track:    pipeline.TrackRef{UserID: ids.NewUserId(idstest.Named("user-1")), Artist: "The Weeknd", Album: "After Hours", Title: "Blinding Lights"},
			tempPath: "/tmp/acquire/Blinding Lights.mp3",
			want:     idstest.Named("user-1").String() + "/the weeknd/after hours/blinding lights.mp3",
		},
		{
			name:     "empty album uses unknown",
			track:    pipeline.TrackRef{UserID: ids.NewUserId(idstest.Named("user-1")), Artist: "Drake", Album: "", Title: "God's Plan"},
			tempPath: "/tmp/acquire/God's Plan.mp3",
			want:     idstest.Named("user-1").String() + "/drake/unknown album/gods plan.mp3",
		},
		{
			name:     "special chars stripped and normalized",
			track:    pipeline.TrackRef{UserID: ids.NewUserId(idstest.Named("user-1")), Artist: "AC/DC", Album: "Back in Black", Title: "Thunderstruck"},
			tempPath: "/tmp/acquire/Thunderstruck.mp3",
			want:     idstest.Named("user-1").String() + "/ac dc/back in black/thunderstruck.mp3",
		},
		{
			name:     "extension follows downloaded file",
			track:    pipeline.TrackRef{UserID: ids.NewUserId(idstest.Named("user-1")), Artist: "Drake", Album: "Views", Title: "One Dance"},
			tempPath: "/tmp/acquire/One Dance.m4a",
			want:     idstest.Named("user-1").String() + "/drake/views/one dance.m4a",
		},
		{
			name:     "no extension falls back to mp3",
			track:    pipeline.TrackRef{UserID: ids.NewUserId(idstest.Named("user-1")), Artist: "Drake", Album: "Views", Title: "One Dance"},
			tempPath: "",
			want:     idstest.Named("user-1").String() + "/drake/views/one dance.mp3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pipeline.BuildAudioRef(tt.track, tt.tempPath); string(got) != tt.want {
				t.Errorf("BuildAudioRef = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestProvenance_IsOnlyAsStrongAsWhatWasVerified(t *testing.T) {
	tests := []struct {
		name string
		ac   pipeline.AcquisitionContext
		want music.DownloadProvenance
	}{
		{
			name: "fingerprint match is the strongest claim",
			ac: pipeline.AcquisitionContext{
				IdentityVerified: true,
				DurationVerified: true,
				Identity:         core.ResolvedRecording{Duration: music.KnownTrackLength(181)},
			},
			want: music.ProvenanceVerified,
		},
		{
			name: "length corroborated by discovery but no fingerprint",
			ac: pipeline.AcquisitionContext{
				DurationVerified: true,
				Track:            pipeline.TrackRef{CatalogDuration: music.KnownTrackLength(181)},
				Identity:         core.ResolvedRecording{Duration: music.KnownTrackLength(181)},
			},
			want: music.ProvenanceCorroborated,
		},
		{
			name: "length checked against saved metadata only",
			ac:   pipeline.AcquisitionContext{DurationVerified: true},
			want: music.ProvenanceBestEffort,
		},
		{
			name: "nothing verified",
			ac:   pipeline.AcquisitionContext{},
			want: music.ProvenanceBestEffort,
		},
		{
			name: "a best-effort settlement outranks a fingerprint match",
			ac:   pipeline.AcquisitionContext{BestEffort: true, IdentityVerified: true},
			want: music.ProvenanceBestEffort,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.ac.Provenance(); got != tt.want {
				t.Errorf("Provenance() = %q, want %q", got, tt.want)
			}
		})
	}
}

type tierSource struct {
	name   core.SourceName
	url    string
	broken bool
}

func (s tierSource) Name() core.SourceName { return s.name }

func (s tierSource) Find(context.Context, core.FindRequest) ([]core.AudioCandidate, error) {
	return []core.AudioCandidate{downloadtest.Candidate(
		s.url,
		downloadtest.WithTitle("Blinding Lights"),
		downloadtest.WithChannel("The Weeknd - Topic"),
		downloadtest.WithArtists([]string{"The Weeknd"}),
		downloadtest.WithDuration(200),
		downloadtest.WithCategories([]string{"Music"}),
		downloadtest.WithKind(core.KindOfficialAudio),
	)}, nil
}

func (s tierSource) Fetch(_ context.Context, _ core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	if s.broken {
		return core.FetchedAudio{}, errors.New("yt-dlp: download failed")
	}
	path := filepath.Join(outDir, "track.mp3")
	return core.FetchedAudio{Path: path}, writeFixture(path, []byte("audio-bytes"))
}

func TestRunPipeline_FallbackWindowsContinueTheFirstTiersCount(t *testing.T) {
	const firstTier, fallback = "https://example.com/first-tier", "https://example.com/fallback"
	registry := pipeline.NewSourceRegistryWithFallback(
		[]ports.AudioSource{tierSource{name: "first", url: firstTier, broken: true}},
		[]ports.AudioSource{tierSource{name: "fallback", url: fallback}})
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{ID: ids.TrackIdFromUUID(idstest.Named("t1")), Title: "Blinding Lights", Artist: "The Weeknd", CatalogDuration: music.KnownTrackLength(200)}}
	workspace := scratchfiles.New()
	steps := coreStepsOver(registry, &objectStore{objects: map[core.AudioRef]string{}}, workspace)

	if err := pipeline.RunPipeline(t.Context(), steps, ac); err != nil {
		t.Fatalf("RunPipeline: %v", err)
	}
	pipeline.CleanupTemp(t.Context(), workspace, ac)

	want := []pipeline.AttemptedCandidate{{URL: firstTier, Window: 0}, {URL: fallback, Window: 1}}
	if !slices.Equal(ac.Attempted, want) {
		t.Errorf("Attempted = %+v, want %+v: the fallback tier's windows continue the first tier's numbering", ac.Attempted, want)
	}
}

func TestRunPipeline_PlainFailureDeletesTheStoredAudioAndQueuesNothing(t *testing.T) {
	track := pending("Song", "Artist", "Album")
	ledger, store, queue := memory.NewLedger(track), newRecordingStore(), &recordingOrphanQueue{}
	ledger.FailWrites(errors.New("database unavailable"))

	err := storing{t, ledger, store, track}.executeStaged(noStages(orphaningInto(queue)))

	if err == nil {
		t.Fatal("Execute succeeded, want the failed commit")
	}
	if len(store.writes) != 1 || len(store.objects) != 0 {
		t.Errorf("writes = %v, objects = %v, want the audio stored once and deleted", store.writes, store.objects)
	}
	if recorded := queue.entries(); len(recorded) != 0 {
		t.Errorf("recorded = %+v, want nothing queued", recorded)
	}
}

type waitingCommitLedger struct{ *memory.Ledger }

func (waitingCommitLedger) Complete(ctx context.Context, _ core.TrackClaim, _ core.Completion) error {
	<-ctx.Done()
	return ctx.Err()
}

type storedAndOrphaned struct {
	store  *recordingStore
	queued []core.OrphanedAudio
	track  memory.LedgerTrack
}

type leaseOutcome int

const (
	leaseKept leaseOutcome = iota
	leaseLostMidCommit
)

func runJobWaitingOnItsCommit(t *testing.T, lease leaseOutcome) storedAndOrphaned {
	t.Helper()
	var got storedAndOrphaned
	synctest.Test(t, func(t *testing.T) {
		track := pending("Song", "Artist", "Album")
		store, orphans := newRecordingStore(), &recordingOrphanQueue{}
		svc := mustAcquisitionServices(pipeline.AcquireDeps{Ledger: waitingCommitLedger{memory.NewLedger(track)}, Sources: sourceFor(track), AudioStore: store, Workspace: scratchfiles.New(), Verification: downloadtest.VerificationPorts(), Stages: noStages(orphaningInto(orphans))})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		if lease == leaseLostMidCommit {
			go func() {
				time.Sleep(time.Second)
				cancel()
			}()
		}
		if err := svc.Execute(ctx, core.AcquisitionJob{UserID: track.UserId, TrackID: track.ID, Attempt: 1, Claim: 1, SchedulerOwned: true}); err == nil {
			t.Fatal("Execute = nil, want the error of a commit that never landed")
		}
		got = storedAndOrphaned{store: store, queued: orphans.entries(), track: track}
	})
	return got
}

func TestRunPipeline_LeaseLossKeepsTheStoredAudioAndQueuesItForTheSweep(t *testing.T) {
	run := runJobWaitingOnItsCommit(t, leaseLostMidCommit)

	if len(run.store.objects) != 1 {
		t.Fatalf("objects = %v, want the stored audio kept: the new lease owner may be serving it", run.store.objects)
	}
	want := core.OrphanedAudio{AudioRef: refOf(run.track, ""), UserId: run.track.UserId, TrackId: run.track.ID}
	if len(run.queued) != 1 || run.queued[0] != want {
		t.Errorf("recorded = %+v, want exactly %+v", run.queued, want)
	}
}

func TestRunPipeline_ElapsedAcquireDeadlineStillDeletesTheStoredAudio(t *testing.T) {
	run := runJobWaitingOnItsCommit(t, leaseKept)

	if len(run.store.objects) != 0 {
		t.Errorf("objects = %v, want the audio deleted after the acquire deadline fired", run.store.objects)
	}
	if len(run.queued) != 0 {
		t.Errorf("recorded = %+v, want nothing queued", run.queued)
	}
}

func TestCoreSteps_StopAfterStore(t *testing.T) {
	workspace, store := scratchfiles.New(), &objectStore{objects: map[core.AudioRef]string{}}
	steps := coreStepsOver(pipeline.NewSourceRegistry(tierSource{name: "only", url: "https://example.com/a"}), store, workspace)
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{
		ID: ids.TrackIdFromUUID(idstest.Named("t1")), UserID: ids.NewUserId(idstest.Named("u1")), Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours", CatalogDuration: music.KnownTrackLength(200),
	}}

	if err := pipeline.RunPipeline(t.Context(), steps, ac); err != nil {
		t.Fatalf("RunPipeline: %v", err)
	}
	pipeline.CleanupTemp(t.Context(), workspace, ac)

	if ac.AudioRef == "" || !store.holds(ac.AudioRef) {
		t.Errorf("AudioRef = %q, held = %v, want the store stage to have stored the audio", ac.AudioRef, store.objects)
	}
}

const secretCookiePath = "/run/secrets/altune/yt_cookies.txt"

func ytdlpCookieErr() error {
	stderr := "ERROR: '" + secretCookiePath + "' does not look like a Netscape format cookies file " +
		"(called with --cookies " + secretCookiePath + ")"
	return fmt.Errorf("yt-dlp download: %w (stderr: %s)", errors.New("exit status 1"), stderr)
}

func recordsNamed(ring *logging.RingBuffer, message string) []logging.CapturedRecord {
	var found []logging.CapturedRecord
	for _, r := range ring.Snapshot() {
		if r.Message == message {
			found = append(found, r)
		}
	}
	return found
}

func assertNoCookiePath(t *testing.T, records []logging.CapturedRecord, message string) {
	t.Helper()
	if len(records) == 0 {
		t.Fatalf("no %q record logged", message)
	}
	for _, r := range records {
		text := fmt.Sprint(r.Attrs)
		if strings.Contains(text, secretCookiePath) || strings.Contains(text, "/run/secrets") {
			t.Fatalf("cookie file path leaked into %q: %v", message, r.Attrs)
		}
		if !strings.Contains(text, "exit status 1") {
			t.Fatalf("redaction dropped the diagnostic error text from %q: %v", message, r.Attrs)
		}
	}
}

type failingCommitLedger struct {
	*memory.Ledger
	err error
}

func (l failingCommitLedger) Complete(context.Context, core.TrackClaim, core.Completion) error {
	return l.err
}

type panickingCommitLedger struct{ *memory.Ledger }

func (panickingCommitLedger) Complete(context.Context, core.TrackClaim, core.Completion) error {
	panic("commit exploded")
}

func TestRunPipeline_APanicInTheLastStageRollsBackTheStoredAudio(t *testing.T) {
	track := pending("Song", "Artist", "Album")
	store := newRecordingStore()

	err := storing{t, panickingCommitLedger{memory.NewLedger(track)}, store, track}.execute()

	var stepErr *pipeline.StepError
	if !errors.As(err, &stepErr) || stepErr.Step != "update_track" {
		t.Fatalf("Execute = %v, want a StepError naming update_track", err)
	}
	if len(store.writes) != 1 || len(store.objects) != 0 {
		t.Errorf("writes = %v, objects = %v, want the audio stored once and rolled back", store.writes, store.objects)
	}
}

type cancellingTagger struct{ cancel context.CancelFunc }

func (t cancellingTagger) Tag(context.Context, string, core.TrackTags) error {
	t.cancel()
	return nil
}

func TestRunPipeline_ACancelledJobStopsBeforeTheNextStage(t *testing.T) {
	track := pending("Song", "Artist", "Album")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	store := newRecordingStore()
	svc := mustAcquisitionServices(pipeline.AcquireDeps{Ledger: memory.NewLedger(track), Sources: sourceFor(track), AudioStore: store, Workspace: scratchfiles.New(), Verification: downloadtest.VerificationPorts(), Stages: noStages(taggedBy(cancellingTagger{cancel}))})

	err := svc.Execute(ctx, core.AcquisitionJob{UserID: track.UserId, TrackID: track.ID})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Execute = %v, want the cancellation reported", err)
	}
	if len(store.writes) != 0 {
		t.Errorf("writes = %v, want the store stage never started", store.writes)
	}
}

func TestRunPipeline_StepFailedLogRedactsCookiePath(t *testing.T) {
	ring := logging.CaptureRing(t, "debug")
	track := pending("Song", "Artist", "Album")
	ledger := failingCommitLedger{Ledger: memory.NewLedger(track), err: ytdlpCookieErr()}

	err := storing{t, ledger, newRecordingStore(), track}.execute()

	if err == nil {
		t.Fatal("expected pipeline error")
	}
	assertNoCookiePath(t, recordsNamed(ring, "pipeline step failed"), "pipeline step failed")
}

func TestRunPipeline_RollbackFailedLogRedactsCookiePath(t *testing.T) {
	ring := logging.CaptureRing(t, "debug")
	synctest.Test(t, func(t *testing.T) {
		track := pending("Song", "Artist", "Album")
		ledger := failingCommitLedger{Ledger: memory.NewLedger(track), err: errors.New("boom")}
		store := newRecordingStore()
		store.deleteErr = ytdlpCookieErr()

		_ = storing{t, ledger, store, track}.execute()

		assertNoCookiePath(t, recordsNamed(ring, "rollback failed"), "rollback failed")
	})
}

type finesseSource struct {
	candidates []core.AudioCandidate
	broken     string
}

func (finesseSource) Name() core.SourceName { return "finesse" }

func (s finesseSource) Find(context.Context, core.FindRequest) ([]core.AudioCandidate, error) {
	return s.candidates, nil
}

func (s finesseSource) Fetch(_ context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	if c.URL == s.broken {
		return core.FetchedAudio{}, errors.New("every candidate failed")
	}
	path := filepath.Join(outDir, "track.mp3")
	return core.FetchedAudio{Path: path}, writeFixture(path, []byte("audio-bytes"))
}

const (
	finesseAlbumURL  = "https://music.youtube.com/watch?v=aaaaaaaaaaa"
	finesseUploadURL = "https://music.youtube.com/watch?v=bbbbbbbbbbb"
)

func finesseOn(url, album string) core.AudioCandidate {
	return downloadtest.Candidate(
		url,
		downloadtest.WithTitle("Finesse"),
		downloadtest.WithDuration(191),
		downloadtest.WithArtists([]string{"Bruno Mars"}),
		downloadtest.WithAlbum(album),
		downloadtest.WithKind(core.KindOfficialAudio),
	)
}

func shadowedRun(t *testing.T, source finesseSource) (*pipeline.AcquisitionContext, []logging.CapturedRecord, error) {
	t.Helper()
	ring := logging.CaptureRing(t, "debug")
	workspace := scratchfiles.New()
	steps := coreStepsOver(pipeline.NewSourceRegistry(source), &objectStore{objects: map[core.AudioRef]string{}}, workspace)
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{
		ID: ids.TrackIdFromUUID(idstest.Named("track-1")), UserID: ids.NewUserId(idstest.Named("u1")), Title: "Finesse", Artist: "Bruno Mars", Album: "24K Magic", CatalogDuration: music.KnownTrackLength(191),
	}}

	err := pipeline.RunPipeline(t.Context(), steps, ac)

	pipeline.CleanupTemp(t.Context(), workspace, ac)
	return ac, recordsNamed(ring, "acquisition.judge_shadow"), err
}

func TestRunPipeline_ShadowJudgesTheKeptCandidateOnce(t *testing.T) {
	_, lines, err := shadowedRun(t, finesseSource{candidates: []core.AudioCandidate{finesseOn(finesseAlbumURL, "24K Magic")}})
	if err != nil {
		t.Fatalf("RunPipeline: %v", err)
	}
	if len(lines) != 1 {
		t.Fatalf("shadow lines = %d, want 1", len(lines))
	}
	attrs := lines[0].Attrs
	if attrs["pipeline_url"] != finesseAlbumURL || attrs["judge_url"] != finesseAlbumURL || attrs["verdict"] != "agree" {
		t.Fatalf("shadow line = %v, want the kept candidate judged and agreed", attrs)
	}
}

func TestRunPipeline_ShadowLogsDisagreementWithoutChangingThePick(t *testing.T) {
	source := finesseSource{
		candidates: []core.AudioCandidate{finesseOn(finesseAlbumURL, "24K Magic"), downloadtest.Candidate(
			finesseUploadURL,
			downloadtest.WithTitle("Bruno Mars - Finesse (Official Audio)"),
			downloadtest.WithChannel("Bruno Mars - Topic"),
			downloadtest.WithDuration(192),
			downloadtest.WithCategories([]string{"Music"}),
		)},
		broken: finesseAlbumURL,
	}

	ac, lines, err := shadowedRun(t, source)
	if err != nil {
		t.Fatalf("RunPipeline: %v", err)
	}
	if ac.Selected == nil || ac.Selected.URL != finesseUploadURL {
		t.Fatalf("Selected = %+v, want the candidate that could be fetched", ac.Selected)
	}
	if len(lines) != 1 {
		t.Fatalf("shadow lines = %d, want 1", len(lines))
	}
	attrs := lines[0].Attrs
	if attrs["verdict"] != "disagree" || attrs["judge_url"] != finesseAlbumURL || attrs["pipeline_url"] != finesseUploadURL {
		t.Fatalf("shadow line = %v, want the judge on the album track and the pipeline on the upload", attrs)
	}
}

func TestRunPipeline_ShadowLogsAFailedPipeline(t *testing.T) {
	source := finesseSource{candidates: []core.AudioCandidate{finesseOn(finesseAlbumURL, "24K Magic")}, broken: finesseAlbumURL}

	_, lines, err := shadowedRun(t, source)

	if err == nil {
		t.Fatal("RunPipeline: want the download error")
	}
	if len(lines) != 1 {
		t.Fatalf("shadow lines = %d, want 1", len(lines))
	}
	if attrs := lines[0].Attrs; attrs["verdict"] != "pipeline_failed" || attrs["pipeline_url"] != "" {
		t.Fatalf("shadow line = %v, want pipeline_failed with no kept url", attrs)
	}
}

func TestSearch_AReplaceExcludesAVideoUnderItsOtherURLSpelling(t *testing.T) {
	excluded := sourcekey.Of("https://music.youtube.com/watch?v=dQw4w9WgXcQ")
	tests := []struct {
		name      string
		url       string
		wantFound bool
	}{
		{"the same video under another spelling", "https://www.youtube.com/watch?v=dQw4w9WgXcQ", false},
		{"a different video", "https://www.youtube.com/watch?v=aaaaaaaaaaa", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := &searchSource{name: "ytdlp", found: []core.AudioCandidate{downloadtest.Candidate(tt.url)}}
			ac := &pipeline.AcquisitionContext{Replace: pipeline.ReplaceState{ExcludeKeys: []core.SourceKey{excluded}}}

			_ = runPipeline(t.Context(), pipeline.NewSourceRegistry(source), ac)

			if got := len(ac.Candidates) == 1; got != tt.wantFound {
				t.Errorf("candidates = %v, want kept = %v", ac.Candidates, tt.wantFound)
			}
		})
	}
}

type panicOnShadowHandler struct {
	slog.Handler
}

func (h panicOnShadowHandler) Handle(ctx context.Context, r slog.Record) error {
	if r.Message == "acquisition.judge_shadow" {
		panic("shadow log blew up")
	}
	if err := h.Handler.Handle(ctx, r); err != nil {
		return fmt.Errorf("handle the log record: %w", err)
	}
	return nil
}

func TestRunPipeline_APanicInsideTheShadowJudgeIsLoggedAndTheRunStillSucceeds(t *testing.T) {
	var logs bytes.Buffer
	logging.UseHandler(t, panicOnShadowHandler{slog.NewTextHandler(&logs, nil)})
	workspace := scratchfiles.New()
	source := finesseSource{candidates: []core.AudioCandidate{finesseOn(finesseAlbumURL, "24K Magic")}}
	steps := coreStepsOver(pipeline.NewSourceRegistry(source), &objectStore{objects: map[core.AudioRef]string{}}, workspace)
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{
		ID: ids.TrackIdFromUUID(idstest.Named("track-1")), UserID: ids.NewUserId(idstest.Named("u1")), Title: "Finesse", Artist: "Bruno Mars", Album: "24K Magic", CatalogDuration: music.KnownTrackLength(191),
	}}

	err := pipeline.RunPipeline(t.Context(), steps, ac)

	pipeline.CleanupTemp(t.Context(), workspace, ac)
	if err != nil {
		t.Fatalf("RunPipeline: %v, want the shadow judge's panic contained", err)
	}
	for _, want := range []string{"acquisition.judge_shadow_panic", "track_id=" + idstest.Named("track-1").String(), `panic="shadow log blew up"`} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log = %q, want %s", logs.String(), want)
		}
	}
}

func withSpareCapacity[T any](values ...T) []T {
	out := make([]T, len(values), len(values)+4)
	copy(out, values)
	return out
}

func TestAcquisitionContext_ASnapshotSharesNoSliceOrPointerWithTheOriginal(t *testing.T) {
	delta := 1.5
	original := &pipeline.AcquisitionContext{
		Track:           pipeline.TrackRef{CatalogSources: withSpareCapacity(core.CatalogSource{ExternalID: "catalog"})},
		Identity:        core.ResolvedRecording{MBIDs: withSpareCapacity[core.MBID]("mb-1", "mb-2"), Sources: withSpareCapacity(core.ProviderRef{ExternalID: "ref"})},
		Candidates:      withSpareCapacity(downloadtest.Candidate("https://example.test/a")),
		Ranked:          withSpareCapacity(downloadtest.Candidate("https://example.test/b")),
		Selected:        downloadtest.CandidatePtr("https://example.test/c"),
		Attempted:       withSpareCapacity(pipeline.AttemptedCandidate{URL: "https://example.test/d", Window: 1}),
		Evidence:        core.AcquisitionEvidence{Qualifiers: withSpareCapacity("live"), DurationDeltaSeconds: &delta},
		Rejections:      withSpareCapacity(pipeline.RejectionEntry{URL: "https://example.test/e"}),
		Replace:         pipeline.ReplaceState{ExcludeKeys: withSpareCapacity[core.SourceKey]("key-1")},
		PriorRejections: withSpareCapacity(core.PriorRejection{SourceKey: "prior"}),
		Relabel:         &core.TrackLabel{Title: "relabel"},
	}

	pass := original.Snapshot()
	pass.Track.CatalogSources[0].ExternalID = "changed"
	pass.Track.CatalogSources = append(pass.Track.CatalogSources, core.CatalogSource{})
	pass.Identity.MBIDs[0] = "changed"
	pass.Identity.MBIDs = append(pass.Identity.MBIDs, "extra")
	pass.Identity.Sources[0].ExternalID = "changed"
	pass.Identity.Sources = append(pass.Identity.Sources, core.ProviderRef{})
	pass.Candidates[0].URL = "changed"
	pass.Candidates = append(pass.Candidates, downloadtest.Candidate("extra"))
	pass.Ranked[0].URL = "changed"
	pass.Selected.URL = "changed"
	pass.Attempted[0].Window = 99
	pass.Attempted = append(pass.Attempted, pipeline.AttemptedCandidate{URL: "extra"})
	pass.Evidence.Qualifiers[0] = "changed"
	pass.Evidence.Qualifiers = append(pass.Evidence.Qualifiers, "extra")
	*pass.Evidence.DurationDeltaSeconds = 99
	pass.Rejections[0].URL = "changed"
	pass.Rejections = append(pass.Rejections, pipeline.RejectionEntry{URL: "extra"})
	pass.Replace.ExcludeKeys[0] = "changed"
	pass.Replace.ExcludeKeys = append(pass.Replace.ExcludeKeys, "extra")
	pass.PriorRejections[0].SourceKey = "changed"
	pass.PriorRejections = append(pass.PriorRejections, core.PriorRejection{})
	pass.Relabel.Title = "changed"

	checks := map[string]bool{
		"Track.CatalogSources":          len(original.Track.CatalogSources) == 1 && original.Track.CatalogSources[0].ExternalID == "catalog",
		"Identity.MBIDs":                slices.Equal(original.Identity.MBIDs, []core.MBID{"mb-1", "mb-2"}),
		"Identity.Sources":              len(original.Identity.Sources) == 1 && original.Identity.Sources[0].ExternalID == "ref",
		"Candidates":                    len(original.Candidates) == 1 && original.Candidates[0].URL == "https://example.test/a",
		"Ranked":                        original.Ranked[0].URL == "https://example.test/b",
		"Selected":                      original.Selected.URL == "https://example.test/c",
		"Attempted":                     len(original.Attempted) == 1 && original.Attempted[0].Window == 1,
		"Evidence.Qualifiers":           slices.Equal(original.Evidence.Qualifiers, []string{"live"}),
		"Evidence.DurationDeltaSeconds": *original.Evidence.DurationDeltaSeconds == 1.5,
		"Rejections":                    len(original.Rejections) == 1 && original.Rejections[0].URL == "https://example.test/e",
		"Replace.ExcludeKeys":           slices.Equal(original.Replace.ExcludeKeys, []core.SourceKey{"key-1"}),
		"PriorRejections":               len(original.PriorRejections) == 1 && original.PriorRejections[0].SourceKey == "prior",
		"Relabel":                       original.Relabel.Title == "relabel",
	}
	for field, untouched := range checks {
		if !untouched {
			t.Errorf("%s was changed through the snapshot, want the original untouched", field)
		}
	}
}
