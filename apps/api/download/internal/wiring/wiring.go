package wiring

import (
	"altune/api/download/internal/adapters/chromaprint"
	"altune/api/download/internal/adapters/ffmpegtag"
	"altune/api/download/internal/adapters/handler"
	"altune/api/download/internal/adapters/id3"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/previewcheck"
	"altune/api/download/internal/adapters/savedlink"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/adapters/youtubemusic"
	"altune/api/download/internal/adapters/ytdlp"
	"altune/api/download/internal/adapters/ytmsearch"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/jobs"
	"altune/api/download/internal/shell/matching"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/platform/outbound"
	"altune/api/shared/childprocess"
	"altune/api/shared/clock"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/random"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	goredis "github.com/redis/go-redis/v9"
)

const (
	ytmSearchTimeout = 10 * time.Second
	acoustIDTimeout  = 15 * time.Second
)

var (
	errTransportRequired = errors.New("download: Deps.Transport is required, so acquisition calls never fall back to an unpaced transport")
	errDepsIncomplete    = errors.New("download: New needs an events publisher, a pipeline event recorder, a client builder, the library half (Library), the orphaned-audio recorder, the stored-audio reader, the three recording ports, a clock, a sleeper, a timer, a ticker and a random source")
	errVerdictsRequired  = errors.New("download: Deps.InPlaceVerdicts is required, so in-place verdicts are never dropped")
	errDatabaseRequired  = errors.New("download: Deps.Database is required, so job, upgrade and outcome state is never silently kept in memory only")
)

type Settings struct {
	Env                              string
	AudioKeyPrefix                   string
	FFmpegLocation                   string
	YtDLPCookieFile                  string
	YtDLPJSRuntime                   string
	YtDLPRemoteComponents            string
	YtDLPPOTokenURL                  string
	YtDLPEnabled                     bool
	YtMusicEnabled                   bool
	YtmInnerTubeMinInterval          time.Duration
	YtmInnerTubeCooldown             time.Duration
	AcoustIDAPIKey                   string
	AcquisitionPaused                bool
	AcquisitionConcurrency           int
	AcquisitionDownloadConcurrency   int
	AcquisitionDrainBudgetSeconds    int
	AcquisitionConfidenceFloor       float64
	AcquisitionSupersededAudioGrace  time.Duration
	AcquisitionFileHostPageTimeout   time.Duration
	AcquisitionDeezerPreviewTimeout  time.Duration
	AcquisitionLowBitrateFloorKbps   int
	AcquisitionUpgradeConcurrency    int
	AcquisitionUpgradeMaxTries       int
	AcquisitionUpgradePerHour        int
	AcquisitionUpgradeVerifyPerHour  int
	AcquisitionUpgradePreviewAMaxBER float64
	AcquisitionUpgradeRetryAfter     time.Duration
}

type Deps struct {
	Settings       Settings
	Transport      http.RoundTripper
	Database       ports.Database
	Redis          *goredis.Client
	Events         events.Publisher
	PipelineEvents ports.PipelineEventRecorder
	NewClient      func(name string, policy outbound.Policy, transport http.RoundTripper) *http.Client

	Library         ports.TrackLibrary
	InPlaceVerdicts ports.InPlaceVerdicts
	AudioStore      ports.AudioWriter
	StoredAudio     ports.StoredAudioReader
	Orphans         ports.OrphanedAudioRecorder

	RecordingResolver ports.RecordingResolver
	RecordingLookup   ports.RecordingLookup
	Rerecordings      ports.RerecordingFinder

	Sources ports.SourceOrder

	Now        clock.Func
	Sleep      clock.Sleeper
	NewTimer   clock.TimerFunc
	NewTicker  clock.TickerFunc
	NewTimeout clock.TimeoutFunc
	Random     random.Unit
}

type SourceDeps struct {
	Settings  Settings
	Redis     *goredis.Client
	Transport http.RoundTripper
	NewClient func(name string, policy outbound.Policy, transport http.RoundTripper) *http.Client
	Now       clock.Func
	Sleep     clock.Sleeper
}

