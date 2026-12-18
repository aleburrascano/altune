package wiring

import (
	"altune/api/download/internal/adapters/chromaprint"
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/adapters/ffmpegtag"
	"altune/api/download/internal/adapters/handler"
	"altune/api/download/internal/adapters/id3"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/previewcheck"
	"altune/api/download/internal/adapters/savedlink"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/adapters/youtubemusic"
	"altune/api/download/internal/adapters/ytdlp"
	"altune/api/download/internal/adapters/ytmsearch"
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/service"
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
	errDepsIncomplete    = errors.New("download: New needs an events publisher, a pipeline event recorder, a client builder, the library half (Library), the orphaned-audio recorder, the stored-audio reader and the three recording ports")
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
}

func (d Deps) validate() error {
	if d.Transport == nil {
		return errTransportRequired
	}
	if d.Events == nil || d.PipelineEvents == nil || d.NewClient == nil || d.Library == nil || d.Orphans == nil || d.StoredAudio == nil ||
		d.RecordingResolver == nil || d.RecordingLookup == nil || d.Rerecordings == nil {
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
	Schedule(ctx context.Context, userId ids.UserId, trackId ids.TrackId) error
	Status(ctx context.Context) domain.SchedulerStatus
	Shutdown(ctx context.Context)
}

type downloadsOff struct{}

func (downloadsOff) Schedule(context.Context, ids.UserId, ids.TrackId) error { return nil }

func (downloadsOff) Status(context.Context) domain.SchedulerStatus { return domain.SchedulerStatus{} }

func (downloadsOff) Shutdown(context.Context) {}

type Module struct {
	routes         handler.Routes
	downloads      downloads
	requeue        func(context.Context) error
	plan           func(context.Context) error
	planEvery      time.Duration
	checks         []service.Check
	signedOutSince func(context.Context) (time.Time, bool)
	outcomes       ports.RetentionPruner
	rejections     ports.RetentionPruner
	unqueued       ports.UnqueuedTrackFinder
	relay          *service.EventRelay
	sentEvents     ports.RetentionPruner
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

func (m *Module) Schedule(ctx context.Context, userId ids.UserId, trackId ids.TrackId) error {
	if err := m.downloads.Schedule(ctx, userId, trackId); err != nil {
		return fmt.Errorf("schedule the download of track %s: %w", trackId, err)
	}
	return nil
}

func (m *Module) Status(ctx context.Context) domain.SchedulerStatus {
	status := m.downloads.Status(ctx)
	status.YouTubeSignedOutSince, status.YouTubeSignedOut = m.signedOutSince(ctx)
	return status
}

func (m *Module) Shutdown(ctx context.Context) { m.downloads.Shutdown(ctx) }

func (m *Module) PlanUpgrades() (plan func(context.Context) error, every time.Duration) {
	return m.plan, m.planEvery
}

func (m *Module) HasSourceChecks() bool { return len(m.checks) > 0 }

func (m *Module) CheckSources(ctx context.Context) error {
	if err := service.RunChecks(ctx, clock.Now, m.checks); err != nil {
		return fmt.Errorf("run source canary checks: %w", err)
	}
	return nil
}

func (m *Module) PruneAcquisitionRows(ctx context.Context) error {
	return service.PruneAcquisitionRows(m.outcomes, m.rejections, m.sentEvents, clock.Now)(ctx)
}

func New(ctx context.Context, d Deps) (*Module, error) {
	if err := d.validate(); err != nil {
		return nil, err
	}
	service.SweepStaleTempDirs(ctx, scratchfiles.New(), clock.Now)

	innerClient, err := innerTubeClient(ctx, d.Settings, d.Redis, d.Transport, d.NewClient)
	if err != nil {
		return nil, fmt.Errorf("build the ytmusic canary client: %w", err)
	}
	inner, err := ytmsearch.ForClient(innerClient)
	if err != nil {
		return nil, fmt.Errorf("build the ytmusic canary client: %w", err)
	}
	canarySearcher := ytDlpSearcher(d.Settings)
	ytDlpInstalled := canarySearcher.Available()
	outcomes, rejections := d.Database.Retention()
	outbox := d.Database.EventOutbox()
	relay, err := service.NewEventRelay(outbox, d.PipelineEvents, clock.Now)
	if err != nil {
		return nil, fmt.Errorf("build the pipeline event relay: %w", err)
	}
	m := &Module{
		downloads:  downloadsOff{},
		relay:      relay,
		sentEvents: outbox,
		checks: sourceChecks(sourceProbes{
			ytDlp: canarySearcher, ytDlpAvailable: ytDlpInstalled, innerTube: inner,
			ytMusicEnabled: d.Settings.YtMusicEnabled, ytDlpEnabled: d.Settings.YtDLPEnabled,
		}),
		signedOutSince: canarySearcher.SignedOutSince,
		outcomes:       outcomes,
		rejections:     rejections,
		unqueued:       d.Database.UnqueuedTracks(),
	}
	if len(d.Sources.All()) == 0 || d.AudioStore == nil {
		return m, nil
	}
	return m.startAcquisition(ctx, d, domain.Verification{YtDlp: ytDlpInstalled})
}

type YouTubeDownloader interface {
	Download(ctx context.Context, url, outDir string) (domain.FetchedAudio, error)
}

func NewYouTubeDownloader(cfg Settings) YouTubeDownloader { return ytDlpSearcher(cfg) }

func ytDlpSearcher(cfg Settings) *ytdlp.YouTubeAudioSearcher {
	return ytdlp.MustNewYtDlpAudioSearcher(cfg.FFmpegLocation, cfg.YtDLPCookieFile, cfg.YtDLPJSRuntime, clock.Now, clock.Sleep,
		ytdlp.SearcherSettings{RemoteComponents: cfg.YtDLPRemoteComponents, POTokenURL: cfg.YtDLPPOTokenURL, Environment: cfg.Env})
}

func innerTubeClient(ctx context.Context, cfg Settings, redis *goredis.Client, transport http.RoundTripper, newClient func(string, outbound.Policy, http.RoundTripper) *http.Client) (*http.Client, error) {
	policy := outbound.Policy{Timeout: ytmSearchTimeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerNone}
	if redis == nil {
		slog.WarnContext(ctx, "acquisition: no shared InnerTube budget without redis, pacing through the shared outbound pacer only")
		return newClient("innertube", policy, transport), nil
	}
	settings := outbound.YouTubeMusicBudgetSettings{MinInterval: cfg.YtmInnerTubeMinInterval, Cooldown: cfg.YtmInnerTubeCooldown}
	budget, err := outbound.NewYouTubeMusicBudget(redis, settings, clock.Now, clock.Sleep)
	if err != nil {
		return nil, fmt.Errorf("build the shared InnerTube budget: %w", err)
	}
	return newClient("innertube", policy, budget.Transport(transport)), nil
}

func LiveSources(ctx context.Context, cfg Settings, redis *goredis.Client, transport http.RoundTripper, newClient func(string, outbound.Policy, http.RoundTripper) *http.Client) (ports.SourceOrder, error) {
	searcher := ytDlpSearcher(cfg)
	var tiers ports.SourceOrder
	switch {
	case cfg.YtMusicEnabled:
		innerClient, err := innerTubeClient(ctx, cfg, redis, transport, newClient)
		if err != nil {
			return ports.SourceOrder{}, fmt.Errorf("enable audio sources: %w", err)
		}
		songs, err := ytmsearch.ForClient(innerClient)
		if err != nil {
			return ports.SourceOrder{}, fmt.Errorf("enable audio sources: build the ytmusic search client: %w", err)
		}
		tiers.First = append(tiers.First, ytmsearch.NewSource(songs, searcher), youtubemusic.NewSource(searcher, songs))
	default:
		slog.InfoContext(ctx, "acquisition: ytmusic source disabled via YTMUSIC_ENABLED")
	}
	switch {
	case cfg.YtDLPEnabled:
		source := ytdlp.NewSource(searcher)
		tiers.Fallback = append(tiers.Fallback, source)
		tiers.Previewing = append(tiers.Previewing, source)
	default:
		slog.InfoContext(ctx, "acquisition: yt-dlp source disabled via YTDLP_ENABLED")
	}
	if len(tiers.All()) > 0 {
		tiers.First = append([]ports.AudioSource{savedlink.MustNewSource(searcher, savedlink.NewHTTPPageReader(transport, cfg.AcquisitionFileHostPageTimeout))}, tiers.First...)
	}
	return tiers, nil
}

type sourceProbes struct {
	ytDlp          *ytdlp.YouTubeAudioSearcher
	ytDlpAvailable bool
	innerTube      *ytmsearch.Client
	ytMusicEnabled bool
	ytDlpEnabled   bool
}

func sourceChecks(p sourceProbes) []service.Check {
	checks := ytDlpChecks(p)
	if p.ytMusicEnabled && p.innerTube != nil {
		checks = append(checks, service.Check{Name: string(ytmsearch.SourceName), Run: p.innerTube.Canary})
	}
	return checks
}

func ytDlpChecks(p sourceProbes) []service.Check {
	if p.ytDlp == nil || !p.ytDlpAvailable {
		return nil
	}
	probe := func(source ytdlp.CanarySource) service.Check {
		return service.Check{Name: source.Name, Run: func(ctx context.Context) error { return p.ytDlp.Canary(ctx, source) }}
	}
	var checks []service.Check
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
	*service.AcquireTrackAudioService
	*service.ReplaceService
}

func acquireSettings(cfg Settings) service.AcquireSettings {
	settings := service.DefaultAcquireSettings()
	settings.SupersededAudioGrace = cfg.AcquisitionSupersededAudioGrace
	settings.StoreKeyPrefix = cfg.AudioKeyPrefix
	settings.ConfidenceFloor = cfg.AcquisitionConfidenceFloor
	settings.ProvenMaxBitErrorRate = cfg.AcquisitionUpgradePreviewAMaxBER
	settings.LowBitrateFloorKbps = cfg.AcquisitionLowBitrateFloorKbps
	return settings
}

func (m *Module) startAcquisition(ctx context.Context, d Deps, tools domain.Verification) (*Module, error) {
	cfg := d.Settings
	sources := d.Sources
	upgrades := d.Database.Upgrades()
	ledger, err := service.NewTrackLedger(d.Library, upgrades)
	if err != nil {
		return nil, fmt.Errorf("build the track ledger: %w", err)
	}
	skips := &service.VerifySkipCounter{}
	prober := ytdlp.MustNewFfprobeProber(cfg.FFmpegLocation, skips, ytdlp.ProberSettings{})
	tools.Ffprobe, tools.Ffmpeg = prober.Available()
	health, identifier, storedAudio := fingerprinting(ctx, d, &tools)

	acquireSvc := service.MustNewAcquireTrackAudioService(
		ledger,
		service.NewSourceRegistryWithFallback(sources.First, sources.Fallback, sources.Previewing...),
		d.AudioStore,
		scratchfiles.New(),
		service.VerificationPorts{
			Identifier:      identifier,
			RecordingLookup: d.RecordingLookup,
			Rerecordings:    d.Rerecordings,
			Previews:        upgradePreviewMatcher(d),
			Recordings:      d.RecordingResolver,
		},
		service.StagePorts{
			Prober:        prober,
			Tagger:        ffmpegtag.NewTagger(childprocess.ResolveBinary("ffmpeg", cfg.FFmpegLocation), id3.NewTagger()),
			Rejections:    d.Database.Rejections(),
			StoredAudio:   storedAudio,
			Orphans:       d.Orphans,
			Skips:         skips,
			Evidence:      evidence.NewCodec(),
			Events:        d.Events,
			DownloadLimit: service.MustLimitedTo(cfg.AcquisitionDownloadConcurrency),
			Observer:      service.NoObserver(),
			Sleep:         clock.Sleep,
			Now:           clock.Now,
			Unit:          random.Real,
		},
		acquireSettings(cfg),
	)
	replaceSvc := service.NewReplaceService(acquireSvc)
	lane, err := upgradeLane(d, upgrades, ledger, replaceSvc, service.NewInPlaceChecker(acquireSvc))
	if err != nil {
		return nil, err
	}
	scheduler := service.MustNewBackgroundAcquisitionScheduler(ctx, acquisitionWorker{acquireSvc, replaceSvc}, cfg.AcquisitionConcurrency, clock.Now,
		schedulerPorts(d, ledger, lane, skips, health, tools),
		service.SchedulerSettings{
			Paused:      cfg.AcquisitionPaused,
			DrainBudget: time.Duration(cfg.AcquisitionDrainBudgetSeconds) * time.Second,
		},
	)
	m.downloads = scheduler
	m.requeue = service.RequeueUnqueuedTracks(m.unqueued, scheduler, clock.Now)
	m.routes = handler.NewRoutes(
		handler.NewRetryHandler(ledger, scheduler, service.NewRetryAdmission(d.Database.Cooldowns())),
		handler.NewReacquireHandler(ledger, scheduler, service.NewReacquireAdmission(d.Database.Cooldowns())),
	)
	planner := service.NewReplacementPlanner(upgrades, scheduler, cfg.AcquisitionUpgradeConcurrency, cfg.AcquisitionUpgradeRetryAfter)
	if fingerprintingOn(cfg) {
		planner = planner.CheckingUploads()
	}
	m.plan = planner.UpgradingFrom(d.Library).RescuingLowBitrate(cfg.AcquisitionLowBitrateFloorKbps).PlanNext
	m.planEvery = service.PlanInterval(cfg.AcquisitionUpgradePerHour)
	return m, nil
}

func fingerprinting(ctx context.Context, d Deps, tools *domain.Verification) (*service.FingerprintHealth, ports.AudioIdentifier, ports.StoredAudioReader) {
	cfg := d.Settings
	if !fingerprintingOn(cfg) {
		slog.WarnContext(ctx, "acquisition: fingerprint verification disabled", "reason", "ACOUSTID_API_KEY is empty")
		return service.NewFingerprintHealth(memory.NoopAudioIdentifier()), memory.NoopAudioIdentifier(), memory.NoopStoredAudioReader()
	}
	identifier := chromaprint.MustNewIdentifier(ctx, cfg.FFmpegLocation, cfg.AcoustIDAPIKey, d.NewClient("acoustid", outbound.Policy{Timeout: acoustIDTimeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerByClient}, d.Transport), chromaprint.Settings{})
	tools.Fpcalc = identifier.Available()
	health := service.NewFingerprintHealth(identifier)
	slog.InfoContext(ctx, "acquisition: fingerprint verification wired", "fpcalc", tools.Fpcalc)
	return health, health, d.StoredAudio
}

func upgradePreviewMatcher(d Deps) ports.PreviewMatcher {
	cfg := d.Settings
	printer := previewcheck.NewFpcalcPrinter(childprocess.ResolveBinary("fpcalc", cfg.FFmpegLocation))
	previews := previewcheck.MustNew(d.NewClient("deezer-preview", outbound.Policy{Timeout: cfg.AcquisitionDeezerPreviewTimeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerNone}, d.Transport), previewcheck.BaseURL, printer, clock.Sleep, clock.Now)
	return previewcheck.NewMatcher(previews, printer, previewcheck.DefaultMatchMaxBitErrorRate)
}

func fingerprintingOn(cfg Settings) bool { return cfg.AcoustIDAPIKey != "" }

func inPlaceCheck(cfg Settings, checker *service.InPlaceChecker, recorder ports.InPlaceStore) (service.InPlace, error) {
	if !fingerprintingOn(cfg) {
		return service.NoInPlaceCheck(), nil
	}
	inPlace, err := service.InPlaceCheckOf(checker, recorder, cfg.AcquisitionUpgradeVerifyPerHour, clock.Now, clock.Sleep)
	if err != nil {
		return service.InPlace{}, fmt.Errorf("build the in-place check: %w", err)
	}
	return inPlace, nil
}

func upgradeLane(d Deps, store ports.UpgradeRecords, ledger ports.LibraryTracks, replace *service.ReplaceService, checker *service.InPlaceChecker) (service.UpgradeLane, error) {
	cfg := d.Settings
	if cfg.AcquisitionUpgradeConcurrency < 1 {
		return service.NoUpgradeLane(), nil
	}
	recorder, err := service.NewInPlaceRecorder(d.InPlaceVerdicts, store)
	if err != nil {
		return service.UpgradeLane{}, fmt.Errorf("build the in-place recorder: %w", err)
	}
	inPlace, err := inPlaceCheck(cfg, checker, recorder)
	if err != nil {
		return service.UpgradeLane{}, err
	}
	runner := service.MustNewRunner(ledger, replace, store, evidence.NewCodec(),
		service.RunnerConfig{
			MaxTries:            cfg.AcquisitionUpgradeMaxTries,
			LowBitrateFloorKbps: cfg.AcquisitionLowBitrateFloorKbps,
		}, inPlace)
	return service.MustUpgradeLaneOf(runner, cfg.AcquisitionUpgradeConcurrency), nil
}

func schedulerPorts(d Deps, ledger ports.LibraryTracks, lane service.UpgradeLane, skips *service.VerifySkipCounter, health *service.FingerprintHealth, tools domain.Verification) service.SchedulerPorts {
	return service.SchedulerPorts{
		Queue:               d.Database.JobQueue(ledger),
		Upgrades:            lane,
		Notifier:            d.Database.JobNotifier(clock.Sleep),
		Outcomes:            d.Database.Outcomes(),
		Events:              d.Events,
		VerifySkips:         skips.Count,
		FingerprintVerified: health.Verified,
		Timer:               clock.NewTimer,
		Ticker:              clock.NewTicker,
		Unit:                random.Real,
		Verification:        tools,
	}
}
