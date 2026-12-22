package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type ledgerTrack = memory.LedgerTrack

func failureCodeOf(err error) music.FailureCode {
	return music.FailureCode(pipeline.FailureCodeOf(err))
}

type stubResolver struct {
	identity core.ResolvedRecording
	err      error
	queries  []music.RecordingIdentity
}

func (r *stubResolver) Resolve(_ context.Context, q music.RecordingIdentity) (core.ResolvedRecording, error) {
	r.queries = append(r.queries, q)
	return r.identity, r.err
}

type bytesAudioStore struct {
	objects   map[core.AudioRef]string
	deleteErr error
}

func (s *bytesAudioStore) Exists(_ context.Context, audioRef core.AudioRef) (bool, error) {
	_, ok := s.objects[audioRef]
	return ok, nil
}

func (s *bytesAudioStore) Store(_ context.Context, sourcePath string, audioRef core.AudioRef) error {
	data, err := readFixture(sourcePath)
	if err != nil {
		return err
	}
	s.objects[audioRef] = string(data)
	return nil
}

func (s *bytesAudioStore) Delete(_ context.Context, audioRef core.AudioRef) error {
	if s.deleteErr != nil {
		return s.deleteErr
	}
	delete(s.objects, audioRef)
	return nil
}

func trackRefOf(track ledgerTrack) pipeline.TrackRef {
	return pipeline.TrackRef{
		ID:     track.ID,
		UserID: track.UserId,
		Title:  track.Title,
		Artist: track.Artist,
		Album:  track.Album,
	}
}

func seedReadyTrackWith(t *testing.T) (*memory.Ledger, *bytesAudioStore, ids.UserId, ids.TrackId, core.AudioRef) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
	originalRef := pipeline.BuildAudioRef(trackRefOf(track), "audio.mp3")
	downloadtest.MakeReady(&track, originalRef)
	useSource(&track, "https://www.youtube.com/watch?v=currentAAAA")

	ledger := memory.NewLedger(track)
	store := &bytesAudioStore{objects: map[core.AudioRef]string{originalRef: "original bytes"}}
	return ledger, store, userId, track.ID, originalRef
}

func seedTrackInRepo(ledger *memory.Ledger, userId ids.UserId, settle func(*ledgerTrack)) ledgerTrack {
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	if settle != nil {
		settle(&track)
	}
	ledger.Seed(track)
	return track
}

func storedTrack(t *testing.T, ledger *memory.Ledger, track ledgerTrack) ledgerTrack {
	t.Helper()
	return downloadtest.CommittedTrack(t, ledger, track.ID)
}

const (
	prodOverRejectedUpload = "https://www.youtube.com/watch?v=FjkkqbEbFOY"
	prodOverCurrentSource  = "https://music.youtube.com/watch?v=NxTPVbk-FZQ"
)

func prodOverTrack(ledger *memory.Ledger, userId ids.UserId, settle func(*ledgerTrack)) ledgerTrack {
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Over", Artist: "LUCKI", Album: "Watch My Back"})
	settle(&track)
	track.RejectedSourceKeys = []core.SourceKey{"youtube:FjkkqbEbFOY"}
	ledger.Seed(track)
	return track
}

func prodOverCandidates() []core.AudioCandidate {
	return []core.AudioCandidate{
		downloadtest.Candidate(
			prodOverRejectedUpload,
			downloadtest.WithTitle("Lucki Ecks -  Over"),
			downloadtest.WithChannel("DatPiff"),
			downloadtest.WithDuration(138),
			downloadtest.WithKind(core.KindUpload),
			downloadtest.WithSource("fake"),
		),
		downloadtest.Candidate(
			prodOverCurrentSource,
			downloadtest.WithTitle("Over"),
			downloadtest.WithChannel("LUCKI"),
			downloadtest.WithDuration(136),
			downloadtest.WithSource("fake"),
		),
	}
}

type stalledSource struct{}