func (d Deps) validate() error {
	if d.Transport == nil {
		return errTransportRequired
	}
	if d.Events == nil || d.PipelineEvents == nil || d.NewClient == nil || d.Library == nil || d.Orphans == nil || d.StoredAudio == nil ||
		d.RecordingResolver == nil || d.RecordingLookup == nil || d.Rerecordings == nil ||
		d.Now == nil || d.Sleep == nil || d.NewTimer == nil || d.NewTicker == nil || d.NewTimeout == nil || d.Random == nil {
		return errDepsIncomplete
	}
	if d.Database == nil {
		return errDatabaseRequired
	}
	if d.InPlaceVerdicts == nil {
		return errVerdictsRequired
	}
	return nil
}

type downloads interface {
	Schedule(ctx context.Context, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error)
	Status(ctx context.Context) core.SchedulerStatus
	Shutdown(ctx context.Context)
}

type downloadsOff struct{}

func (downloadsOff) Schedule(context.Context, ids.UserId, ids.TrackId) (core.ScheduleOutcome, error) {
	return core.ScheduleAccepted, nil
}

func (downloadsOff) Status(context.Context) core.SchedulerStatus { return core.SchedulerStatus{} }

func (downloadsOff) Shutdown(context.Context) {}

type Module struct {
	routes     handler.Routes
	downloads  downloads
	requeue    func(context.Context) error
	plan       func(context.Context) error
	planEvery  time.Duration
	checks     []ports.SourceCheck
	signIn     ports.SignInReader
	outcomes   ports.RetentionPruner
	rejections ports.RetentionPruner
	unqueued   ports.UnqueuedTrackFinder
	relay      *jobs.EventRelay
	sentEvents ports.RetentionPruner
	attempts   ports.AttemptFinder
	now        clock.Func
}

const (
	requeueUnqueuedEvery = time.Minute
	relayEventsEvery     = 10 * time.Second
)

func (m *Module) RelayPipelineEvents() (run func(context.Context) error, every time.Duration) {
	return m.relay.Run, relayEventsEvery
}

func (m *Module) RequeueUnqueued() (run func(context.Context) error, every time.Duration) {
	if m.requeue == nil {
		return nil, 0
	}
	return m.requeue, requeueUnqueuedEvery
}

func (m *Module) MountRoutes(r chi.Router) { m.routes.Bounded(r) }

func (m *Module) Schedule(ctx context.Context, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error) {
	outcome, err := m.downloads.Schedule(ctx, userId, trackId)
	if err != nil {
		return 0, fmt.Errorf("schedule the download of track %s: %w", trackId, err)
	}
	return outcome, nil
}

func (m *Module) AttemptOf(ctx context.Context, trackId ids.TrackId) (core.Attempt, error) {
	attempt, err := m.attempts.AttemptOf(ctx, trackId)
	if err != nil {
		return core.Attempt{}, fmt.Errorf("find the attempt of track %s: %w", trackId, err)
	}
	return attempt, nil
}

func (m *Module) Status(ctx context.Context) core.SchedulerStatus {
	return m.downloads.Status(ctx)
}

func (m *Module) YouTubeSignedOutSince(ctx context.Context) (time.Time, bool) {
	return m.signIn.SignedOutSince(ctx)
}

func (m *Module) Shutdown(ctx context.Context) { m.downloads.Shutdown(ctx) }

func (m *Module) PlanUpgrades() (plan func(context.Context) error, every time.Duration) {
	return m.plan, m.planEvery
}

func (m *Module) HasSourceChecks() bool { return len(m.checks) > 0 }

func (m *Module) CheckSources(ctx context.Context) error {
	if err := jobs.RunChecks(ctx, m.now, m.checks); err != nil {
		return fmt.Errorf("run source canary checks: %w", err)
	}
	return nil
}

func (m *Module) PruneAcquisitionRows(ctx context.Context) error {
	return jobs.PruneAcquisitionRows(jobs.AcquisitionRows{Outcomes: m.outcomes, Rejections: m.rejections, SentEvents: m.sentEvents}, m.now)(ctx)
}

