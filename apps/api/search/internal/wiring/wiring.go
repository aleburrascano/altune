package wiring

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/musicbrainz"
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/ports"
	shellalbum "altune/api/search/internal/shell/album"
	shellevent "altune/api/search/internal/shell/event"
	shellfavorite "altune/api/search/internal/shell/favorite"
	"altune/api/search/internal/shell/find"
	shellhistory "altune/api/search/internal/shell/history"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/resilience"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	goredis "github.com/redis/go-redis/v9"
)

type Deps struct {
	Background       *background.Tracker
	Logger           *slog.Logger
	Transport        http.RoundTripper
	CatalogTransport http.RoundTripper
	ProviderTimeout  time.Duration
	Pool             persistence.Database
	Redis            *goredis.Client
	CacheOps         *telemetry.LabeledCounter
	Activity         ports.ActivityFeed
	ClientEvents     handler.ClientEventSink
	Providers        ProviderSettings
	Search           SearchSettings
	RateLimits       handler.DiscoveryRateLimits
	Replay           bool
}

type ProviderSettings struct {
	MusicBrainzUserAgent string
	MusicBrainzToken     string
	GeniusAccessToken    string
	GoogleSheetsAPIKey   string
	TrackerHubSheetID    string
}

type SearchSettings struct {
	StoreRead  time.Duration
	StoreWrite time.Duration
}

var (
	errDepsMissing        = errors.New("discovery: deps are missing")
	errProviderTimeoutLow = errors.New("discovery: ProviderTimeout")
)