func (stalledSource) Name() core.SourceName { return "stalled" }

func (stalledSource) Find(ctx context.Context, _ core.FindRequest) ([]core.AudioCandidate, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func (stalledSource) Fetch(ctx context.Context, _ core.AudioCandidate, _ string) (core.FetchedAudio, error) {
	<-ctx.Done()
	return core.FetchedAudio{}, ctx.Err()
}

type completionRecordingLedger struct {
	ports.LibraryTracks
	completed []core.Completion
}

func (l *completionRecordingLedger) Complete(ctx context.Context, claim core.TrackClaim, c core.Completion) error {
	l.completed = append(l.completed, c)
	return l.LibraryTracks.Complete(ctx, claim, c)
}

const (
	recklessMBID        = "7933a65c-2c66-4ec1-9880-e46b5d2f05de"
	classicVersionURL   = "https://music.youtube.com/watch?v=Ml2N72dMv_8"
	recklessReuploadURL = "https://www.youtube.com/watch?v=reuploadIOL"
	recklessTopicURL    = "https://www.youtube.com/watch?v=recklessIOL"
)

func goldenRerecording() core.TrackLabel {
	return core.TrackLabel{
		MBID:     "25d68187-ee71-4f06-9e58-0b49d66bf8a8",
		Title:    "It’s Only Love (classic version)",
		Album:    "It’s Only Love",
		Year:     2025,
		ISRC:     "IETLH2500023",
		Duration: music.KnownTrackLength(194),
	}
}

type stubRerecordingFinder struct {
	label   core.TrackLabel
	found   bool
	err     error
	queries []core.RerecordingQuery
}

func (f *stubRerecordingFinder) FindRerecording(_ context.Context, q core.RerecordingQuery) (core.TrackLabel, bool, error) {
	f.queries = append(f.queries, q)
	return f.label, f.found, f.err
}

func findsGoldenRerecording() *stubRerecordingFinder {
	return &stubRerecordingFinder{label: goldenRerecording(), found: true}
}

type pinnedRecordingResolver struct{}

func (pinnedRecordingResolver) Resolve(_ context.Context, q music.RecordingIdentity) (core.ResolvedRecording, error) {
	return core.ResolvedRecording{MBID: core.MBID(q.RecordingMBID), MBIDs: []core.MBID{core.MBID(q.RecordingMBID)}}, nil
}

type itsOnlyLoveSources struct {
	originalOnTopic    bool
	originalOutage     bool
	rerecordingBroken  bool
	originalFetchFails bool
	requests           []core.FindRequest
}

func (*itsOnlyLoveSources) Name() core.SourceName { return "its-only-love" }

func (s *itsOnlyLoveSources) Find(_ context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	s.requests = append(s.requests, req)
	switch {
	case req.Title == goldenRerecording().Title:
		return []core.AudioCandidate{downloadtest.Candidate(
			classicVersionURL,
			downloadtest.WithTitle(req.Title),
			downloadtest.WithChannel("Bryan Adams - Topic"),
			downloadtest.WithCategories([]string{"Music"}),
			downloadtest.WithDuration(194),
		)}, nil
	case s.originalOutage:
		return nil, &core.SourceUnavailableError{Source: "its-only-love", Err: errors.New("http error 503")}
	case s.originalOnTopic:
		return []core.AudioCandidate{downloadtest.Candidate(
			recklessTopicURL,
			downloadtest.WithTitle("It's Only Love"),
			downloadtest.WithChannel("Bryan Adams - Topic"),
			downloadtest.WithCategories([]string{"Music"}),
			downloadtest.WithDuration(195),
		)}, nil
	default:
		return []core.AudioCandidate{
			downloadtest.Candidate(
				recklessReuploadURL,
				downloadtest.WithTitle("It's Only Love"),
				downloadtest.WithChannel("chill uploads"),
				downloadtest.WithDuration(215),
			),
			downloadtest.Candidate(
				recklessDRMURL,
				downloadtest.WithTitle("It's Only Love"),
				downloadtest.WithChannel("Bryan Adams - Topic"),
				downloadtest.WithCategories([]string{"Music"}),
				downloadtest.WithDuration(195),
				downloadtest.WithUnplayable(core.UnplayableDRM),
			),
		}, nil
	}
}

func (s *itsOnlyLoveSources) Fetch(_ context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	if c.URL == recklessTopicURL && s.originalFetchFails {
		return core.FetchedAudio{}, errors.New("fetch: http error 403")
	}
	if c.URL == classicVersionURL && s.rerecordingBroken {
		return core.FetchedAudio{}, errors.New("fetch: http error 403")
	}
	path := filepath.Join(outDir, "audio.m4a")
	fetched, err := fetchedFrom(path, writeFixture(path, []byte("audio of "+c.URL)))
	fetched.Format = core.SourceFormat{ID: "140", Codec: "mp4a.40.2", Kbps: 128}
	return fetched, err
}

type itsOnlyLoveTrack struct {
	book    *memory.Ledger
	store   *bytesAudioStore
	ledger  *completionRecordingLedger
	userId  ids.UserId
	trackId ids.TrackId
	ref     core.AudioRef
}

func seedItsOnlyLove(t *testing.T, storedSeconds float64, sources []core.CatalogSource) itsOnlyLoveTrack {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "It's Only Love", Artist: "Bryan Adams", Album: "Reckless"})
	isrc, mbid := core.ISRC("USAM18490008"), core.MBID(recklessMBID)
	track.ISRC = &isrc
	track.CatalogDuration = music.KnownTrackLength(195)
	track.CatalogMBID, track.CatalogSources = &mbid, sources
	store := &bytesAudioStore{objects: map[core.AudioRef]string{}}
	var ref core.AudioRef
	if storedSeconds > 0 {
		ref = pipeline.BuildAudioRef(trackRefOf(track), "audio.m4a")
		downloadtest.MakeReady(&track, ref)
		useSource(&track, "https://www.youtube.com/watch?v=storedIOLAA")
		track.StoredDuration = music.KnownTrackLength(storedSeconds)
		store.objects[ref] = "stored bytes"
	}
	ledger := memory.NewLedger(track)
	return itsOnlyLoveTrack{book: ledger, store: store, ledger: &completionRecordingLedger{LibraryTracks: ledger}, userId: userId, trackId: track.ID, ref: ref}
}

