package wiring

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/applemusic"
	"altune/api/search/internal/adapters/artworkfallback"
	"altune/api/search/internal/adapters/cache"
	"altune/api/search/internal/adapters/coverartarchive"
	"altune/api/search/internal/adapters/deezer"
	"altune/api/search/internal/adapters/discogs"
	"altune/api/search/internal/adapters/fanarttv"
	"altune/api/search/internal/adapters/fansheets"
	"altune/api/search/internal/adapters/genius"
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/itunes"
	"altune/api/search/internal/adapters/musicbrainz"
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/adapters/soundcloud"
	"altune/api/search/internal/adapters/spotify"
	"altune/api/search/internal/adapters/theaudiodb"
	"altune/api/search/internal/adapters/ytmusic"
	"altune/api/search/internal/core"
	"altune/api/search/internal/learning"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"altune/api/shared/random"
	"altune/api/shared/resilience"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	goredis "github.com/redis/go-redis/v9"
)

type Deps struct {
	Shutdown         <-chan struct{}
	Background       *background.Tracker
	Tracker          *background.Tracker
	Logger           *slog.Logger
	Transport        http.RoundTripper
	CatalogTransport http.RoundTripper
	ProviderTimeout  time.Duration
	ChartTimeout     time.Duration
	Pool             persistence.Database
	Registry         ports.ModelRegistry
	Redis            *goredis.Client
	CacheOps         *telemetry.LabeledCounter
	Activity         ports.ActivityFeed
	ClientEvents     handler.ClientEventSink
	Providers        ProviderSettings
	Search           SearchSettings
	Unreleased       UnreleasedSettings
	RateLimits       handler.DiscoveryRateLimits
	Replay           bool
}

type ProviderSettings struct {
	MusicBrainzUserAgent string
	MusicBrainzToken     string
	DiscogsToken         string
	FanartTVAPIKey       string
	GeniusAccessToken    string
	TheAudioDBAPIKey     string
	GoogleSheetsAPIKey   string
	TrackerHubSheetID    string
}

type SearchSettings struct {
	Deadline          time.Duration
	ProviderCacheTTL  time.Duration
	FactsTimeout      time.Duration
	FactsWriteTimeout time.Duration
	FactsQueueSize    int
	ModelReload       time.Duration
	StoreRead         time.Duration
	StoreWrite        time.Duration
}

type UnreleasedSettings struct {
	ServeFromCache bool
	Tuning         shell.UnreleasedConfig
}

var (
	errDepsMissing        = errors.New("discovery: deps are missing")
	errProviderTimeoutLow = errors.New("discovery: ProviderTimeout")
)

type requiredHandle struct {
	name    string
	missing bool
}

func (d Deps) requiredHandles() []requiredHandle {
	return []requiredHandle{
		{"Background", d.Background == nil},
		{"Tracker", d.Tracker == nil},
		{"Logger", d.Logger == nil},
		{"Activity", d.Activity == nil},
		{"ClientEvents", d.ClientEvents == nil},
		{"Transport", d.Transport == nil},
		{"CacheOps", d.CacheOps == nil},
		{"ProviderTimeout", d.ProviderTimeout <= 0},
		{"ChartTimeout", d.ChartTimeout <= 0},
	}
}