func New(ctx context.Context, d Deps) (*Module, error) {
	if err := d.validate(); err != nil {
		return nil, err
	}
	pipeline.SweepStaleTempDirs(ctx, scratchfiles.New(), d.Now)

	outcomes, rejections := d.Database.Retention()
	outbox := d.Database.EventOutbox()
	relay, err := jobs.NewEventRelay(outbox, d.PipelineEvents, d.Now)
	if err != nil {
		return nil, fmt.Errorf("build the pipeline event relay: %w", err)
	}
	m := &Module{
		downloads:  downloadsOff{},
		relay:      relay,
		sentEvents: outbox,
		checks:     d.Sources.Checks,
		signIn:     signInOf(d.Sources),
		outcomes:   outcomes,
		rejections: rejections,
		unqueued:   d.Database.UnqueuedTracks(),
		attempts:   d.Database.Attempts(),
		now:        d.Now,
	}
	if len(d.Sources.All()) == 0 || d.AudioStore == nil {
		return m, nil
	}
	return m.startAcquisition(ctx, d, core.Verification{Downloader: d.Sources.DownloaderInstalled})
}

type neverSignedOut struct{}

func (neverSignedOut) SignedOutSince(context.Context) (time.Time, bool) { return time.Time{}, false }

func signInOf(sources ports.SourceOrder) ports.SignInReader {
	if sources.SignIn == nil {
		return neverSignedOut{}
	}
	return sources.SignIn
}

type YouTubeDownloader interface {
	Download(ctx context.Context, url, outDir string) (core.FetchedAudio, error)
}

func NewYouTubeDownloader(cfg Settings, now clock.Func, sleep clock.Sleeper) YouTubeDownloader {
	return ytDlpClient(cfg, now, sleep)
}

type RecordingResolverPorts struct {
	Search      ports.RecordingSearch
	ISRC        ports.ISRCLookup
	Recording   ports.RecordingLookup
	Rerecording ports.RerecordingLookup
}

type RecordingResolution interface {
	ports.RecordingResolver
	ports.RecordingLookup
	ports.RerecordingFinder
}

func NewRecordingResolver(p RecordingResolverPorts) (RecordingResolution, error) {
	resolver, err := pipeline.NewIdentityResolver(pipeline.ResolverPorts(p))
	if err != nil {
		return nil, fmt.Errorf("build the recording resolver: %w", err)
	}
	return resolver, nil
}

func ytDlpClient(cfg Settings, now clock.Func, sleep clock.Sleeper) *ytdlp.Client {
	return ytdlp.MustNewClient(ytdlp.ClientSettings{FFmpegLocation: cfg.FFmpegLocation, CookieFile: cfg.YtDLPCookieFile, JSRuntime: cfg.YtDLPJSRuntime, RemoteComponents: cfg.YtDLPRemoteComponents, POTokenURL: cfg.YtDLPPOTokenURL, Environment: cfg.Env}, now, sleep)
}

func innerTubeClient(ctx context.Context, d SourceDeps) (*http.Client, error) {
	cfg, redis, transport, newClient := d.Settings, d.Redis, d.Transport, d.NewClient
	policy := outbound.Policy{Timeout: ytmSearchTimeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerNone}
	settings := outbound.YouTubeMusicBudgetSettings{MinInterval: cfg.YtmInnerTubeMinInterval, Cooldown: cfg.YtmInnerTubeCooldown}
	if redis == nil {
		slog.WarnContext(ctx, "acquisition: no redis configured, so InnerTube is paced per process through the shared outbound pacer only")
		return newClient("innertube", policy, transport), nil
	}
	budget, err := outbound.NewYouTubeMusicBudget(redis, settings, d.Now, d.Sleep)
	if err != nil {
		return nil, fmt.Errorf("build the shared InnerTube budget: %w", err)
	}
	return newClient("innertube", policy, budget.Transport(transport)), nil
}