func (f itsOnlyLoveTrack) service(sources *itsOnlyLoveSources, finder ports.RerecordingFinder, extra ...any) *downloadtest.AcquisitionServices {
	return newTestAcquireService(pipeline.AcquireDeps{Ledger: f.ledger, Sources: pipeline.NewSourceRegistry(sources), AudioStore: f.store}, append([]any{
		withServiceResolver(pinnedRecordingResolver{}),
		withServiceIdentifier(&stubIdentifier{}),
		withServiceRerecordings(finder),
	}, extra...)...)
}

func (f itsOnlyLoveTrack) row() ledgerTrack {
	row, ok := f.book.Track(f.trackId)
	if !ok {
		panic("the golden track is missing from the ledger")
	}
	return row
}

const recklessDRMURL = "https://music.youtube.com/watch?v=drmCopyIOLx"

func (golden itsOnlyLoveTrack) requireKept(t *testing.T, finder *stubRerecordingFinder, run int) {
	t.Helper()
	row := golden.row()
	if row.Title != "It's Only Love" || row.Album != "Reckless" {
		t.Errorf("run %d: track = %q / %q, want the original's labels kept", run, row.Title, row.Album)
	}
	if row.ISRC == nil || *row.ISRC != "USAM18490008" || row.CatalogMBID == nil || *row.CatalogMBID != recklessMBID {
		t.Errorf("run %d: ISRC %v MBID %v, want the Reckless recording's", run, row.ISRC, row.CatalogMBID)
	}
	if row.AudioRef == nil || *row.AudioRef != golden.ref || golden.store.objects[golden.ref] != "stored bytes" {
		t.Errorf("run %d: audio_ref = %v, want the stored %q kept", run, row.AudioRef, golden.ref)
	}
	if len(finder.queries) != run || finder.queries[run-1].OriginalMBID != recklessMBID {
		t.Errorf("run %d: finder queries = %+v, want each run to ask for the Reckless recording", run, finder.queries)
	}
}