func (d Deps) validate() error {
	var missing []string
	for _, handle := range d.requiredHandles() {
		if handle.missing {
			missing = append(missing, handle.name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%w %s", errDepsMissing, strings.Join(missing, ", "))
	}
	if d.ProviderTimeout <= resilience.MaxQueueWait {
		return fmt.Errorf("%w %v must exceed the longest rate-limit queue wait %v", errProviderTimeoutLow, d.ProviderTimeout, resilience.MaxQueueWait)
	}
	return nil
}

type providerClients struct {
	ProviderCalls *http.Client
	ChartCalls    *http.Client
	Transport     http.RoundTripper
}

func newProviderClients(d Deps) providerClients {
	return providerClients{
		ProviderCalls: outbound.MustNewClient("search-providers", outbound.Policy{Timeout: d.ProviderTimeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerNone}, d.Transport),
		ChartCalls:    outbound.MustNewClient("search-charts", outbound.Policy{Timeout: d.ChartTimeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerNone}, d.Transport),
		Transport:     d.Transport,
	}
}

type storeSet struct {
	Pool          persistence.Database
	Redis         *goredis.Client
	CacheOps      *telemetry.LabeledCounter
	Signal        *cache.Signal
	Events        *persistence.PostgresEventStore
	History       *persistence.PostgresSearchHistoryRepository
	SpellingHints ports.SpellingHintsStore
}

func newStoreSet(d Deps) (storeSet, error) {
	signal := cache.NewSignal(d.CacheOps, clock.Now)
	var vocabulary ports.SpellingHintsStore
	var err error
	if d.Redis != nil {
		vocabulary, err = newVocabularyStore(d.Redis, signal)
	}
	if err != nil {
		return storeSet{}, err
	}
	return storeSet{
		Pool:          d.Pool,
		Redis:         d.Redis,
		CacheOps:      d.CacheOps,
		Signal:        signal,
		Events:        persistence.NewPostgresEventStore(d.Pool, clock.Now),
		History:       persistence.NewPostgresSearchHistoryRepository(d.Pool),
		SpellingHints: vocabulary,
	}, nil
}

func newVocabularyStore(redis *goredis.Client, signal *cache.Signal) (ports.SpellingHintsStore, error) {
	store, err := cache.NewVocabularyStore(redis, signal, music.NormalizeForMatch, core.MetaphoneKey)
	if err != nil {
		return nil, fmt.Errorf("build the vocabulary store: %w", err)
	}
	return store, nil
}

type recordingAuthority interface {
	RecordingsByISRC(ctx context.Context, isrc string) ([]ports.ISRCRecording, error)
	RecordingByMBID(ctx context.Context, mbid string) (ports.MusicBrainzRecording, bool, error)
	WorkRecordings(ctx context.Context, recordingMBID string) ([]ports.MusicBrainzWorkRecording, error)
	RecordingDetail(ctx context.Context, mbid string) (ports.MusicBrainzRecordingDetail, bool, error)
}

type Module struct {
	refit           *learning.Refitter
	collector       *learning.Collector
	models          *shell.ModelHolder
	handler         *handler.DiscoveryHandler
	live            liveHandlers
	Search          *shell.SearchService
	FeaturedArtists *shell.FeaturedArtistResolver
	Recordings      recordingAuthority
	Charts          []ports.ChartProvider
	SpellingHints   ports.SpellingHintsStore
	unreleased      *shell.UnreleasedService
	events          ports.EventRetention
	erasers         []ports.DeletedUserDataEraser
	rankingOnly     *shell.SearchService
	artist          *shell.GetArtistContentService
	factFetchers    *shell.FactFetchers
	store           storeParts
	mirror          catalogParts
	unreleasedBuild unreleasedParts
}

func (m *Module) FactFetcher() ports.FactFetcher { return m.factFetchers }

func (m *Module) ReleaseListings(ctx context.Context, provider, externalID string, known map[string]string) ([]shell.ReleaseListing, bool) {
	byProvider := make(map[core.Provider]string, len(known))
	for name, id := range known {
		byProvider[core.Provider(name)] = id
	}
	return m.artist.AlbumListings(ctx, core.Provider(provider), externalID, byProvider)
}

func (m *Module) HasTrainingCapture() bool { return m.collector != nil }

func (m *Module) HasStoreFill() bool { return m.store.filler != nil }

func (m *Module) FillStore(ctx context.Context) error { return m.store.fill(ctx) }

func (m *Module) HasCatalogLoad() bool { return m.mirror.loader != nil }

func (m *Module) LoadCatalog(ctx context.Context) error { return m.mirror.load(ctx) }

func (m *Module) HasCatalogFeed() bool { return m.mirror.feed != nil }

func (m *Module) FeedCatalog(ctx context.Context) error { return m.mirror.run(ctx) }

func (m *Module) HasUnreleasedBuild() bool { return m.unreleasedBuild.worker != nil }

func (m *Module) BuildUnreleased(ctx context.Context) error { return m.unreleasedBuild.build(ctx) }

func (m *Module) CaptureTraining(ctx context.Context) error {
	if err := m.collector.Run(ctx); err != nil {
		return fmt.Errorf("capture the training records: %w", err)
	}
	return nil
}

func (m *Module) HasModelRefit() bool { return m.refit != nil }

func (m *Module) RefitModels(ctx context.Context) error {
	if err := m.refit.Run(ctx); err != nil {
		return fmt.Errorf("refit the search models: %w", err)
	}
	return nil
}

func (m *Module) HasUnreleasedRefresh() bool { return m.unreleased != nil }

func (m *Module) RefreshDueUnreleased(ctx context.Context) error {
	return shell.RefreshDueUnreleased(m.unreleased, clock.Now)(ctx)
}

func (m *Module) PruneEvents(ctx context.Context) error {
	return shell.PruneDiscoveryEvents(m.events, clock.Now)(ctx)
}

func (m *Module) EraseDeletedUserData(ctx context.Context) error {
	if err := shell.EraseDiscoveryRowsOfDeletedIdentities(ctx, m.erasers); err != nil {
		return fmt.Errorf("erase discovery rows of deleted identities: %w", err)
	}
	return nil
}

type wiring struct {
	deps    Deps
	models  *shell.ModelHolder
	loader  *modelLoader
	table   *providerTable
	stores  storeSet
	artwork ports.TaggingArtworkLookup
}

func New(ctx context.Context, d Deps) (*Module, error) {
	if err := d.validate(); err != nil {
		return nil, fmt.Errorf("set up discovery: %w", err)
	}
	w, err := newWiring(ctx, d)
	if err != nil {
		return nil, err
	}
	t, s := w.table, w.stores
	services, err := newHandlerServices(ctx, w)
	if err != nil {
		return nil, err
	}
	unreleasedServices, err := newUnreleasedServices(ctx, d, t, s, services.Artist)
	if err != nil {
		return nil, err
	}
	rankingOnly, err := newRankingOnlySearchService(ctx, w)
	if err != nil {
		return nil, err
	}
	featuredArtists, err := newFeaturedArtists(t)
	if err != nil {
		return nil, fmt.Errorf("build the featured artist resolver: %w", err)
	}
	discoveryHandler, err := newHandler(services, unreleasedServices.lookup)
	if err != nil {
		return nil, err
	}
	stored, err := newStoreParts(d)
	if err != nil {
		return nil, err
	}
	mirror, err := newCatalogParts(d)
	if err != nil {
		return nil, err
	}
	live, err := newLiveHandlers(d, stored.memory, s.Events)
	if err != nil {
		return nil, err
	}
	unreleasedBuild, err := newUnreleasedParts(d, t.named(rowTrackers).sheets, live.library)
	if err != nil {
		return nil, err
	}
	if w.loader != nil {
		w.loader.start(ctx, d.Tracker, d.Shutdown, d.Search.ModelReload)
	}
	refit, err := newRefitter(w)
	if err != nil && !errors.Is(err, errRefitUnavailable) {
		return nil, err
	}
	collector, err := newCollector(w, services.Artist)
	if err != nil && !errors.Is(err, errCaptureUnavailable) {
		return nil, err
	}
	return &Module{
		refit:           refit,
		collector:       collector,
		models:          w.models,
		handler:         discoveryHandler,
		live:            live,
		Search:          services.Search,
		FeaturedArtists: featuredArtists,
		Recordings:      t.named(rowMusicBrainz).recordings,
		Charts:          t.chartProviders(),
		SpellingHints:   s.SpellingHints,
		unreleased:      unreleasedServices.refresh,
		events:          s.Events,
		erasers:         []ports.DeletedUserDataEraser{s.History, persistence.NewPostgresFavoritesRepository(s.Pool), s.Events},
		rankingOnly:     rankingOnly,
		artist:          services.Artist,
		factFetchers:    t.factFetchers(),
		store:           stored,
		mirror:          mirror,
		unreleasedBuild: unreleasedBuild,
	}, nil
}

func newWiring(ctx context.Context, d Deps) (wiring, error) {
	s, err := newStoreSet(d)
	if err != nil {
		return wiring{}, fmt.Errorf("build the stores: %w", err)
	}
	t, err := newProviderTable(d.Providers, newProviderClients(d), s)
	if err != nil {
		return wiring{}, fmt.Errorf("build the provider table: %w", err)
	}
	t.log(ctx, d.Logger)
	matcher, err := EmbeddedMatcher()
	if err != nil {
		return wiring{}, err
	}
	votes, err := EmbeddedVotes()
	if err != nil {
		return wiring{}, err
	}
	if err := requireVotesToServe(d, votes, t.liveSearchProviders()); err != nil {
		return wiring{}, err
	}
	holder := shell.NewModelHolder(matcher, votes)
	w := wiring{deps: d, models: holder, table: t, stores: s, artwork: t.artworkChain()}
	if d.Replay {
		return w, nil
	}
	if registry := modelRegistryOf(d); registry != nil {
		w.loader = newModelLoader(registry, holder, t.liveSearchProviders(), d.Logger)
		w.loader.sync(ctx)
	}
	return w, nil
}

func modelRegistryOf(d Deps) ports.ModelRegistry {
	if d.Registry != nil {
		return d.Registry
	}
	if d.Pool == nil {
		return nil
	}
	return persistence.NewPostgresModelRegistry(d.Pool)
}

func (m *Module) RankingOnlySearch() *shell.SearchService {
	return m.rankingOnly
}

func (m *Module) Routes() handler.Routes {
	return handler.NewRoutes(m.handler, m.live.find, m.live.artist, m.live.album, m.unreleasedBuild.handler)
}

func (m *Module) PublicRoutes(r chi.Router) {
	m.handler.PublicRoutes(r, handler.DefaultAuthFailureLimit)
}

func (m *Module) AttachOwnership(o handler.OwnershipStamper, owned ports.OwnershipReader) error {
	if err := m.handler.AttachOwnership(o); err != nil {
		return fmt.Errorf("attach ownership: %w", err)
	}
	if err := m.live.library.Attach(owned); err != nil {
		return fmt.Errorf("attach ownership: %w", err)
	}
	return nil
}

func newHandlerServices(ctx context.Context, w wiring) (handler.DiscoveryServices, error) {
	breaker := shell.NewCircuitBreaker(clock.Now)
	t, s := w.table, w.stores
	enrichment, err := newEnrichment(t, s, w.artwork)
	if err != nil {
		return handler.DiscoveryServices{}, fmt.Errorf("build the enrichment service: %w", err)
	}
	enrichers, err := newDetailEnrichers(t, s)
	if err != nil {
		return handler.DiscoveryServices{}, err
	}
	facts, err := newFacts(w, breaker)
	if err != nil {
		return handler.DiscoveryServices{}, err
	}
	search, err := newSearchService(ctx, w, breaker, facts)
	if err != nil {
		return handler.DiscoveryServices{}, err
	}
	recordHistory, err := shell.NewRecordSearchHistoryService(s.History, clock.Now, ids.Real)
	if err != nil {
		return handler.DiscoveryServices{}, fmt.Errorf("build the history recorder: %w", err)
	}
	album, err := newAlbumService(t, breaker)
	if err != nil {
		return handler.DiscoveryServices{}, fmt.Errorf("build the album tracks service: %w", err)
	}
	artist, err := newArtistService(t, s, breaker, w.deps.Tracker, facts, w.models)
	if err != nil {
		return handler.DiscoveryServices{}, fmt.Errorf("build the artist content service: %w", err)
	}
	relatedTracks, err := newRelatedService(t, breaker)
	if err != nil {
		return handler.DiscoveryServices{}, fmt.Errorf("build the related tracks service: %w", err)
	}
	listHistory, err := shell.NewListSearchHistoryService(s.History)
	if err != nil {
		return handler.DiscoveryServices{}, fmt.Errorf("build the history list service: %w", err)
	}
	clearHistory, err := shell.NewClearSearchHistoryService(s.History, clock.Now)
	if err != nil {
		return handler.DiscoveryServices{}, fmt.Errorf("build the clear-history service: %w", err)
	}
	favoritesService, err := shell.NewFavoritesService(persistence.NewPostgresFavoritesRepository(s.Pool))
	if err != nil {
		return handler.DiscoveryServices{}, fmt.Errorf("build the favorites service: %w", err)
	}
	eventService, err := newEventService(w.deps.Activity, s)
	if err != nil {
		return handler.DiscoveryServices{}, fmt.Errorf("build the event service: %w", err)
	}
	return handler.DiscoveryServices{
		Search:        search,
		History:       listHistory,
		RecordHistory: recordHistory,
		ClearHistory:  clearHistory,
		Album:         album,
		Artist:        artist,
		Related:       relatedTracks,
		Enrich:        enrichment,
		Enrichers:     enrichers,
		Ownership:     handler.NoOwnership{},
		ClientEvents:  w.deps.ClientEvents,
		RateLimits:    w.deps.RateLimits,
		Suggest:       shell.NewSuggestService(s.SpellingHints),
		Event:         eventService,
		Favorites:     favoritesService,
	}, nil
}

func newEventService(activity ports.ActivityFeed, s storeSet) (*shell.RecordEventService, error) {
	r0, err := shell.NewRecordEventService(s.Events, activity, clock.Now)
	if err != nil {
		return r0, fmt.Errorf("new record event service: %w", err)
	}
	return r0, nil
}

func newHandler(services handler.DiscoveryServices, unreleasedLookup handler.UnreleasedReader) (*handler.DiscoveryHandler, error) {
	services.Unreleased = unreleasedLookup
	h, err := handler.NewDiscoveryHandler(services, clock.Now)
	if err != nil {
		return nil, fmt.Errorf("build the discovery handler: %w", err)
	}
	return h, nil
}

type rowName string

const (
	rowDeezer          = rowName(core.ProviderDeezer)
	rowAppleMusic      = rowName(core.ProviderAppleMusic)
	rowMusicBrainz     = rowName(core.ProviderMusicBrainz)
	rowSoundCloud      = rowName(core.ProviderSoundCloud)
	rowYouTube         = rowName(core.ProviderYouTube)
	rowSpotify         = rowName(core.ProviderSpotify)
	rowITunes          = rowName(core.ProviderITunes)
	rowCoverArtArchive = rowName(core.ProviderCoverArtArchive)
	rowDiscogs         = rowName(core.ProviderDiscogs)
	rowFanartTV        = rowName("fanarttv")
	rowGenius          = rowName(core.ProviderGenius)
	rowTheAudioDB      = rowName(core.ProviderTheAudioDB)
	rowTrackers        = rowName("trackers")
)

type job string

const (
	jobSearch     job = "search"
	jobArtist     job = "artist"
	jobAlbum      job = "album"
	jobRelated    job = "related"
	jobArtwork    job = "artwork"
	jobCharts     job = "charts"
	jobDetails    job = "details"
	jobEnrichment job = "enrichment"
	jobFeatured   job = "featured"
	jobLyrics     job = "lyrics"
	jobSimilar    job = "similar"
	jobUnreleased job = "unreleased"
	jobRecordings job = "recordings"
)

type trackFeaturedLookup interface {
	ResolveID(ctx context.Context, kind core.ResultKind, artist, title string) (string, error)
	LookupTrackFeatured(ctx context.Context, trackID string) ([]core.FeaturedArtist, error)
}

type featuredSearcher interface {
	SearchStructured(ctx context.Context, artist, track string, kinds map[core.ResultKind]bool) ([]core.SearchResult, error)
}

type similarCatalog interface {
	ports.AlbumContentProvider
	ports.ArtistContentProvider
}

type provider struct {
	name            rowName
	id              core.Provider
	offReason       string
	search          ports.SearchProvider
	searchTimeout   time.Duration
	artist          ports.ArtistContentProvider
	artistAnchor    ports.MusicBrainzDiscographyAnchor
	album           ports.AlbumContentProvider
	albumFallback   ports.SearchProvider
	related         ports.RelatedTracksProvider
	artwork         []ports.ArtworkLookup
	artworkByID     []ports.IdentityArtworkLookup
	charts          ports.ChartProvider
	deezerDetails   ports.DeezerEnricher
	enrichment      ports.DetailsProvider
	trackFeatured   trackFeaturedLookup
	featuredSearch  featuredSearcher
	lyrics          ports.LyricsProvider
	similar         similarCatalog
	unreleasedSongs ports.GeniusSongCatalog
	unreleasedLists ports.TrackerSongs
	sheets          ports.FanSheets
	recordings      recordingAuthority
	facts           ports.FactFetcher
	factsKind       core.ResultKind
}

type providerTable struct {
	providers []provider
}

func newProviderTable(s ProviderSettings, c providerClients, st storeSet) (*providerTable, error) {
	t := &providerTable{}
	t.addDeezer(c)
	t.addAppleMusic(c)
	t.addMusicBrainz(s.MusicBrainzUserAgent, c)
	if err := t.addSoundCloud(c); err != nil {
		return nil, err
	}
	t.addYouTubeMusic(c)
	t.addSpotify(c)
	t.addITunes(c)
	t.addCoverArtArchive(c)
	t.addDiscogs(s.DiscogsToken, s.MusicBrainzUserAgent, c)
	t.addFanartTV(s.FanartTVAPIKey, c)
	t.addGenius(s.GeniusAccessToken, c)
	t.addTheAudioDB(s.TheAudioDBAPIKey, c)
	if err := t.addTrackers(s.GoogleSheetsAPIKey, s.TrackerHubSheetID, c, st); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *providerTable) add(p provider) {
	t.providers = append(t.providers, p)
}

func switchedOff(name rowName, reason string) provider {
	return provider{name: name, offReason: reason}
}

func (t *providerTable) named(name rowName) provider {
	for _, p := range t.providers {
		if p.name == name {
			return p
		}
	}
	return provider{}
}

type jobSlot struct {
	job    job
	filled bool
}

func (p provider) catalogSlots() []jobSlot {
	return []jobSlot{
		{jobSearch, p.search != nil},
		{jobArtist, p.artist != nil},
		{jobAlbum, p.album != nil},
		{jobAlbum, p.albumFallback != nil},
		{jobRelated, p.related != nil},
		{jobArtwork, len(p.artwork)+len(p.artworkByID) > 0},
		{jobCharts, p.charts != nil},
	}
}

func (p provider) detailSlots() []jobSlot {
	return []jobSlot{
		{jobDetails, p.deezerDetails != nil},
		{jobEnrichment, p.enrichment != nil},
		{jobFeatured, p.trackFeatured != nil},
		{jobFeatured, p.featuredSearch != nil},
		{jobLyrics, p.lyrics != nil},
		{jobSimilar, p.similar != nil},
		{jobUnreleased, p.unreleasedSongs != nil},
		{jobUnreleased, p.unreleasedLists != nil},
		{jobRecordings, p.recordings != nil},
	}
}

func (p provider) jobs() []job {
	var jobs []job
	for _, slot := range append(p.catalogSlots(), p.detailSlots()...) {
		if slot.filled && !slices.Contains(jobs, slot.job) {
			jobs = append(jobs, slot.job)
		}
	}
	return jobs
}

var artworkAskingOrder = []rowName{
	rowCoverArtArchive, rowSpotify, rowDiscogs, rowFanartTV, rowGenius, rowTheAudioDB,
	rowDeezer, rowITunes, rowYouTube, rowSoundCloud,
}

func (t *providerTable) factFetchers() *shell.FactFetchers {
	by := map[shell.FetchKey]ports.FactFetcher{}
	for _, p := range t.providers {
		if p.facts != nil {
			by[shell.FetchKey{Provider: p.id, Kind: p.factsKind}] = p.facts
		}
	}
	return shell.NewFactFetchers(by)
}

func (t *providerTable) searchProviders() []ports.SearchProvider {
	var searchers []ports.SearchProvider
	for _, p := range t.providers {
		if p.search != nil {
			searchers = append(searchers, p.search)
		}
	}
	return searchers
}

func (t *providerTable) liveSearchProviders() []core.Provider {
	var names []core.Provider
	for _, p := range t.searchProviders() {
		names = append(names, p.Name())
	}
	return names
}

func (t *providerTable) searchTimeouts() map[core.Provider]time.Duration {
	timeouts := map[core.Provider]time.Duration{}
	for _, p := range t.providers {
		if p.search != nil && p.searchTimeout > 0 {
			timeouts[p.search.Name()] = p.searchTimeout
		}
	}
	return timeouts
}

func (t *providerTable) artistProviders() map[core.Provider]ports.ArtistContentProvider {
	artists := map[core.Provider]ports.ArtistContentProvider{}
	for _, p := range t.providers {
		if p.artist != nil {
			artists[p.id] = p.artist
		}
	}
	return artists
}

func (t *providerTable) albumProviders() map[core.Provider]ports.AlbumContentProvider {
	albums := map[core.Provider]ports.AlbumContentProvider{}
	for _, p := range t.providers {
		if p.album != nil {
			albums[p.id] = p.album
		}
	}
	return albums
}

func (t *providerTable) relatedProviders() map[string]ports.RelatedTracksProvider {
	related := map[string]ports.RelatedTracksProvider{}
	for _, p := range t.providers {
		if p.related != nil {
			related[p.id.String()] = p.related
		}
	}
	return related
}

func (t *providerTable) chartProviders() []ports.ChartProvider {
	var charts []ports.ChartProvider
	for _, p := range t.providers {
		if p.charts != nil {
			charts = append(charts, p.charts)
		}
	}
	return charts
}

func (t *providerTable) artworkChain() *artworkfallback.ChainedArtworkLookup {
	var resolvers []ports.ArtworkLookup
	var byIdentity []ports.IdentityArtworkLookup
	for _, name := range artworkAskingOrder {
		row := t.named(name)
		resolvers = append(resolvers, row.artwork...)
		byIdentity = append(byIdentity, row.artworkByID...)
	}
	return artworkfallback.NewChainedArtworkLookupWithIdentities(byIdentity, resolvers...)
}

func (t *providerTable) log(ctx context.Context, logger *slog.Logger) {
	for _, p := range t.providers {
		logger.InfoContext(ctx, "discovery.provider", p.logAttrs()...)
	}
}

func (p provider) logAttrs() []any {
	if p.offReason != "" {
		return []any{"name", string(p.name), "on", false, "reason", p.offReason}
	}
	return []any{"name", string(p.name), "on", true, "jobs", joinJobs(p.jobs())}
}

func joinJobs(jobs []job) string {
	names := make([]string, len(jobs))
	for i, j := range jobs {
		names[i] = string(j)
	}
	return strings.Join(names, ",")
}

func (t *providerTable) addDeezer(c providerClients) {
	adapter := deezer.NewDeezerAdapter(c.ProviderCalls)
	t.add(provider{
		name:          rowDeezer,
		id:            core.ProviderDeezer,
		search:        adapter,
		artist:        adapter,
		album:         adapter,
		albumFallback: adapter,
		artwork:       []ports.ArtworkLookup{adapter},
		charts:        deezer.NewDeezerAdapter(c.ChartCalls),
		deezerDetails: adapter,
		trackFeatured: adapter,
		lyrics:        deezer.NewDeezerLyricsAdapter(c.ProviderCalls, clock.Now),
		similar:       adapter,
		facts:         deezer.NewDeezerAlbumFacts(adapter),
		factsKind:     core.ResultKindAlbum,
	})
}

func (t *providerTable) addAppleMusic(c providerClients) {
	adapter := applemusic.NewAppleMusicAdapter(c.ProviderCalls, clock.Now)
	t.add(provider{name: rowAppleMusic, id: core.ProviderAppleMusic, search: adapter, searchTimeout: adapter.SearchTimeout(), artist: adapter, album: adapter})
}

func (t *providerTable) addMusicBrainz(userAgent string, c providerClients) {
	if userAgent == "" {
		t.add(switchedOff(rowMusicBrainz, "MUSICBRAINZ_USER_AGENT is empty"))
		return
	}
	adapter := musicbrainz.NewMusicBrainzAdapter(c.ProviderCalls, userAgent, clock.Now)
	t.add(provider{
		name:           rowMusicBrainz,
		id:             core.ProviderMusicBrainz,
		artistAnchor:   adapter,
		enrichment:     adapter,
		featuredSearch: adapter,
		recordings:     adapter,
		facts:          musicbrainz.NewMusicBrainzRecordingFacts(adapter),
		factsKind:      core.ResultKindTrack,
	})
}

func (t *providerTable) addSoundCloud(c providerClients) error {
	adapter, err := soundcloud.NewSoundCloudAPIAdapter(c.ProviderCalls, soundcloud.NoFallback{}, clock.Now)
	if err != nil {
		return fmt.Errorf("build the soundcloud content adapter: %w", err)
	}
	searcher, err := soundcloud.NewSoundCloudAPIAdapter(c.ProviderCalls, soundcloud.NewSoundCloudAdapter(), clock.Now)
	if err != nil {
		return fmt.Errorf("build the soundcloud search adapter: %w", err)
	}
	t.add(provider{
		name:          rowSoundCloud,
		id:            core.ProviderSoundCloud,
		search:        searcher,
		searchTimeout: searcher.SearchTimeout(),
		artist:        adapter,
		album:         adapter,
		related:       adapter,
		artwork:       []ports.ArtworkLookup{adapter},
	})
	return nil
}

func (t *providerTable) addYouTubeMusic(c providerClients) {
	adapter := ytmusic.MustNewYouTubeMusicAdapter(c.Transport, clock.Sleep, random.Real)
	t.add(provider{
		name:          rowYouTube,
		id:            core.ProviderYouTube,
		search:        adapter,
		searchTimeout: adapter.SearchTimeout(),
		artwork:       []ports.ArtworkLookup{ytmusic.MustNewYouTubeMusicArtworkLookup(c.Transport, clock.Sleep, random.Real)},
	})
}

func (t *providerTable) addSpotify(c providerClients) {
	adapter := spotify.NewSpotifyAdapter(c.ProviderCalls, clock.Now)
	artwork := spotify.NewSpotifyArtworkLookup(c.ProviderCalls)
	t.add(provider{
		name:          rowSpotify,
		id:            core.ProviderSpotify,
		search:        adapter,
		searchTimeout: adapter.SearchTimeout(),
		artist:        adapter,
		album:         adapter,
		artworkByID:   []ports.IdentityArtworkLookup{artwork},
	})
}

func (t *providerTable) addITunes(c providerClients) {
	adapter := itunes.NewITunesAdapter(c.ProviderCalls)
	t.add(provider{
		name:    rowITunes,
		id:      core.ProviderITunes,
		album:   adapter,
		artwork: []ports.ArtworkLookup{adapter},
	})
}

func (t *providerTable) addCoverArtArchive(c providerClients) {
	byTitle := coverartarchive.NewCoverArtArchiveResolver(c.ProviderCalls)
	byIdentity := coverartarchive.NewCoverArtArchiveIdentityResolver(byTitle)
	t.add(provider{name: rowCoverArtArchive, artwork: []ports.ArtworkLookup{byTitle}, artworkByID: []ports.IdentityArtworkLookup{byIdentity}})
}

func (t *providerTable) addDiscogs(token, userAgent string, c providerClients) {
	if token == "" {
		t.add(switchedOff(rowDiscogs, "DISCOGS_TOKEN is empty"))
		return
	}
	adapter := discogs.NewDiscogsAdapter(c.ProviderCalls, token, userAgent)
	t.add(provider{
		name:        rowDiscogs,
		id:          core.ProviderDiscogs,
		artworkByID: []ports.IdentityArtworkLookup{adapter},
	})
}

func (t *providerTable) addFanartTV(apiKey string, c providerClients) {
	if apiKey == "" {
		t.add(switchedOff(rowFanartTV, "FANARTTV_API_KEY is empty"))
		return
	}
	resolver := fanarttv.NewFanartTvArtworkLookup(c.ProviderCalls, apiKey)
	t.add(provider{name: rowFanartTV, artwork: []ports.ArtworkLookup{resolver}})
}

func (t *providerTable) addGenius(accessToken string, c providerClients) {
	if accessToken == "" {
		t.add(switchedOff(rowGenius, "GENIUS_ACCESS_TOKEN is empty"))
		return
	}
	t.add(provider{
		name:            rowGenius,
		artwork:         []ports.ArtworkLookup{genius.NewGeniusArtworkLookup(c.ProviderCalls, accessToken)},
		unreleasedSongs: genius.NewSongCatalog(c.ProviderCalls, accessToken),
	})
}

func (t *providerTable) addTheAudioDB(apiKey string, c providerClients) {
	if apiKey == "" {
		t.add(switchedOff(rowTheAudioDB, "THEAUDIODB_API_KEY is empty"))
		return
	}
	adapter := theaudiodb.New(c.ProviderCalls, apiKey)
	t.add(provider{name: rowTheAudioDB, id: core.ProviderTheAudioDB, artwork: []ports.ArtworkLookup{adapter}})
}

func (t *providerTable) addTrackers(apiKey, hubSheetID string, c providerClients, st storeSet) error {
	if apiKey == "" {
		t.add(switchedOff(rowTrackers, "GOOGLE_SHEETS_API_KEY is empty"))
		return nil
	}
	index, err := cache.NewRedisTrackerIndexCache(st.Redis, st.Signal)
	if err != nil {
		return fmt.Errorf("build the tracker index cache: %w", err)
	}
	client, err := fansheets.NewClient(c.ProviderCalls, apiKey, hubSheetID, index)
	if err != nil {
		return fmt.Errorf("build the tracker sheet client: %w", err)
	}
	t.add(provider{name: rowTrackers, unreleasedLists: client, sheets: client})
	return nil
}

func newAlbumService(t *providerTable, breaker *shell.CircuitBreaker) (*shell.GetAlbumTracksService, error) {
	deezerRow := t.named(rowDeezer)
	featured, err := albumFeaturedEnrichment(deezerRow, breaker)
	if err != nil {
		return nil, err
	}
	fallback, err := albumFallback(deezerRow, breaker)
	if err != nil {
		return nil, err
	}
	r0, err := shell.NewGetAlbumTracksService(t.albumProviders(), featured, fallback, breaker)
	if err != nil {
		return r0, fmt.Errorf("new get album tracks service: %w", err)
	}
	return r0, nil
}

func albumFeaturedEnrichment(row provider, breaker *shell.CircuitBreaker) (shell.FeaturedEnrichment, error) {
	if row.trackFeatured == nil {
		return shell.NoFeaturedEnrichment{}, nil
	}
	r0, err := shell.NewDeezerFeaturedEnrichment(row.trackFeatured, breaker)
	if err != nil {
		return r0, fmt.Errorf("new deezer featured enrichment: %w", err)
	}
	return r0, nil
}

func albumFallback(row provider, breaker *shell.CircuitBreaker) (shell.AlbumFallback, error) {
	if row.albumFallback == nil {
		return shell.NoAlbumFallback{}, nil
	}
	r0, err := shell.NewSearchAlbumFallback(row.albumFallback, breaker)
	if err != nil {
		return r0, fmt.Errorf("new search album fallback: %w", err)
	}
	return r0, nil
}

func newRelatedService(t *providerTable, breaker *shell.CircuitBreaker) (*shell.GetRelatedTracksService, error) {
	r0, err := shell.NewGetRelatedTracksService(t.relatedProviders(), breaker)
	if err != nil {
		return r0, fmt.Errorf("new get related tracks service: %w", err)
	}
	return r0, nil
}

func newFacts(w wiring, breaker *shell.CircuitBreaker) (*shell.Facts, error) {
	if w.stores.Pool == nil {
		return shell.AbsentFacts(), nil
	}
	repo := persistence.NewPostgresFactsRepository(w.stores.Pool, clock.Now)
	facts, err := shell.NewFacts(shell.FactsDeps{
		Reader:   repo,
		Writer:   repo,
		Fetchers: w.table.factFetchers(),
		Lane:     BackgroundLane{},
		Breaker:  breaker,
		Tracker:  w.deps.Tracker,
		Now:      clock.Now,
		Settings: shell.FactsSettings{
			Timeout:      w.deps.Search.FactsTimeout,
			WriteTimeout: w.deps.Search.FactsWriteTimeout,
			QueueSize:    w.deps.Search.FactsQueueSize,
			FetchBudget:  w.deps.ProviderTimeout + w.deps.Search.FactsTimeout,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("build the facts service: %w", err)
	}
	return facts, nil
}

func newArtistService(t *providerTable, s storeSet, breaker *shell.CircuitBreaker, bg *background.Tracker, facts *shell.Facts, models *shell.ModelHolder) (*shell.GetArtistContentService, error) {
	anchoring, err := artistAnchoring(t.named(rowMusicBrainz), breaker)
	if err != nil {
		return nil, err
	}
	discographyTelemetry, err := shell.NewDiscographyTelemetry(s.Events, bg, clock.Now)
	if err != nil {
		return nil, fmt.Errorf("build the discography telemetry: %w", err)
	}
	r0, err := shell.NewGetArtistContentService(t.artistProviders(), t.albumProviders(), shell.SeedPathIdentity{}, anchoring, discographyTelemetry, breaker, facts, models)
	if err != nil {
		return r0, fmt.Errorf("new get artist content service: %w", err)
	}
	return r0, nil
}

func artistAnchoring(musicBrainz provider, breaker *shell.CircuitBreaker) (shell.Anchoring, error) {
	if musicBrainz.artistAnchor == nil {
		return shell.NoAnchoring{}, nil
	}
	r0, err := shell.NewMusicBrainzAnchoring(musicBrainz.artistAnchor, breaker)
	if err != nil {
		return r0, fmt.Errorf("new music brainz anchoring: %w", err)
	}
	return r0, nil
}

func newFeaturedArtists(t *providerTable) (*shell.FeaturedArtistResolver, error) {
	var mb shell.MBFeaturedSearcher = shell.NoMBFeatured{}
	if searcher := t.named(rowMusicBrainz).featuredSearch; searcher != nil {
		mb = searcher
	}
	var deezerLookup shell.DeezerFeaturedLookup = shell.NoDeezerFeatured{}
	if lookup := t.named(rowDeezer).trackFeatured; lookup != nil {
		deezerLookup = lookup
	}
	r0, err := shell.NewFeaturedArtistResolver(mb, deezerLookup)
	if err != nil {
		return r0, fmt.Errorf("new featured artist resolver: %w", err)
	}
	return r0, nil
}

func newEnrichment(t *providerTable, s storeSet, artwork ports.TaggingArtworkLookup) (handler.Enricher, error) {
	enricher := t.named(rowMusicBrainz).enrichment
	if enricher == nil {
		return handler.UnconfiguredEnrichment{}, nil
	}
	enrichmentCache, err := cache.NewRedisEnrichmentCache(s.Redis, s.Signal)
	if err != nil {
		return nil, fmt.Errorf("build the enrichment cache: %w", err)
	}
	r0, err := shell.NewEnrichmentService(enricher, artwork, enrichmentCache, enrichmentCache)
	if err != nil {
		return r0, fmt.Errorf("new enrichment service: %w", err)
	}
	return r0, nil
}

func newDetailEnrichers(t *providerTable, s storeSet) (handler.DetailEnrichers, error) {
	deezerRow := t.named(rowDeezer)
	deezerCache, err := cache.NewRedisDeezerEnrichmentCache(s.Redis, s.Signal)
	if err != nil {
		return handler.DetailEnrichers{}, fmt.Errorf("build the deezer enrichment cache: %w", err)
	}
	deezerEnrichment, err := shell.NewDeezerEnrichmentService(deezerRow.deezerDetails, deezerCache)
	if err != nil {
		return handler.DetailEnrichers{}, fmt.Errorf("build the deezer enrichment service: %w", err)
	}
	lyricsCache, err := cache.NewRedisDeezerLyricsCache(s.Redis, s.Signal)
	if err != nil {
		return handler.DetailEnrichers{}, fmt.Errorf("build the lyrics cache: %w", err)
	}
	lyrics, err := shell.NewLyricsService(deezerRow.lyrics, lyricsCache)
	if err != nil {
		return handler.DetailEnrichers{}, fmt.Errorf("build the lyrics service: %w", err)
	}
	return handler.DetailEnrichers{Deezer: deezerEnrichment, Lyrics: lyrics}, nil
}

type searchPlan struct {
	collaborators shell.Collaborators
	settings      shell.SearchSettings
	chosen        []string
}

func newSearchPlan() *searchPlan {
	return &searchPlan{collaborators: shell.AbsentCollaborators()}
}

func (p *searchPlan) choose(name string) {
	p.chosen = append(p.chosen, name)
}

func newSearchService(ctx context.Context, w wiring, breaker *shell.CircuitBreaker, facts *shell.Facts) (*shell.SearchService, error) {
	p := newSearchPlan()
	p.collaborators.Facts = facts
	if w.stores.Pool != nil {
		p.choose("facts")
	}
	planRanking(p, w.stores, w.models)
	planDeadline(p, w.deps.Search)
	if err := planArtworkAndRelated(p, w, breaker); err != nil {
		return nil, err
	}
	planFavorites(p, w.stores)
	if err := planResultCaches(p, w.deps.Search, w.stores); err != nil {
		return nil, err
	}
	planEnrichmentCaches(p, w.stores)
	planVocabulary(p, w.stores)
	if err := planRecording(p, w); err != nil {
		return nil, err
	}
	return w.namedSearchService(ctx, "discovery.search", p, breaker)
}

func newRankingOnlySearchService(ctx context.Context, w wiring) (*shell.SearchService, error) {
	p := newSearchPlan()
	planRanking(p, w.stores, w.models)
	planVocabulary(p, w.stores)
	return w.namedSearchService(ctx, "discovery.ranking_only_search", p, shell.NewCircuitBreaker(clock.Now))
}

func (w wiring) namedSearchService(ctx context.Context, message string, p *searchPlan, breaker *shell.CircuitBreaker) (*shell.SearchService, error) {
	w.deps.Logger.InfoContext(ctx, message, "options", strings.Join(p.chosen, ","))
	settings := p.settings
	settings.ProviderTimeouts = w.table.searchTimeouts()
	svc, err := shell.NewSearchService(w.deps.Tracker, w.table.searchProviders(), breaker, p.collaborators, settings)
	if err != nil {
		return nil, fmt.Errorf("build %s: %w", message, err)
	}
	return svc, nil
}

func planRanking(p *searchPlan, s storeSet, models *shell.ModelHolder) {
	p.settings.Models = models
	p.collaborators.History = s.History
	p.choose("history")
}

func planDeadline(p *searchPlan, settings SearchSettings) {
	if settings.Deadline > 0 {
		p.settings.Deadline = settings.Deadline
		p.choose("deadline")
	}
}

func planArtworkAndRelated(p *searchPlan, w wiring, breaker *shell.CircuitBreaker) error {
	filler, err := newArtworkFiller(w)
	if err != nil {
		return fmt.Errorf("build the artwork filler: %w", err)
	}
	p.collaborators.Artwork = filler
	p.choose("artwork")

	findRelated, err := newFindRelatedService(w.table, w.stores, breaker)
	if err != nil {
		return fmt.Errorf("build the find related service: %w", err)
	}
	p.collaborators.Related = findRelated
	p.choose("find_related")
	return nil
}

func newFindRelatedService(t *providerTable, s storeSet, breaker *shell.CircuitBreaker) (*shell.FindRelatedService, error) {
	similar := t.named(rowDeezer).similar
	library, err := shell.LibraryMatches(persistence.NewPostgresRelationshipQuerier(s.Pool))
	if err != nil {
		return nil, fmt.Errorf("build the library matches source: %w", err)
	}
	albumTracks, err := shell.AlbumTracksSource(similar, breaker)
	if err != nil {
		return nil, fmt.Errorf("build the album tracks source: %w", err)
	}
	artistAlbums, err := shell.ArtistAlbumsSource(similar, breaker)
	if err != nil {
		return nil, fmt.Errorf("build the artist albums source: %w", err)
	}
	r0, err := shell.NewFindRelatedService(clock.Now, library, albumTracks, artistAlbums)
	if err != nil {
		return r0, fmt.Errorf("new find related service: %w", err)
	}
	return r0, nil
}

func newArtworkFiller(w wiring) (*shell.ArtworkFiller, error) {
	s := w.stores
	if s.Redis == nil {
		return newPendingArtworkFiller(w)
	}
	artworkCache, err := cache.NewRedisArtworkCache(s.Redis, s.Signal)
	if err != nil {
		return nil, fmt.Errorf("build the artwork cache: %w", err)
	}
	enrichmentCache, err := cache.NewRedisEnrichmentCache(s.Redis, s.Signal)
	if err != nil {
		return nil, fmt.Errorf("build the enrichment cache: %w", err)
	}
	r0, err := shell.NewArtworkFiller(w.artwork, artworkCache, enrichmentCache, w.deps.Tracker)
	if err != nil {
		return r0, fmt.Errorf("new artwork filler: %w", err)
	}
	return r0, nil
}

func newPendingArtworkFiller(w wiring) (*shell.ArtworkFiller, error) {
	r0, err := shell.NewPendingFiller(w.deps.Tracker)
	if err != nil {
		return r0, fmt.Errorf("new pending filler: %w", err)
	}
	return r0, nil
}

func planFavorites(p *searchPlan, s storeSet) {
	if s.Pool != nil {
		p.collaborators.Favorites = persistence.NewPostgresFavoritesRepository(s.Pool)
		p.choose("favorites")
	}
}

func planResultCaches(p *searchPlan, settings SearchSettings, s storeSet) error {
	if s.Redis == nil {
		return nil
	}
	results, err := cache.NewRedisResultCache(s.Redis, s.Signal)
	if err != nil {
		return fmt.Errorf("build the result cache: %w", err)
	}
	p.collaborators.ResultCache = results
	p.choose("result_cache")
	providers, err := cache.NewRedisProviderResultCache(s.Redis, s.Signal, settings.ProviderCacheTTL)
	if err != nil {
		return fmt.Errorf("build the provider result cache: %w", err)
	}
	p.collaborators.ProviderCache = providers
	p.choose("provider_result_cache")
	slates, err := cache.NewRedisHeldSlateCache(s.Redis, s.Signal)
	if err != nil {
		return fmt.Errorf("build the held slate cache: %w", err)
	}
	p.collaborators.HeldSlates = slates
	p.choose("held_slate_cache")
	return nil
}

func planEnrichmentCaches(p *searchPlan, s storeSet) {
	if s.Redis == nil {
		return
	}
	p.choose("artwork_cache")
	p.choose("mbid_index")
}

func planVocabulary(p *searchPlan, s storeSet) {
	if s.SpellingHints == nil {
		return
	}
	p.collaborators.Vocabulary = s.SpellingHints
	p.choose("vocabulary")
}

func planRecording(p *searchPlan, w wiring) error {
	p.collaborators.Events = w.stores.Events
	p.choose("event_store")
	p.collaborators.Activity = w.deps.Activity
	p.choose("activity")
	return nil
}

type unreleasedServices struct {
	lookup  handler.UnreleasedReader
	refresh *shell.UnreleasedService
}

func newUnreleasedServices(ctx context.Context, d Deps, t *providerTable, s storeSet, artists *shell.GetArtistContentService) (unreleasedServices, error) {
	songs, lists := t.named(rowGenius).unreleasedSongs, t.named(rowTrackers).unreleasedLists
	if songs == nil && lists == nil {
		return unreleasedServices{lookup: handler.NoUnreleased{}}, nil
	}
	var geniusSongs ports.GeniusSongCatalog = shell.NoGenius{}
	if songs != nil {
		geniusSongs = songs
	}
	var trackers ports.TrackerSongs = shell.NoTrackers{}
	if lists != nil {
		trackers = lists
	}
	storage, backend, refreshes, err := unreleasedStorage(ctx, d, s)
	if err != nil {
		return unreleasedServices{}, err
	}
	lookup, err := shell.NewUnreleasedService(geniusSongs, artists, d.Unreleased.Tuning, shell.Wiring{
		Trackers: trackers,
		Storage:  storage,
		Backend:  backend,
		Shutdown: d.Shutdown,
		Jobs:     d.Background,
		Timer:    clock.NewTimer,
		Now:      clock.Now,
	})
	if err != nil {
		return unreleasedServices{}, fmt.Errorf("build the unreleased service: %w", err)
	}
	if refreshes {
		return unreleasedServices{lookup: lookup, refresh: lookup}, nil
	}
	return unreleasedServices{lookup: lookup}, nil
}

func unreleasedStorage(ctx context.Context, d Deps, s storeSet) (shell.Storage, shell.Background, bool, error) {
	if store := unreleasedStore(ctx, d, s); store != nil {
		return storedUnreleasedStorage(store)
	}
	unreleasedCache, err := cache.NewRedisUnreleasedCache(s.Redis, s.Signal)
	if err != nil {
		return nil, nil, false, fmt.Errorf("build the unreleased cache: %w", err)
	}
	storage, err := shell.NewCachedStorage(unreleasedCache)
	if err != nil {
		return nil, nil, false, fmt.Errorf("build the unreleased cache storage: %w", err)
	}
	return storage, shell.NoBackground{}, false, nil
}

func storedUnreleasedStorage(store ports.UnreleasedStore) (shell.Storage, shell.Background, bool, error) {
	storage, err := shell.NewStoredStorage(store)
	if err != nil {
		return nil, nil, false, fmt.Errorf("build the unreleased store storage: %w", err)
	}
	return storage, storage, true, nil
}

func unreleasedStore(ctx context.Context, d Deps, s storeSet) ports.UnreleasedStore {
	if d.Unreleased.ServeFromCache {
		return nil
	}
	if s.Pool == nil {
		d.Logger.WarnContext(ctx, "unreleased.store_unavailable_using_cache", "reason", "no database pool")
		return nil
	}
	return persistence.NewPostgresUnreleasedStore(s.Pool)
}