func LiveSources(ctx context.Context, d SourceDeps) (ports.SourceOrder, error) {
	cfg, transport := d.Settings, d.Transport
	ytDlp := ytDlpClient(cfg, d.Now, d.Sleep)
	tiers := ports.SourceOrder{DownloaderInstalled: ytDlp.Available(), SignIn: ytDlp}
	probes := sourceProbes{ytDlp: ytDlp, ytDlpAvailable: tiers.DownloaderInstalled, ytMusicEnabled: cfg.YtMusicEnabled, ytDlpEnabled: cfg.YtDLPEnabled}
	switch {
	case cfg.YtMusicEnabled:
		innerTube, err := innerTubeClient(ctx, d)
		if err != nil {
			return ports.SourceOrder{}, fmt.Errorf("enable audio sources: %w", err)
		}
		songs, err := ytmsearch.ForClient(innerTube)
		if err != nil {
			return ports.SourceOrder{}, fmt.Errorf("enable audio sources: build the ytmusic search client: %w", err)
		}
		probes.innerTube = songs
		tiers.First = append(tiers.First, ytmsearch.NewSource(songs, ytDlp), youtubemusic.NewSource(ytDlp, songs))
	default:
		slog.InfoContext(ctx, "acquisition: ytmusic source disabled via YTMUSIC_ENABLED")
	}
	switch {
	case cfg.YtDLPEnabled:
		source := ytdlp.NewSource(ytDlp)
		tiers.Fallback = append(tiers.Fallback, source)
		tiers.Previewing = append(tiers.Previewing, source)
	default:
		slog.InfoContext(ctx, "acquisition: yt-dlp source disabled via YTDLP_ENABLED")
	}
	if len(tiers.All()) > 0 {
		tiers.First = append([]ports.AudioSource{savedlink.MustNewSource(ytDlp, savedlink.NewHTTPPageReader(transport, cfg.AcquisitionFileHostPageTimeout))}, tiers.First...)
	}
	tiers.Checks = sourceChecks(probes)
	return tiers, nil
}

type sourceProbes struct {
	ytDlp          *ytdlp.Client
	ytDlpAvailable bool
	innerTube      *ytmsearch.Client
	ytMusicEnabled bool
	ytDlpEnabled   bool
}

func sourceChecks(p sourceProbes) []ports.SourceCheck {
	checks := ytDlpChecks(p)
	if p.ytMusicEnabled && p.innerTube != nil {
		checks = append(checks, ports.SourceCheck{Name: string(ytmsearch.SourceName), Run: p.innerTube.Canary})
	}
	return checks
}

func ytDlpChecks(p sourceProbes) []ports.SourceCheck {
	if p.ytDlp == nil || !p.ytDlpAvailable {
		return nil
	}
	probe := func(source ytdlp.CanarySource) ports.SourceCheck {
		return ports.SourceCheck{Name: source.Name, Run: func(ctx context.Context) error { return p.ytDlp.Canary(ctx, source) }}
	}
	var checks []ports.SourceCheck
	if p.ytDlpEnabled {
		checks = append(checks, probe(ytdlp.YouTubeCanary))
	}
	if p.ytMusicEnabled {
		checks = append(checks, probe(ytdlp.YTMusicCanary))
	}
	if p.ytDlpEnabled {
		checks = append(checks, probe(ytdlp.SoundCloudCanary))
	}
	return checks
}

type acquisitionWorker struct {
	*pipeline.AcquireTrackAudioService
	*pipeline.ReplaceService
}

func acquireSettings(cfg Settings) pipeline.AcquireSettings {
	settings := pipeline.DefaultAcquireSettings()
	settings.SupersededAudioGrace = cfg.AcquisitionSupersededAudioGrace
	settings.StoreKeyPrefix = cfg.AudioKeyPrefix
	settings.ConfidenceFloor = cfg.AcquisitionConfidenceFloor
	settings.ProvenMaxBitErrorRate = cfg.AcquisitionUpgradePreviewAMaxBER
	settings.LowBitrateFloorKbps = cfg.AcquisitionLowBitrateFloorKbps
	return settings
}