func (d Deps) validate() error {
	var missing []string
	for _, handle := range []struct {
		name    string
		missing bool
	}{
		{"Background", d.Background == nil},
		{"Logger", d.Logger == nil},
		{"Activity", d.Activity == nil},
		{"ClientEvents", d.ClientEvents == nil},
		{"Transport", d.Transport == nil},
		{"CacheOps", d.CacheOps == nil},
		{"ProviderTimeout", d.ProviderTimeout <= 0},
	} {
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

type recordingAuthority interface {
	RecordingsByISRC(ctx context.Context, isrc string) ([]ports.ISRCRecording, error)
	RecordingByMBID(ctx context.Context, mbid string) (ports.MusicBrainzRecording, bool, error)
	WorkRecordings(ctx context.Context, recordingMBID string) ([]ports.MusicBrainzWorkRecording, error)
	RecordingDetail(ctx context.Context, mbid string) (ports.MusicBrainzRecordingDetail, bool, error)
}

type Module struct {
	live            liveHandlers
	parts           searchParts
	authFailure     *handler.AuthFailureHandler
	Tracks          *find.Tracks
	Recordings      recordingAuthority
	events          ports.EventRetention
	erasers         []ports.DeletedUserDataEraser
	store           storeParts
	mirror          catalogParts
	unreleasedBuild unreleasedParts
}

func (m *Module) HasStoreFill() bool { return m.store.filler != nil }

func (m *Module) FillStore(ctx context.Context) error { return m.store.fill(ctx) }

func (m *Module) HasCatalogLoad() bool { return m.mirror.loader != nil }

func (m *Module) LoadCatalog(ctx context.Context) error { return m.mirror.load(ctx) }

func (m *Module) HasCatalogFeed() bool { return m.mirror.feed != nil }

func (m *Module) FeedCatalog(ctx context.Context) error { return m.mirror.run(ctx) }

func (m *Module) HasUnreleasedBuild() bool { return m.unreleasedBuild.worker != nil }

func (m *Module) BuildUnreleased(ctx context.Context) error { return m.unreleasedBuild.build(ctx) }

func (m *Module) PruneEvents(ctx context.Context) error {
	return shellevent.Prune(m.events, clock.Now)(ctx)
}

func (m *Module) EraseDeletedUserData(ctx context.Context) error {
	if err := shellevent.EraseDeletedIdentities(ctx, m.erasers); err != nil {
		return fmt.Errorf("erase discovery rows of deleted identities: %w", err)
	}
	return nil
}

func (m *Module) Routes() handler.Routes {
	return handler.NewRoutes(handler.Parts{
		Find: m.live.find, Artist: m.live.artist, Album: m.live.album, Unreleased: m.unreleasedBuild.handler,
		History: m.parts.history, Favorite: m.parts.favorite, Event: m.parts.event,
	})
}

func (m *Module) PublicRoutes(r chi.Router) {
	m.authFailure.Mount(r)
}

func (m *Module) AttachOwnership(owned ports.OwnedTrackLister) error {
	if err := m.live.library.Attach(shellalbum.NewOwnershipReader(owned)); err != nil {
		return fmt.Errorf("attach ownership: %w", err)
	}
	return nil
}

func New(ctx context.Context, d Deps) (*Module, error) {
	if err := d.validate(); err != nil {
		return nil, fmt.Errorf("set up discovery: %w", err)
	}
	events := persistence.NewPostgresEventStore(d.Pool, clock.Now)
	history := persistence.NewPostgresSearchHistoryRepository(d.Pool)
	favorites := persistence.NewPostgresFavoritesRepository(d.Pool)
	recorder, err := shellevent.NewRecorder(events, d.Activity, clock.Now)
	if err != nil {
		return nil, fmt.Errorf("build the event recorder: %w", err)
	}
	parts, err := newSearchParts(d, history, favorites, recorder)
	if err != nil {
		return nil, err
	}
	authFailure, err := handler.NewAuthFailureHandler(recorder, d.RateLimits.AuthFailure, clock.Now)
	if err != nil {
		return nil, fmt.Errorf("build the auth failure handler: %w", err)
	}
	stored, err := newStoreParts(d)
	if err != nil {
		return nil, err
	}
	mirror, err := newCatalogParts(d)
	if err != nil {
		return nil, err
	}
	live, err := newLiveHandlers(d, stored.memory, events)
	if err != nil {
		return nil, err
	}
	unreleasedBuild, err := newUnreleasedParts(d, live.library)
	if err != nil {
		return nil, err
	}
	module := &Module{
		live:            live,
		parts:           parts,
		authFailure:     authFailure,
		Tracks:          live.tracks,
		events:          events,
		erasers:         []ports.DeletedUserDataEraser{history, favorites, events},
		store:           stored,
		mirror:          mirror,
		unreleasedBuild: unreleasedBuild,
	}
	if d.Providers.MusicBrainzUserAgent != "" {
		module.Recordings = newRecordings(d)
	}
	d.Logger.InfoContext(ctx, "search.wired", slog.Bool("recordings", module.Recordings != nil), slog.Bool("unreleased_build", unreleasedBuild.worker != nil))
	return module, nil
}

func newSearchParts(d Deps, history *persistence.PostgresSearchHistoryRepository, favorites *persistence.PostgresFavoritesRepository, recorder *shellevent.Recorder) (searchParts, error) {
	record, err := shellhistory.NewRecorder(history, clock.Now, ids.Real)
	if err != nil {
		return searchParts{}, fmt.Errorf("build the history recorder: %w", err)
	}
	list, err := shellhistory.NewLister(history)
	if err != nil {
		return searchParts{}, fmt.Errorf("build the history list service: %w", err)
	}
	clearer, err := shellhistory.NewClearer(history, clock.Now)
	if err != nil {
		return searchParts{}, fmt.Errorf("build the clear-history service: %w", err)
	}
	favorite, err := shellfavorite.New(favorites)
	if err != nil {
		return searchParts{}, fmt.Errorf("build the favorites service: %w", err)
	}
	return newSearchHandlers(d, handler.HistoryServices{List: list, Record: record, Clear: clearer}, favorite, recorder)
}

func newRecordings(d Deps) recordingAuthority {
	client := outbound.MustNewClient("search-providers", outbound.Policy{Timeout: d.ProviderTimeout, Retry: outbound.RetryByTransport, Breaker: outbound.BreakerNone}, d.Transport)
	return musicbrainz.NewMusicBrainzAdapter(client, d.Providers.MusicBrainzUserAgent)
}
