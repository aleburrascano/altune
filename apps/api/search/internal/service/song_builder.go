package service

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/parallel"
	"cmp"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
)

type songBuilder struct {
	genius   ports.GeniusSongCatalog
	trackers ports.TrackerSongs
	catalog  ports.ArtistCatalogTitles
	cfg      UnreleasedConfig
}

func (s *songBuilder) build(ctx context.Context, provider domain.Provider, externalID, artistName string, known map[domain.Provider]string) ([]domain.UnreleasedSong, bool, error) {
	titles, err := s.catalog.CatalogTitles(ctx, provider, externalID, known)
	catalogComplete := !errors.Is(err, domain.ErrPartialCatalog)
	if err != nil && catalogComplete {
		return nil, false, err
	}
	combined, err := combineSources(s.geniusResult(ctx, artistName, titles), s.trackerResult(ctx, artistName, titles))
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, false, ctxErr
	}
	complete := catalogComplete && combined.complete
	if err == nil {
		logCoverage(ctx, provider, externalID, artistName, combined.songs, complete, combined.nonSongDropped)
	}
	return combined.songs, complete, err
}

func (s *songBuilder) unreleasedSongs(ctx context.Context, artistID int, catalogTitles []string) ([]domain.UnreleasedSong, bool, error) {
	songs, err := s.genius.ArtistSongs(ctx, artistID, s.cfg.MaxPages)
	if err != nil {
		return nil, false, err
	}
	candidates := withoutCatalogMatches(withoutTranslations(songs), catalogTitles)
	details, complete, err := s.lookUpDetails(ctx, candidates)
	if err != nil {
		return nil, false, err
	}
	return withoutReleasedEvidence(candidates, details, albumKeys(catalogTitles)), complete, nil
}

func withoutCatalogMatches(songs []domain.UnreleasedSong, catalogTitles []string) []domain.UnreleasedSong {
	released := make(map[string]struct{}, len(catalogTitles))
	for _, title := range catalogTitles {
		released[titleKey(title)] = struct{}{}
	}
	kept := make([]domain.UnreleasedSong, 0, len(songs))
	for _, song := range songs {
		if _, isReleased := released[titleKey(song.Title)]; !isReleased {
			kept = append(kept, song)
		}
	}
	return kept
}

func albumKeys(catalogTitles []string) map[string]struct{} {
	keys := make(map[string]struct{}, len(catalogTitles))
	for _, title := range catalogTitles {
		keys[music.ExactTitleIdentityKey(title)] = struct{}{}
	}
	return keys
}

type lookedUpDetail struct {
	detail domain.GeniusSongDetail
	found  bool
}

func (s *songBuilder) lookUpDetails(ctx context.Context, songs []domain.UnreleasedSong) (details []lookedUpDetail, complete bool, err error) {
	details = make([]lookedUpDetail, len(songs))
	g := parallel.New("unreleased.detail_lookup_panic", max(s.cfg.DetailConcurrency, 1))
	looked := max(min(len(songs), s.cfg.MaxDetails), 0)
	for i := range looked {
		g.Go(ctx, func() { details[i] = s.lookUpDetail(ctx, songs[i]) })
	}
	panicked := g.Wait()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, false, ctxErr
	}
	complete = panicked == nil && !slices.ContainsFunc(details[:looked], func(d lookedUpDetail) bool { return !d.found })
	return details, complete, nil
}

func (s *songBuilder) lookUpDetail(ctx context.Context, song domain.UnreleasedSong) lookedUpDetail {
	detail, err := s.genius.SongDetail(ctx, int(song.GeniusID))
	if err != nil {
		slog.WarnContext(ctx, "unreleased.media_lookup_failed", "genius_id", song.GeniusID, logging.KeyError, err)
		return lookedUpDetail{}
	}
	return lookedUpDetail{detail: detail, found: true}
}

func withoutReleasedEvidence(songs []domain.UnreleasedSong, details []lookedUpDetail, catalogAlbums map[string]struct{}) []domain.UnreleasedSong {
	kept := make([]domain.UnreleasedSong, 0, len(songs))
	for i, song := range songs {
		if details[i].found && isReleasedPerGenius(details[i].detail, catalogAlbums) {
			continue
		}
		if details[i].found {
			hasMedia := details[i].detail.HasMedia
			song.HasMedia = &hasMedia
			song.AudioLinks = details[i].detail.AudioLinks
			song.CoverURL = cmp.Or(song.CoverURL, details[i].detail.AlbumCoverURL)
		}
		kept = append(kept, song)
	}
	return kept
}

func isReleasedPerGenius(detail domain.GeniusSongDetail, catalogAlbums map[string]struct{}) bool {
	return detail.OnStreamingSite || isCatalogAlbum(detail.AlbumTitle, catalogAlbums)
}

func isCatalogAlbum(albumTitle string, catalogAlbums map[string]struct{}) bool {
	key := music.ExactTitleIdentityKey(albumTitle)
	if key == "" || strings.HasPrefix(key, "unreleased") {
		return false
	}
	_, ok := catalogAlbums[key]
	return ok
}

func (s *songBuilder) trackerResult(ctx context.Context, artistName string, catalogTitles []string) sourceResult {
	songs, err := s.trackers.ArtistSongs(ctx, artistName)
	if errors.Is(err, domain.ErrSourceNotConfigured) {
		return sourceResult{complete: true}
	}
	if errors.Is(err, domain.ErrTrackerPartial) {
		slog.WarnContext(ctx, "trackers.partial", logging.KeyError, err)
		return sourceResult{songs: withoutReleasedVersions(songs, catalogTitles), used: true}
	}
	if err != nil {
		slog.WarnContext(ctx, "trackers.fetch_failed", logging.KeyError, err)
		return sourceResult{used: true, err: err}
	}
	return sourceResult{songs: withoutReleasedVersions(songs, catalogTitles), complete: true, used: true}
}

func (s *songBuilder) geniusResult(ctx context.Context, artistName string, catalogTitles []string) sourceResult {
	artistID, found, err := s.genius.FindArtistID(ctx, artistName, catalogTitles)
	if errors.Is(err, domain.ErrSourceNotConfigured) {
		return sourceResult{}
	}
	if err != nil {
		slog.WarnContext(ctx, "unreleased.genius_failed", logging.KeyError, err)
		return sourceResult{used: true, err: err}
	}
	if !found {
		return sourceResult{songs: []domain.UnreleasedSong{}, complete: true, used: true}
	}
	songs, complete, err := s.unreleasedSongs(ctx, artistID, catalogTitles)
	return sourceResult{songs: songs, complete: complete, used: true, err: err}
}
