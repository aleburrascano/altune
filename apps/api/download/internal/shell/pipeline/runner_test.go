package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/matching"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/random"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const (
	freshURL                  = "https://www.youtube.com/watch?v=freshAAAAAA"
	currentURL                = "https://www.youtube.com/watch?v=currentAAAA"
	originalRef core.AudioRef = "u/the weeknd/after hours/blinding lights.mp3"
)

type audioStore struct {
	objects map[core.AudioRef]string
}

func (s *audioStore) Exists(_ context.Context, audioRef core.AudioRef) (bool, error) {
	_, ok := s.objects[audioRef]
	return ok, nil
}

func (s *audioStore) Store(_ context.Context, sourcePath string, audioRef core.AudioRef) error {
	data, err := readFixture(sourcePath)
	if err != nil {
		return err
	}
	s.objects[audioRef] = string(data)
	return nil
}

func (s *audioStore) Delete(_ context.Context, audioRef core.AudioRef) error {
	delete(s.objects, audioRef)
	return nil
}

type source struct {
	mu    sync.Mutex
	finds int
}

func (s *source) Name() core.SourceName { return "new-audio" }

func (s *source) Find(context.Context, core.FindRequest) ([]core.AudioCandidate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.finds++
	return []core.AudioCandidate{downloadtest.Candidate(
		freshURL,
		downloadtest.WithTitle("Blinding Lights"),
		downloadtest.WithChannel("The Weeknd - Topic"),
		downloadtest.WithCategories([]string{"Music"}),
	)}, nil
}

func (s *source) Fetch(_ context.Context, _ core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	path := filepath.Join(outDir, "audio.mp3")
	return core.FetchedAudio{Path: path}, writeFixture(path, []byte("new bytes"))
}

type publisher struct {
	mu        sync.Mutex
	published int
}

func (p *publisher) Publish(context.Context, ids.UserId, events.Payload) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.published++
}

type world struct {
	t        *testing.T
	tracks   *memory.Ledger
	audio    *audioStore
	source   *source
	upgrades *memory.UpgradeState
	userId   ids.UserId
	trackId  ids.TrackId
}

func seed(t *testing.T, stored core.Grade) *world {
	t.Helper()
	ref, sourceURL, isrc := originalRef, currentURL, core.ISRC("USUG11904206")
	track := memory.LedgerTrack{
		TrackSnapshot: core.TrackSnapshot{
			ID: ids.NewTrackId(), UserId: ids.NewUserId(ids.Real()),
			Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours",
			Status: core.TrackReady, Streamable: true, AudioRef: &ref, AudioSourceURL: &sourceURL, ISRC: &isrc,
			Evidence: downloadtest.StoredEvidence(core.AcquisitionEvidence{Grade: stored, PipelineGeneration: 1}),
		},
		Confidence: 0.5,
	}
	return &world{
		t:        t,
		tracks:   memory.NewLedger(track),
		audio:    &audioStore{objects: map[core.AudioRef]string{originalRef: "original bytes"}},
		source:   &source{},
		upgrades: memory.NewUpgradeState(downloadtest.FixedNow, track.ID),
		userId:   track.UserId,
		trackId:  track.ID,
	}
}

type unstreamableLedger struct {
	*memory.Ledger
}

func (l unstreamableLedger) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	track, err := l.Ledger.Get(ctx, id, userId)
	if track != nil {
		track.Streamable = false
	}
	return track, errtest.Surface(err)
}

func TestRunner_TrustsTheLedgersStreamableAndSkipsAFileItCallsUnplayable(t *testing.T) {
	w := seed(t, core.GradeB)
	replacer := &replaceGateRecorder{}
	runner := newRunner(t, pipeline.RunnerPorts{Ledger: unstreamableLedger{w.tracks}, Replacer: replacer, Store: w.upgrades}, pipeline.RunnerConfig{MaxTries: 3})

	if err := runner.ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}

	if len(replacer.gates) != 0 {
		t.Errorf("gates = %+v, want the file skipped because the ledger reports it unstreamable", replacer.gates)
	}
}

func (w *world) edit(change func(*memory.LedgerTrack)) {
	track, _ := w.tracks.Track(w.trackId)
	change(&track)
	w.tracks.Seed(track)
}

func (w *world) asUserUpload() {
	w.edit(func(track *memory.LedgerTrack) { track.AudioSourceURL = nil })
}

