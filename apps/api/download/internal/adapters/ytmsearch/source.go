package ytmsearch

import (
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/music"
	"context"
	"fmt"
	"log/slog"
	"math"
)

const SourceName core.SourceName = "ytmsearch"

const topResults = 5

type songSearch interface {
	SearchSongs(ctx context.Context, query string) ([]Song, error)
}

type audioDownloader interface {
	Download(ctx context.Context, url string, outDir string) (core.FetchedAudio, error)
}

var _ ports.AudioSource = (*Source)(nil)

type Source struct {
	search     songSearch
	downloader audioDownloader
}

func NewSource(search songSearch, downloader audioDownloader) *Source {
	return &Source{search: search, downloader: downloader}
}

func (s *Source) Name() core.SourceName { return SourceName }

func (s *Source) Find(ctx context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	if req.Title == "" || req.Artist == "" {
		return nil, nil
	}
	songs, err := s.search.SearchSongs(ctx, req.Title+" "+req.Artist)
	if err != nil {
		return nil, fmt.Errorf("ytmsearch songs: %w", err)
	}
	hit, ok := strongHit(songs, req)
	if !ok {
		slog.InfoContext(ctx, "acquisition.ytmsearch_no_strong_hit", "title", req.Title, "results", len(songs))
		return nil, nil
	}
	slog.InfoContext(ctx, "acquisition.ytmsearch_strong_hit",
		"video_id", string(hit.VideoID), "title", req.Title, "explicit", hit.Explicit)
	return []core.AudioCandidate{CandidateFor(hit)}, nil
}

func CandidateFor(hit Song) core.AudioCandidate {
	return core.AudioCandidate{
		Title:     hit.Title,
		Duration:  hit.Duration,
		URL:       hit.VideoID.MusicWatchURL(),
		SourceKey: sourcekey.Of(hit.VideoID.MusicWatchURL()),
		Explicit:  hit.Explicit,
		Artists:   hit.Artists,
		Album:     hit.Album,
		Kind:      core.KindOfficialAudio,
	}
}

func (s *Source) Fetch(ctx context.Context, candidate core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	r0, err := s.downloader.Download(ctx, candidate.URL, outDir)
	if err != nil {
		return r0, fmt.Errorf("download audio: %w", err)
	}
	return r0, nil
}

func strongHit(songs []Song, req core.FindRequest) (Song, bool) {
	var best Song
	found := false
	for _, song := range songs[:min(len(songs), topResults)] {
		if !song.VideoID.IsValid() || !matches(song, req) {
			continue
		}
		if !found || better(song, best, req) {
			best, found = song, true
		}
	}
	return best, found
}

func better(song, best Song, req core.FindRequest) bool {
	if song.Explicit != best.Explicit {
		return song.Explicit == core.PrefersExplicit(req.CatalogExplicit)
	}
	if onAlbum, bestOnAlbum := onCatalogAlbum(song, req), onCatalogAlbum(best, req); onAlbum != bestOnAlbum {
		return onAlbum
	}
	return req.Duration.Known() && lengthGap(song, req.Duration) < lengthGap(best, req.Duration)
}

func onCatalogAlbum(song Song, req core.FindRequest) bool {
	return req.Album != "" && music.NormalizeForMatch(song.Album) == music.NormalizeForMatch(req.Album)
}

func lengthGap(song Song, savedLength music.TrackLength) float64 {
	return math.Abs(song.Duration.Seconds() - savedLength.Seconds())
}

func matches(song Song, req core.FindRequest) bool {
	return song.Type == VideoTypeAudioOnly &&
		comparableTitle(song.Title) == comparableTitle(req.Title) &&
		core.Credits(song.Artists, req.Artist)
}

func CreditsArtist(artists []string, artist string) bool { return core.Credits(artists, artist) }

func comparableTitle(title string) string {
	return music.ExactTitleIdentityKey(core.CreditBrackets.ReplaceAllString(title, ""))
}