func fetchedFrom(path string, err error) (core.FetchedAudio, error) {
	return core.FetchedAudio{Path: path}, err
}

type portsOption func(*pipeline.StagePorts, *pipeline.VerificationPorts)

func newTestAcquireService(deps pipeline.AcquireDeps, opts ...any) *downloadtest.AcquisitionServices {
	deps.Stages = downloadtest.StagePorts()
	deps.Stages.Orphans = pipeline.MustDirectDeleteOrphans(deps.AudioStore)
	deps.Verification = downloadtest.VerificationPorts()
	if deps.Workspace == nil {
		deps.Workspace = osWorkspace{}
	}
	var tweaks []acquireTweak
	for _, opt := range opts {
		switch opt := opt.(type) {
		case portsOption:
			opt(&deps.Stages, &deps.Verification)
		case acquireTweak:
			tweaks = append(tweaks, opt)
		default:
			panic(fmt.Sprintf("newTestAcquireService: unsupported option %T", opt))
		}
	}
	return mustAcquisitionServices(deps, tweaks...)
}

func mustAcquisitionServices(deps pipeline.AcquireDeps, opts ...acquireTweak) *downloadtest.AcquisitionServices {
	return downloadtest.NewAcquisitionServices(deps, tweakedAcquireSettings(opts))
}

type acquireTweak func(*pipeline.AcquireSettings)

func tweakedAcquireSettings(tweaks []acquireTweak) pipeline.AcquireSettings {
	settings := pipeline.DefaultAcquireSettings()
	for _, tweak := range tweaks {
		tweak(&settings)
	}
	return settings
}

func withTestSupersededGrace(d time.Duration) acquireTweak {
	return func(s *pipeline.AcquireSettings) { s.SupersededAudioGrace = d }
}

func withServiceTimeout(timeout clock.TimeoutFunc) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { stages.Timeout = timeout }
}

func withServiceEvents(pub events.Publisher) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { stages.Events = pub }
}

func withServiceResolver(r ports.RecordingResolver) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { wiring.Recordings = r }
}

func withServiceRejections(r ports.RejectionStore) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { stages.Rejections = r }
}

func withServiceIdentifier(i ports.AudioIdentifier) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { wiring.Identifier = i }
}

func withServiceRerecordings(f ports.RerecordingFinder) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { wiring.Rerecordings = f }
}

type stepPortsOption func(*pipeline.DownloadStepDeps)

type fetcherPort interface {
	Fetch(ctx context.Context, candidate core.AudioCandidate, outDir string) (core.FetchedAudio, error)
}

func newTestDownloadStep(fetcher fetcherPort, opts ...any) *pipeline.DownloadStep {
	wired := pipeline.DownloadStepDeps{Fetcher: previewingOrPlain(fetcher), Workspace: osWorkspace{}}
	var tweaks []downloadTweak
	for _, opt := range opts {
		switch opt := opt.(type) {
		case stepPortsOption:
			opt(&wired)
		case downloadTweak:
			tweaks = append(tweaks, opt)
		default:
			panic(fmt.Sprintf("newTestDownloadStep: unsupported option %T", opt))
		}
	}
	return mustNewDownloadStep(wired, tweaks...)
}

func withTestProber(p ports.AudioProber) stepPortsOption {
	return func(w *pipeline.DownloadStepDeps) { w.Prober = p }
}