func (w *world) storedLengths(catalogSeconds, storedSeconds float64) {
	w.edit(func(track *memory.LedgerTrack) {
		track.CatalogDuration, track.StoredDuration = music.KnownTrackLength(catalogSeconds), music.KnownTrackLength(storedSeconds)
	})
}

func (w *world) runner(cfg pipeline.RunnerConfig) *pipeline.Runner {
	return w.runnerPublishingTo(cfg, events.NoopPublisher())
}

func (w *world) runnerPublishingTo(cfg pipeline.RunnerConfig, pub events.Publisher) *pipeline.Runner {
	return w.runnerChecking(cfg, pub, func(*pipeline.AcquireTrackAudioService) pipeline.InPlace { return pipeline.NoInPlaceCheck() })
}

func (w *world) runnerChecking(cfg pipeline.RunnerConfig, pub events.Publisher, inPlace func(*pipeline.AcquireTrackAudioService) pipeline.InPlace) *pipeline.Runner {
	stages := replaceNoStages(w.audio)
	stages.Events = pub
	svc := pipeline.MustNewAcquireTrackAudioService(pipeline.AcquireDeps{Ledger: w.tracks, Sources: pipeline.NewSourceRegistry(w.source), AudioStore: w.audio, Workspace: scratchfiles.New(), Verification: replaceNoVerification(), Stages: stages}, pipeline.DefaultAcquireSettings())
	runner, err := pipeline.NewRunner(pipeline.RunnerPorts{Ledger: w.tracks, Replacer: pipeline.NewReplaceService(svc), Store: w.upgrades, Evidence: evidence.NewCodec(), InPlace: inPlace(svc), Timeout: clock.NewTimeout}, cfg)
	if err != nil {
		w.t.Fatalf("NewUpgradeRunner: %v", err)
	}
	return runner
}

func newRunner(t testing.TB, wired pipeline.RunnerPorts, cfg pipeline.RunnerConfig) *pipeline.Runner {
	t.Helper()
	wired.Evidence, wired.InPlace, wired.Timeout = evidence.NewCodec(), pipeline.NoInPlaceCheck(), clock.NewTimeout
	runner, err := pipeline.NewRunner(wired, cfg)
	if err != nil {
		t.Fatalf("NewUpgradeRunner: %v", err)
	}
	return runner
}

func TestNewUpgradeRunner_RefusesEachMissingPort(t *testing.T) {
	w := seed(t, core.GradeB)
	cases := map[string]func(*pipeline.RunnerPorts){
		"ledger":         func(p *pipeline.RunnerPorts) { p.Ledger = nil },
		"replacer":       func(p *pipeline.RunnerPorts) { p.Replacer = nil },
		"store":          func(p *pipeline.RunnerPorts) { p.Store = nil },
		"evidence":       func(p *pipeline.RunnerPorts) { p.Evidence = nil },
		"in-place check": func(p *pipeline.RunnerPorts) { p.InPlace = pipeline.InPlace{} },
		"timeout clock":  func(p *pipeline.RunnerPorts) { p.Timeout = nil },
	}
	for name, remove := range cases {
		wired := pipeline.RunnerPorts{Ledger: w.tracks, Replacer: &replaceGateRecorder{}, Store: w.upgrades, Evidence: evidence.NewCodec(), InPlace: pipeline.NoInPlaceCheck(), Timeout: clock.NewTimeout}
		remove(&wired)
		runner, err := pipeline.NewRunner(wired, pipeline.RunnerConfig{})

		if !errors.Is(err, pipeline.ErrMissingRunnerPort) || !strings.Contains(err.Error(), name) || runner != nil {
			t.Errorf("%s: got (%v, %v), want a nil runner and ErrMissingRunnerPort naming it", name, runner, err)
		}
	}
}

type replaceAudioDeleter interface {
	Delete(ctx context.Context, audioRef core.AudioRef) error
}

