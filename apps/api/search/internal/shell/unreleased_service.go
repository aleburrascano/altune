package shell

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"
)

const CurrentBuildVersion = 8

type UnreleasedConfig struct {
	MaxPages          int
	MaxDetails        int
	DetailConcurrency int
	TTL               time.Duration
	EmptyTTL          time.Duration
	Wait              time.Duration
	JobTimeout        time.Duration
}

type UnreleasedService struct {
	builder *songBuilder
	runner  *jobRunner
	storage Storage
	backend Background
	cfg     UnreleasedConfig
	now     clock.Func
}

type NoUnreleasedCache struct{}

func (NoUnreleasedCache) Get(context.Context, core.Provider, string, string) ([]core.UnreleasedSong, bool) {
	return nil, false
}

func (NoUnreleasedCache) Set(context.Context, core.Provider, string, string, []core.UnreleasedSong, time.Duration) error {
	return nil
}

type NoGenius struct{}

func (NoGenius) FindArtistID(context.Context, string, []string) (int, bool, error) {
	return 0, false, core.ErrSourceNotConfigured
}

func (NoGenius) ArtistSongs(context.Context, int, int) ([]core.UnreleasedSong, error) {
	return nil, core.ErrSourceNotConfigured
}

func (NoGenius) SongDetail(context.Context, int) (core.GeniusSongDetail, error) {
	return core.GeniusSongDetail{}, core.ErrSourceNotConfigured
}

type Wiring struct {
	Trackers ports.TrackerSongs
	Storage  Storage
	Backend  Background
	Shutdown <-chan struct{}
	Jobs     *background.Tracker
	Timer    clock.TimerFunc
	Now      clock.Func
}

func NewUnreleasedService(genius ports.GeniusSongCatalog, catalog ports.ArtistCatalogTitles, cfg UnreleasedConfig, w Wiring) (*UnreleasedService, error) {
	for name, missing := range map[string]bool{
		core.ProviderGenius.String(): genius == nil,
		"catalog":                    catalog == nil,
		"trackers":                   w.Trackers == nil,
		"storage":                    w.Storage == nil,
		"backend":                    w.Backend == nil,
		"jobs":                       w.Jobs == nil,
		"now":                        w.Now == nil,
	} {
		if missing {
			return nil, fmt.Errorf("%w: %s is nil", core.ErrUnreleasedCollaboratorRequired, name)
		}
	}
	if cfg.Wait > 0 && w.Timer == nil {
		return nil, fmt.Errorf("%w: a Wait needs a timer", core.ErrUnreleasedCollaboratorRequired)
	}
	return &UnreleasedService{
		builder: &songBuilder{genius: genius, trackers: w.Trackers, catalog: catalog, cfg: cfg},
		runner:  newJobRunner(cfg, w),
		now:     w.Now,
		storage: w.Storage,
		backend: w.Backend,
		cfg:     cfg,
	}, nil
}

func (s *UnreleasedService) Rebuild(ctx context.Context, key ports.UnreleasedArtistKey, artistName string, known map[core.Provider]string) ([]core.UnreleasedSong, error) {
	startedAt := s.now()
	songs, complete, err := s.builder.build(ctx, key.Provider, key.ExternalID, strings.TrimSpace(artistName), known)
	if err != nil {
		return nil, err
	}
	s.backend.persist(ctx, key, songs, complete, startedAt)
	return songs, nil
}

func (s *UnreleasedService) List(ctx context.Context, provider core.Provider, externalID, artistName string, known map[core.Provider]string) ([]core.UnreleasedSong, error) {
	artistName = strings.TrimSpace(artistName)
	if artistName == "" {
		return []core.UnreleasedSong{}, nil
	}
	return s.storage.list(ctx, s, provider, externalID, artistName, known)
}

func (s *UnreleasedService) cacheTTL(songs []core.UnreleasedSong) time.Duration {
	if len(songs) == 0 {
		return s.cfg.EmptyTTL
	}
	return s.cfg.TTL
}

func (s *UnreleasedService) Lookup(ctx context.Context, provider core.Provider, externalID, artistName string, known map[core.Provider]string) (Lookup, error) {
	artistName = strings.TrimSpace(artistName)
	if artistName == "" {
		return Lookup{Songs: []core.UnreleasedSong{}}, nil
	}
	return s.storage.lookup(ctx, s, provider, externalID, artistName, known)
}

type ArtistToRefresh struct {
	Provider   core.Provider
	ExternalID string
	Name       string
	Known      map[core.Provider]string
}

func (s *UnreleasedService) Warm(ctx context.Context, artists []ArtistToRefresh) {
	s.backend.warm(ctx, s, artists)
}

func (s *UnreleasedService) RefreshDue(ctx context.Context, now time.Time, limit int) error {
	due, err := s.backend.due(ctx, now, limit)
	if err != nil {
		return err
	}
	for _, artist := range due[:min(len(due), max(limit, 0))] {
		if _, err := s.Rebuild(ctx, artist.Key, artist.Name, artist.KnownIDs); err != nil {
			slog.WarnContext(ctx, "unreleased.refresh_build_failed", "provider", artist.Key.Provider, "external_id", artist.Key.ExternalID, logging.KeyError, err)
		}
	}
	return nil
}

const (
	MinSearchRunes = 2
	SearchLimit    = 20
)

func (s *UnreleasedService) Search(ctx context.Context, query string) ([]ports.UnreleasedHit, error) {
	query = strings.TrimSpace(query)
	if utf8.RuneCountInString(query) < MinSearchRunes {
		return []ports.UnreleasedHit{}, nil
	}
	return s.backend.search(ctx, query)
}