func withTestIdentifier(i ports.AudioIdentifier) stepPortsOption {
	return func(w *pipeline.DownloadStepDeps) { w.Identifier = i }
}

type creationRecordingWorkspace struct {
	inner ports.ScratchFolder

	mu       sync.Mutex
	patterns []string
	created  []string
	removed  []string
}

func newCreationRecordingWorkspace() *creationRecordingWorkspace {
	return &creationRecordingWorkspace{inner: osWorkspace{}}
}

func (r *creationRecordingWorkspace) Create(pattern string) (string, error) {
	dir, err := r.inner.Create(pattern)
	if err == nil {
		r.mu.Lock()
		r.patterns = append(r.patterns, pattern)
		r.created = append(r.created, dir)
		r.mu.Unlock()
	}
	return dir, err
}

func (r *creationRecordingWorkspace) Remove(path string) error {
	r.mu.Lock()
	r.removed = append(r.removed, path)
	r.mu.Unlock()
	return r.inner.Remove(path)
}

func (r *creationRecordingWorkspace) SweepAbandoned(ctx context.Context, t time.Time) int {
	return r.inner.SweepAbandoned(ctx, t)
}

func (r *creationRecordingWorkspace) Size(path string) (int64, error) { return r.inner.Size(path) }

func (r *creationRecordingWorkspace) createdDirs() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.created...)
}

func (r *creationRecordingWorkspace) removedPaths() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.removed...)
}

func (r *creationRecordingWorkspace) removedCount(path string) int {
	n := 0
	for _, p := range r.removedPaths() {
		if p == path {
			n++
		}
	}
	return n
}

func (r *creationRecordingWorkspace) liveDirs() []string {
	var live []string
	for _, dir := range r.createdDirs() {
		if r.removedCount(dir) == 0 {
			live = append(live, dir)
		}
	}
	return live
}

func mustNewDownloadStep(deps pipeline.DownloadStepDeps, tweaks ...downloadTweak) *pipeline.DownloadStep {
	deps.Identifier = cmp.Or(deps.Identifier, memory.NoopAudioIdentifier())
	deps.Lookup = cmp.Or(deps.Lookup, memory.NoopRecordingLookup())
	deps.Prober = cmp.Or(deps.Prober, downloadtest.SilentAudioProber())
	deps.Skips = cmp.Or(deps.Skips, memory.NoopVerifySkipRecorder())
	deps.Limit = cmp.Or(deps.Limit, pipeline.Unlimited())
	deps.Now, deps.Timeout = downloadtest.FixedNow, clock.NewTimeout
	step, err := pipeline.NewDownloadStep(deps, tweakedDownloadSettings(tweaks))
	if err != nil {
		panic(err)
	}
	return step
}

func previewingOrPlain(fetcher fetcherPort) downloadtest.PreviewingFetcher {
	if fetcher == nil {
		return nil
	}
	if previewing, ok := fetcher.(downloadtest.PreviewingFetcher); ok {
		return previewing
	}
	return downloadtest.PlainFetcher(fetcher)
}

type downloadTweak func(*pipeline.DownloadSettings)

func tweakedDownloadSettings(tweaks []downloadTweak) pipeline.DownloadSettings {
	settings := pipeline.DefaultDownloadSettings()
	for _, tweak := range tweaks {
		tweak(&settings)
	}
	return settings
}

func withTestVerifyWidth(n int) downloadTweak {
	return func(s *pipeline.DownloadSettings) { s.VerifyWidth = n }
}

func withTestCandidateTimeout(d time.Duration) downloadTweak {
	return func(s *pipeline.DownloadSettings) { s.CandidateTimeout = d }
}

func withTestStepFloor(floor float64) downloadTweak {
	return func(s *pipeline.DownloadSettings) { s.ConfidenceFloor = floor }
}

func makeFailed(track *ledgerTrack, reason string) {
	track.Status, track.AudioRef, track.FailureReason = core.TrackFailed, nil, reason
}