func replaceNoStages(store replaceAudioDeleter) pipeline.StagePorts {
	return pipeline.StagePorts{
		SourceKeys:    sourcekey.Keyer{},
		Prober:        downloadtest.SilentAudioProber(),
		Tagger:        memory.NoopAudioTagger(),
		Rejections:    memory.NoopRejectionStore(),
		StoredAudio:   memory.NoopStoredAudioReader(),
		Orphans:       pipeline.MustDirectDeleteOrphans(store),
		Skips:         memory.NoopVerifySkipRecorder(),
		Evidence:      evidence.NewCodec(),
		Events:        events.NoopPublisher(),
		DownloadLimit: pipeline.Unlimited(),
		Observer:      pipeline.NoObserver(),
		Sleep:         downloadtest.InstantSleep,
		Timeout:       clock.NewTimeout,
		Now:           downloadtest.FixedNow,
		Unit:          random.Real,
	}
}

func replaceNoVerification() pipeline.VerificationPorts {
	return pipeline.VerificationPorts{
		Identifier:      memory.NoopAudioIdentifier(),
		RecordingLookup: memory.NoopRecordingLookup(),
		Rerecordings:    memory.NoopRerecordingFinder(),
		Previews:        memory.NoopPreviewMatcher(),
		Recordings:      memory.NoopRecordingResolver(),
	}
}

func (w *world) committed() memory.LedgerTrack {
	track, _ := w.tracks.Track(w.trackId)
	return track
}

func (w *world) committedGrade(t *testing.T) core.Grade {
	t.Helper()
	var stored struct {
		Grade core.Grade `json:"grade"`
	}
	if err := json.Unmarshal(w.committed().Evidence, &stored); err != nil {
		t.Fatalf("committed evidence: %v", err)
	}
	return stored.Grade
}

func TestRunner_ALowerGradeTrackGetsTheBetterFile(t *testing.T) {
	w := seed(t, core.GradeF)

	if err := w.runner(pipeline.RunnerConfig{MaxTries: 3}).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}

	row := w.committed()
	if row.AudioRef == nil || *row.AudioRef == originalRef || w.audio.objects[*row.AudioRef] != "new bytes" {
		t.Fatalf("audio_ref = %v, want a new ref serving the better file", row.AudioRef)
	}
	if _, stillThere := w.audio.objects[originalRef]; stillThere {
		t.Error("the superseded file must be deleted once the better one is committed")
	}
	if got := w.committedGrade(t); !got.Beats(core.GradeF) {
		t.Errorf("stored grade = %q, want the new file's grade above F", got)
	}
	if len(w.upgrades.Attempts()) != 0 || len(w.upgrades.GaveUp()) != 0 {
		t.Errorf("a successful swap recorded attempts %v / give-ups %v, want none", w.upgrades.Attempts(), w.upgrades.GaveUp())
	}
}

func TestRunner_AnEqualGradeKeepsTheOldFileAndRejectsTheTriedSource(t *testing.T) {
	w := seed(t, core.GradeD)

	if err := w.runner(pipeline.RunnerConfig{MaxTries: 3}).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); !errors.Is(err, pipeline.ErrKept) {
		t.Fatalf("ExecuteUpgrade: %v, want a kept file to be a settled job", err)
	}

	if row := w.committed(); row.AudioRef == nil || *row.AudioRef != originalRef {
		t.Errorf("audio_ref = %v, want the old ref %q kept", row.AudioRef, originalRef)
	}
	if len(w.audio.objects) != 1 || w.audio.objects[originalRef] != "original bytes" {
		t.Errorf("objects = %v, want only the untouched original: the new file is discarded", w.audio.objects)
	}
	want := []core.UpgradeAttempt{{RejectedSourceKey: "youtube:freshAAAAAA", CountsAsTry: true, Outcome: "kept_current"}}
	if fmt.Sprint(w.upgrades.Attempts()) != fmt.Sprint(want) {
		t.Errorf("attempts = %v, want %v: the tried source joins the rejected keys", w.upgrades.Attempts(), want)
	}
}

func TestRunner_ALowerGradeKeepsTheOldFile(t *testing.T) {
	w := seed(t, core.GradeB)

	if err := w.runner(pipeline.RunnerConfig{MaxTries: 3}).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); !errors.Is(err, pipeline.ErrKept) {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}

	if row := w.committed(); row.AudioRef == nil || *row.AudioRef != originalRef || len(w.audio.objects) != 1 {
		t.Errorf("audio_ref = %v, objects = %v, want the old file alone", row.AudioRef, w.audio.objects)
	}
	if got := w.committedGrade(t); got != core.GradeB {
		t.Errorf("stored grade = %q, want B untouched", got)
	}
}