func (m *Module) startAcquisition(ctx context.Context, d Deps, tools core.Verification) (*Module, error) {
	cfg := d.Settings
	sources := d.Sources
	upgrades := d.Database.Upgrades()
	ledger, err := pipeline.NewTrackLedger(d.Library, upgrades, d.Database.AcquisitionEvidence())
	if err != nil {
		return nil, fmt.Errorf("build the track ledger: %w", err)
	}
	skips := &jobs.VerifySkipCounter{}
	prober := ytdlp.MustNewFfprobeProber(cfg.FFmpegLocation, skips, ytdlp.ProberSettings{})
	tools.Ffprobe, tools.Ffmpeg = prober.Available()
	health, identifier, storedAudio := fingerprinting(ctx, d, &tools)

	acquireSvc := pipeline.MustNewAcquireTrackAudioService(pipeline.AcquireDeps{
		Ledger:     ledger,
		Sources:    pipeline.NewSourceRegistryWithFallback(sources.First, sources.Fallback, sources.Previewing...),
		AudioStore: d.AudioStore,
		Workspace:  scratchfiles.New(),
		Verification: pipeline.VerificationPorts{
			Identifier:      identifier,
			RecordingLookup: d.RecordingLookup,
			Rerecordings:    d.Rerecordings,
			Previews:        upgradePreviewMatcher(d),
			Recordings:      d.RecordingResolver,
		},
		Stages: pipeline.StagePorts{
			Prober:        prober,
			Tagger:        ffmpegtag.NewTagger(childprocess.ResolveBinary("ffmpeg", cfg.FFmpegLocation), id3.NewTagger()),
			Rejections:    d.Database.Rejections(),
			StoredAudio:   storedAudio,
			Orphans:       d.Orphans,
			Skips:         skips,
			SourceKeys:    sourcekey.Keyer{},
			Events:        d.Events,
			DownloadLimit: pipeline.MustLimitedTo(cfg.AcquisitionDownloadConcurrency),
			Observer:      pipeline.NoObserver(),
			Sleep:         d.Sleep,
			Now:           d.Now,
			Timeout:       d.NewTimeout,
			Unit:          d.Random,
		},
	}, acquireSettings(cfg))
	replaceSvc := pipeline.NewReplaceService(acquireSvc)
	lane, err := upgradeLane(d, ledger, acquireSvc)
	if err != nil {
		return nil, err
	}
	scheduler, err := jobs.NewBackgroundAcquisitionScheduler(ctx, acquisitionWorker{acquireSvc, replaceSvc},
		jobs.SchedulerPorts{
			Now:                 d.Now,
			Queue:               d.Database.JobQueue(ledger),
			Upgrades:            lane,
			Notifier:            d.Database.JobNotifier(d.Sleep),
			Outcomes:            d.Database.Outcomes(),
			Events:              d.Events,
			VerifySkips:         skips.Count,
			FingerprintVerified: health.Verified,
			Timer:               d.NewTimer,
			Ticker:              d.NewTicker,
			Timeout:             d.NewTimeout,
			Unit:                d.Random,
			Verification:        tools,
		},
		jobs.SchedulerSettings{
			Workers:     cfg.AcquisitionConcurrency,
			Paused:      cfg.AcquisitionPaused,
			DrainBudget: time.Duration(cfg.AcquisitionDrainBudgetSeconds) * time.Second,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("build the download scheduler: %w", err)
	}
	m.downloads = scheduler
	m.requeue = jobs.RequeueUnqueuedTracks(m.unqueued, scheduler, d.Now)
	running, err := jobs.NewRunningDownloads(d.Database.RunningJobs(), d.Library, scheduler)
	if err != nil {
		scheduler.Shutdown(ctx)
		return nil, fmt.Errorf("build the list of running downloads: %w", err)
	}
	m.routes = handler.NewRoutes(
		handler.NewRunningDownloadsHandler(running),
		handler.NewRetryHandler(ledger, scheduler, jobs.NewRetryAdmission(d.Database.Cooldowns(), d.NewTimeout)),
		handler.NewReacquireHandler(ledger, scheduler, jobs.NewReacquireAdmission(d.Database.Cooldowns(), d.NewTimeout)),
		d.Now,
	)
	if err := m.planUpgradesWith(d, upgrades, scheduler); err != nil {
		scheduler.Shutdown(ctx)
		return nil, err
	}
	return m, nil
}

func (m *Module) planUpgradesWith(d Deps, store ports.UpgradeStore, scheduler jobs.UpgradeScheduler) error {
	cfg := d.Settings
	if cfg.AcquisitionUpgradeConcurrency < 1 {
		return nil
	}
	planner, err := jobs.NewReplacementPlanner(store, scheduler, jobs.PlannerSettings{
		MaxQueued:           cfg.AcquisitionUpgradeConcurrency,
		RetryAfter:          cfg.AcquisitionUpgradeRetryAfter,
		CheckUploads:        fingerprintingOn(cfg),
		LowBitrateFloorKbps: cfg.AcquisitionLowBitrateFloorKbps,
	})
	if err != nil {
		return fmt.Errorf("build the upgrade planner: %w", err)
	}
	m.plan, m.planEvery = planner.UpgradingFrom(d.Library).PlanNext, jobs.PlanInterval(cfg.AcquisitionUpgradePerHour)
	return nil
}

func fingerprinting(ctx context.Context, d Deps, tools *core.Verification) (*matching.FingerprintHealth, ports.AudioIdentifier, ports.StoredAudioReader) {
	cfg := d.Settings
	if !fingerprintingOn(cfg) {
		slog.WarnContext(ctx, "acquisition: fingerprint verification disabled", "reason", "ACOUSTID_API_KEY is empty")
		return matching.NewFingerprintHealth(memory.NoopAudioIdentifier()), memory.NoopAudioIdentifier(), memory.NoopStoredAudioReader()
	}
	identifier := chromaprint.MustNewIdentifier(ctx, d.NewClient("acoustid", outbound.Policy{Timeout: acoustIDTimeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerByClient}, d.Transport), chromaprint.Settings{BinDir: cfg.FFmpegLocation, APIKey: cfg.AcoustIDAPIKey})
	tools.Fpcalc = identifier.Available()
	health := matching.NewFingerprintHealth(identifier)
	slog.InfoContext(ctx, "acquisition: fingerprint verification wired", "fpcalc", tools.Fpcalc)
	return health, health, d.StoredAudio
}

func upgradePreviewMatcher(d Deps) ports.PreviewMatcher {
	cfg := d.Settings
	printer := previewcheck.NewFpcalcPrinter(childprocess.ResolveBinary("fpcalc", cfg.FFmpegLocation))
	previews := previewcheck.MustNew(previewcheck.Deps{Client: d.NewClient("deezer-preview", outbound.Policy{Timeout: cfg.AcquisitionDeezerPreviewTimeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerNone}, d.Transport), BaseURL: previewcheck.BaseURL, Printer: printer, Sleep: d.Sleep, Now: d.Now})
	return previewcheck.NewMatcher(previews, printer, previewcheck.DefaultMatchMaxBitErrorRate)
}

func fingerprintingOn(cfg Settings) bool { return cfg.AcoustIDAPIKey != "" }

func inPlaceCheck(d Deps, checker *pipeline.InPlaceChecker, recorder ports.InPlaceStore) (pipeline.InPlace, error) {
	if !fingerprintingOn(d.Settings) {
		return pipeline.NoInPlaceCheck(), nil
	}
	inPlace, err := pipeline.InPlaceCheckOf(pipeline.InPlacePorts{Checker: checker, Recorder: recorder, Now: d.Now, Sleep: d.Sleep}, d.Settings.AcquisitionUpgradeVerifyPerHour)
	if err != nil {
		return pipeline.InPlace{}, fmt.Errorf("build the in-place check: %w", err)
	}
	return inPlace, nil
}

func upgradeLane(d Deps, ledger ports.LibraryTracks, svc *pipeline.AcquireTrackAudioService) (jobs.UpgradeLane, error) {
	cfg := d.Settings
	if cfg.AcquisitionUpgradeConcurrency < 1 {
		return jobs.NoUpgradeLane(), nil
	}
	store := d.Database.Upgrades()
	recorder, err := pipeline.NewInPlaceRecorder(d.InPlaceVerdicts, d.Database.AcquisitionEvidence(), store)
	if err != nil {
		return jobs.UpgradeLane{}, fmt.Errorf("build the in-place recorder: %w", err)
	}
	inPlace, err := inPlaceCheck(d, pipeline.NewInPlaceChecker(svc), recorder)
	if err != nil {
		return jobs.UpgradeLane{}, err
	}
	runner := pipeline.MustNewRunner(
		pipeline.RunnerPorts{
			Ledger:   ledger,
			Replacer: pipeline.NewReplaceService(svc),
			Store:    store,
			InPlace:  inPlace,
			Timeout:  d.NewTimeout,
		},
		pipeline.RunnerConfig{
			MaxTries:            cfg.AcquisitionUpgradeMaxTries,
			LowBitrateFloorKbps: cfg.AcquisitionLowBitrateFloorKbps,
		})
	return jobs.MustUpgradeLaneOf(runner, cfg.AcquisitionUpgradeConcurrency), nil
}