func useSource(track *ledgerTrack, url string) { track.AudioSourceURL = &url }

func readyWith(ref core.AudioRef) func(*ledgerTrack) {
	return func(track *ledgerTrack) { downloadtest.MakeReady(track, ref) }
}

func fakeRegistry(s *downloadtest.FakeAudioSearcher) *pipeline.SourceRegistry {
	return pipeline.NewSourceRegistry(s)
}

type fakeAudioStore struct {
	stored map[core.AudioRef]bool
	err    error
}

func newFakeAudioStore() *fakeAudioStore {
	return &fakeAudioStore{stored: make(map[core.AudioRef]bool)}
}

func (s *fakeAudioStore) Exists(_ context.Context, audioRef core.AudioRef) (bool, error) {
	if s.err != nil {
		return false, s.err
	}
	return s.stored[audioRef], nil
}

func (s *fakeAudioStore) Store(_ context.Context, _ string, audioRef core.AudioRef) error {
	if s.err != nil {
		return s.err
	}
	s.stored[audioRef] = true
	return nil
}

func (s *fakeAudioStore) Delete(_ context.Context, audioRef core.AudioRef) error {
	delete(s.stored, audioRef)
	return nil
}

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

func linkedResults(recordings ...core.LinkedRecording) []core.FingerprintHit {
	return []core.FingerprintHit{{ID: "ac-audio", Score: 0.97, Recordings: recordings}}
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

func (f *gatedFetcher) Fetch(ctx context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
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
		select {
		case <-gate:
		case <-ctx.Done():
			return core.FetchedAudio{}, ctx.Err()
		}
	}
	path := filepath.Join(outDir, "track.mp3")
	return fetchedFrom(path, writeFixture(path, []byte("audio")))
}

func (f *gatedFetcher) dirOf(url string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.dirs[url]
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

func writeFixture(path string, content []byte) error {
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return fmt.Errorf("write fixture %s: %w", path, err)
	}
	return nil
}

func readFixture(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read fixture %s: %w", path, err)
	}
	return data, nil
}

type resolver struct {
	identity core.ResolvedRecording
	err      error
	queries  []music.RecordingIdentity
}

func (r *resolver) Resolve(_ context.Context, q music.RecordingIdentity) (core.ResolvedRecording, error) {
	r.queries = append(r.queries, q)
	return r.identity, r.err
}

func resolvedTo(mbid string) *resolver {
	return &resolver{identity: core.ResolvedRecording{MBID: core.MBID(mbid), MBIDs: []core.MBID{core.MBID(mbid)}}}
}

type identifier struct {
	mu    sync.Mutex
	match core.RecordingMatch
	err   error
	calls int
}

func (i *identifier) Identify(context.Context, string, music.TrackLength) (core.RecordingMatch, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.calls++
	return i.match, i.err
}

type storedAudio struct{}

func (storedAudio) Exists(context.Context, core.AudioRef) (bool, error) { return true, nil }

func (storedAudio) Store(context.Context, string, core.AudioRef) error { return nil }

func (storedAudio) Delete(context.Context, core.AudioRef) error { return nil }

func (storedAudio) CopyStored(_ context.Context, audioRef core.AudioRef, dir string) (string, error) {
	path := filepath.Join(dir, "stored"+filepath.Ext(string(audioRef)))
	return path, writeFixture(path, []byte("stored bytes"))
}

type recordingOrphanQueue struct {
	mu       sync.Mutex
	recorded []core.OrphanedAudio
	err      error
}

func (q *recordingOrphanQueue) RecordOrphanedAudio(_ context.Context, o core.OrphanedAudio) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.err != nil {
		return q.err
	}
	q.recorded = append(q.recorded, o)
	return nil
}

func (q *recordingOrphanQueue) entries() []core.OrphanedAudio {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]core.OrphanedAudio(nil), q.recorded...)
}