func TestRunner_AUserUploadIsNeverReplaced(t *testing.T) {
	w := seed(t, core.GradeF)
	w.asUserUpload()

	if err := w.runner(pipeline.RunnerConfig{MaxTries: 3}).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}

	if w.source.finds != 0 {
		t.Errorf("sources searched %d times, want 0 for a track the user uploaded", w.source.finds)
	}
	if row := w.committed(); row.AudioRef == nil || *row.AudioRef != originalRef || len(w.audio.objects) != 1 {
		t.Errorf("audio_ref = %v, objects = %v, want the user's file untouched", row.AudioRef, w.audio.objects)
	}
}

func TestRunner_ATrackThatIsGoneOrNotTheCallersEndsAsALostLease(t *testing.T) {
	cases := map[string]func(w *world) (ids.UserId, ids.TrackId){
		"an unknown track":     func(w *world) (ids.UserId, ids.TrackId) { return w.userId, ids.NewTrackId() },
		"another user's track": func(w *world) (ids.UserId, ids.TrackId) { return ids.NewUserId(ids.Real()), w.trackId },
	}
	for name, pick := range cases {
		t.Run(name, func(t *testing.T) {
			w := seed(t, core.GradeF)
			userId, trackId := pick(w)

			if err := w.runner(pipeline.RunnerConfig{MaxTries: 3}).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); !errors.Is(err, core.ErrLeaseLost) {
				t.Fatalf("ExecuteUpgrade = %v, want ErrLeaseLost: the claim went with the track", err)
			}

			if w.source.finds != 0 || len(w.upgrades.Attempts()) != 0 || len(w.upgrades.GaveUp()) != 0 {
				t.Errorf("finds = %d, attempts = %v, give-ups = %v, want nothing done", w.source.finds, w.upgrades.Attempts(), w.upgrades.GaveUp())
			}
			if row := w.committed(); row.AudioRef == nil || *row.AudioRef != originalRef {
				t.Errorf("audio_ref = %v, want the seeded track untouched", row.AudioRef)
			}
		})
	}
}

func TestRunner_AGradeATrackIsLeftAlone(t *testing.T) {
	w := seed(t, core.GradeA)

	if err := w.runner(pipeline.RunnerConfig{MaxTries: 3}).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}

	if w.source.finds != 0 {
		t.Errorf("sources searched %d times, want 0: nothing grades above A", w.source.finds)
	}
}

func TestRunner_GivesUpAfterTheMaximumTriesWithNothingBetter(t *testing.T) {
	w := seed(t, core.GradeD)
	runner := w.runner(pipeline.RunnerConfig{MaxTries: 3})

	for try := 1; try <= 3; try++ {
		if err := runner.ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); !errors.Is(err, pipeline.ErrKept) {
			t.Fatalf("ExecuteUpgrade try %d: %v", try, err)
		}
		if try < 3 && len(w.upgrades.GaveUp()) != 0 {
			t.Fatalf("gave up after %d tries, want to keep trying until 3", try)
		}
	}

	if len(w.upgrades.GaveUp()) != 1 || w.upgrades.GaveUp()[0] != "no source graded above D after 3 tries" {
		t.Errorf("give-ups = %q, want one with the written reason", w.upgrades.GaveUp())
	}
	if row := w.committed(); *row.AudioRef != originalRef {
		t.Errorf("audio_ref = %v, want the old file kept to the end", row.AudioRef)
	}
}

func TestRunner_ASwapThatFailsToCommitKeepsTheOldFileAndCountsNoTry(t *testing.T) {
	w := seed(t, core.GradeF)
	w.tracks.FailWrites(errors.New("transient db error"))

	err := w.runner(pipeline.RunnerConfig{MaxTries: 1}).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})

	if err == nil {
		t.Fatal("ExecuteUpgrade = nil, want the failed commit reported")
	}
	if w.audio.objects[originalRef] != "original bytes" || len(w.audio.objects) != 1 {
		t.Errorf("objects = %v, want the original untouched and the staged file rolled back", w.audio.objects)
	}
	if row := w.committed(); row.Status != core.TrackReady || *row.AudioRef != originalRef {
		t.Errorf("track = %v %v, want it ready on the original ref", row.Status, row.AudioRef)
	}
	if len(w.upgrades.GaveUp()) != 0 || fmt.Sprint(w.upgrades.Attempts()) != fmt.Sprint([]core.UpgradeAttempt{{Outcome: "failed"}}) {
		t.Errorf("attempts = %v, give-ups = %v, want an infrastructure failure to count for nothing", w.upgrades.Attempts(), w.upgrades.GaveUp())
	}
}

func TestRunner_PublishesNothingToTheUser(t *testing.T) {
	w := seed(t, core.GradeF)
	pub := &publisher{}

	if err := w.runnerPublishingTo(pipeline.RunnerConfig{MaxTries: 3}, pub).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}

	if pub.published != 0 {
		t.Errorf("published %d events, want a background upgrade to stay silent", pub.published)
	}
}

func TestReplace_IsNotHeldToTheRatchet(t *testing.T) {
	w := seed(t, core.GradeB)
	svc := pipeline.MustNewAcquireTrackAudioService(pipeline.AcquireDeps{Ledger: w.tracks, Sources: pipeline.NewSourceRegistry(w.source), AudioStore: w.audio, Workspace: scratchfiles.New(), Verification: replaceNoVerification(), Stages: replaceNoStages(w.audio)}, pipeline.DefaultAcquireSettings())

	if err := pipeline.NewReplaceService(svc).ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}

	if row := w.committed(); *row.AudioRef == originalRef {
		t.Error("a user-asked replace must not be held to the ratchet")
	}
}

type failingGiveUpStore struct {
	*memory.UpgradeState
	giveUpCalls int
}

func (f *failingGiveUpStore) GiveUp(context.Context, ids.TrackId, int, string) error {
	f.giveUpCalls++
	return errors.New("db down")
}

func TestRunner_AFailedGiveUpStillSettlesTheKeptFile(t *testing.T) {
	w := seed(t, core.GradeD)
	store := &failingGiveUpStore{UpgradeState: memory.NewUpgradeState(downloadtest.FixedNow, w.trackId)}
	svc := pipeline.MustNewAcquireTrackAudioService(pipeline.AcquireDeps{Ledger: w.tracks, Sources: pipeline.NewSourceRegistry(w.source), AudioStore: w.audio, Workspace: scratchfiles.New(), Verification: replaceNoVerification(), Stages: replaceNoStages(w.audio)}, pipeline.DefaultAcquireSettings())
	runner := newRunner(t, pipeline.RunnerPorts{Ledger: w.tracks, Replacer: pipeline.NewReplaceService(svc), Store: store}, pipeline.RunnerConfig{MaxTries: 1})

	err := runner.ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})

	if !errors.Is(err, pipeline.ErrKept) {
		t.Errorf("ExecuteUpgrade = %v, want the kept outcome even though the give-up could not be written", err)
	}
	if store.giveUpCalls != 1 {
		t.Errorf("GiveUp calls = %d, want 1", store.giveUpCalls)
	}
	if row := w.committed(); *row.AudioRef != originalRef {
		t.Errorf("audio_ref = %v, want the old file kept", row.AudioRef)
	}
}

type replaceGateRecorder struct {
	gates []matching.ReplacementGate
}

func (g *replaceGateRecorder) ReplaceGated(_ context.Context, job core.AcquisitionJob, _ *core.TrackSnapshot, gate matching.ReplacementGate) (pipeline.ReplaceAttempt, error) {
	g.gates = append(g.gates, gate)
	return pipeline.ReplaceAttempt{}, nil
}

func requireOneGateCarryingFormat18(t *testing.T, gates []matching.ReplacementGate) {
	t.Helper()
	if len(gates) != 1 || gates[0].Stored.ID != "18" {
		t.Errorf("gates = %+v, want one ReplaceGated carrying the stored format 18", gates)
	}
}

func judgedGradeAStoredAs(format core.SourceFormat) json.RawMessage {
	return downloadtest.StoredEvidenceWithProgress(
		core.AcquisitionEvidence{Grade: core.GradeA, SourceFormatID: format.ID, SourceKbps: format.Kbps},
		downloadtest.UpgradeProgress{InPlaceGeneration: core.PipelineGeneration})
}

func TestRunner_ALowBitrateFileAtAIsNotSettled(t *testing.T) {
	cases := []struct {
		name    string
		stored  core.SourceFormat
		reached bool
	}{
		{"a muxed format 18 file", core.SourceFormat{ID: "18", Kbps: 96}, true},
		{"an audio-only file above the floor", core.SourceFormat{ID: "140", Kbps: 130}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := seed(t, core.GradeA)
			w.storedEvidence(judgedGradeAStoredAs(tc.stored))
			replacer := &replaceGateRecorder{}
			runner := newRunner(t, pipeline.RunnerPorts{Ledger: w.tracks, Replacer: replacer, Store: w.upgrades}, pipeline.RunnerConfig{MaxTries: 3, LowBitrateFloorKbps: 112})

			if err := runner.ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil {
				t.Fatalf("ExecuteUpgrade: %v", err)
			}

			if tc.reached {
				requireOneGateCarryingFormat18(t, replacer.gates)
				return
			}
			if len(replacer.gates) != 0 {
				t.Errorf("gates = %+v, want the file skipped", replacer.gates)
			}
		})
	}
}

func TestRunner_TheGateCarriesTheCatalogAndStoredLengths(t *testing.T) {
	w := seed(t, core.GradeB)
	w.storedLengths(285, 231)
	replacer := &replaceGateRecorder{}
	runner := newRunner(t, pipeline.RunnerPorts{Ledger: w.tracks, Replacer: replacer, Store: w.upgrades}, pipeline.RunnerConfig{MaxTries: 3})

	if err := runner.ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}

	if len(replacer.gates) != 1 || replacer.gates[0].CatalogLength.Seconds() != 285 || replacer.gates[0].StoredLength.Seconds() != 231 {
		t.Errorf("gates = %+v, want one carrying catalog 285 s and stored 231 s", replacer.gates)
	}
}

func TestRunner_ALowBitrateGateAlsoCarriesTheCatalogAndStoredLengths(t *testing.T) {
	w := seed(t, core.GradeA)
	w.storedEvidence(judgedGradeAStoredAs(core.SourceFormat{ID: "18", Kbps: 96}))
	w.storedLengths(195, 292)
	replacer := &replaceGateRecorder{}
	runner := newRunner(t, pipeline.RunnerPorts{Ledger: w.tracks, Replacer: replacer, Store: w.upgrades}, pipeline.RunnerConfig{MaxTries: 3, LowBitrateFloorKbps: 112})

	if err := runner.ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}

	if len(replacer.gates) != 1 {
		t.Fatalf("gates = %+v, want one", replacer.gates)
	}
	g := replacer.gates[0]
	if g.Stored.ID != "18" || g.FloorKbps != 112 || g.CatalogLength.Seconds() != 195 || g.StoredLength.Seconds() != 292 {
		t.Errorf("gate = %+v, want stored format 18, floor 112, catalog 195 s and stored 292 s", g)
	}
}

func TestRunner_ATrackWithNoKnownLengthsGetsAGateWithTheLengthRescueOff(t *testing.T) {
	w := seed(t, core.GradeB)
	replacer := &replaceGateRecorder{}
	runner := newRunner(t, pipeline.RunnerPorts{Ledger: w.tracks, Replacer: replacer, Store: w.upgrades}, pipeline.RunnerConfig{MaxTries: 3})

	if err := runner.ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId}); err != nil {
		t.Fatalf("ExecuteUpgrade: %v", err)
	}

	if len(replacer.gates) != 1 || replacer.gates[0].CatalogLength.Known() || replacer.gates[0].StoredLength.Known() {
		t.Errorf("gates = %+v, want one with catalog and stored lengths 0", replacer.gates)
	}
}

func TestRunner_ATrackDeletedBeforeItsAttemptIsNotedEndsAsALostLease(t *testing.T) {
	logs := logging.CaptureText(t, slog.LevelInfo)
	w := seed(t, core.GradeD)
	w.upgrades.DeleteTrack(w.trackId)

	err := w.runner(pipeline.RunnerConfig{MaxTries: 1}).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})

	if !errors.Is(err, core.ErrLeaseLost) || errors.Is(err, pipeline.ErrKept) || len(w.upgrades.GaveUp()) != 0 {
		t.Errorf("ExecuteUpgrade = %v with give-ups %v, want ErrLeaseLost and no give-up", err, w.upgrades.GaveUp())
	}
	wantTrackMissingAtInfo(t, logs.String(), w.trackId)
}

func TestRunner_AnUpgradeOfATrackDeletedBeforeTheRunReadsItIsNotedAtInfo(t *testing.T) {
	logs := logging.CaptureText(t, slog.LevelInfo)
	w := seed(t, core.GradeD)
	w.tracks.DeleteTrack(w.trackId)

	err := w.runner(pipeline.RunnerConfig{MaxTries: 1}).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})

	if !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("ExecuteUpgrade = %v, want ErrLeaseLost", err)
	}
	if logged := logs.String(); strings.Contains(logged, "level=WARN") || !strings.Contains(logged, "level=INFO msg=acquisition.upgrade_track_not_found track_id="+w.trackId.String()) {
		t.Errorf("logged %q, want the missing track at info: the job's end warns once for it", logged)
	}
}

func TestRunner_ARunWithNoBetterSourceIsKeptUnlessItsTrackWasDeleted(t *testing.T) {
	cases := map[string]struct {
		deleted bool
		want    error
		notWant error
	}{
		"the track still exists":            {false, pipeline.ErrKept, core.ErrLeaseLost},
		"the track was deleted mid-upgrade": {true, core.ErrLeaseLost, pipeline.ErrKept},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			logs := logging.CaptureText(t, slog.LevelInfo)
			w, published := seed(t, core.GradeD), &publisher{}
			stages := replaceNoStages(w.audio)
			stages.Events = published
			nothingFound := &searchSource{name: "quiet", onFind: func() {
				if tc.deleted {
					w.tracks.DeleteTrack(w.trackId)
					w.upgrades.DeleteTrack(w.trackId)
				}
			}}
			svc := pipeline.MustNewAcquireTrackAudioService(pipeline.AcquireDeps{Ledger: w.tracks, Sources: pipeline.NewSourceRegistry(nothingFound), AudioStore: w.audio, Workspace: scratchfiles.New(), Verification: replaceNoVerification(), Stages: stages}, pipeline.DefaultAcquireSettings())

			err := newRunner(t, pipeline.RunnerPorts{Ledger: w.tracks, Replacer: pipeline.NewReplaceService(svc), Store: w.upgrades}, pipeline.RunnerConfig{MaxTries: 3}).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})

			if !errors.Is(err, tc.want) || errors.Is(err, tc.notWant) {
				t.Errorf("ExecuteUpgrade = %v, want %v and not %v", err, tc.want, tc.notWant)
			}
			if published.published != 0 {
				t.Errorf("published %d events, want none", published.published)
			}
			if tc.deleted {
				wantTrackMissingAtInfo(t, logs.String(), w.trackId)
			}
		})
	}
}

func errorsBesidesTheStep(logged string) string {
	var found strings.Builder
	for line := range strings.Lines(logged) {
		if strings.Contains(line, "level=ERROR") && !strings.Contains(line, `msg="pipeline step failed"`) {
			found.WriteString(line)
		}
	}
	return found.String()
}

func wantTrackMissingAtInfo(t *testing.T, logged string, trackID ids.TrackId) {
	t.Helper()
	if errorsBesidesTheStep(logged) != "" || !strings.Contains(logged, "level=INFO msg=acquisition.track_missing track_id="+trackID.String()) {
		t.Errorf("logged %q, want the missing track at info and no error", logged)
	}
}

func TestRunner_AReplacedTrackDeletedAtTheCommitEndsAsALostLease(t *testing.T) {
	logs := logging.CaptureText(t, slog.LevelInfo)
	w, published := seed(t, core.GradeF), &publisher{}
	w.upgrades.DeleteTrack(w.trackId)
	stages := replaceNoStages(w.audio)
	stages.Events = published
	ledger := deletedTrackLedger{w.tracks}
	svc := pipeline.MustNewAcquireTrackAudioService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(w.source), AudioStore: w.audio, Workspace: scratchfiles.New(), Verification: replaceNoVerification(), Stages: stages}, pipeline.DefaultAcquireSettings())

	err := newRunner(t, pipeline.RunnerPorts{Ledger: ledger, Replacer: pipeline.NewReplaceService(svc), Store: w.upgrades}, pipeline.RunnerConfig{MaxTries: 3}).ExecuteUpgrade(t.Context(), core.AcquisitionJob{UserID: w.userId, TrackID: w.trackId})

	if !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("ExecuteUpgrade = %v, want ErrLeaseLost: the claim went with the track", err)
	}
	if published.published != 0 {
		t.Errorf("published %d events, want no replace failure for a deleted track", published.published)
	}
	wantTrackMissingAtInfo(t, logs.String(), w.trackId)
}
