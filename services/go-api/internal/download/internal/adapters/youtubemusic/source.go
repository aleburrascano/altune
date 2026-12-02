package youtubemusic

import (
	"altune/go-api/internal/download/internal/adapters/ytmsearch"
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/download/internal/ports"
	"altune/go-api/internal/shared/logging"
	"context"
	"fmt"
	"log/slog"
)

const (
	SourceName  domain.SourceName = "ytmusic"
	identityKey                   = domain.ProviderYouTube
)

type audioFetcher interface {
	Download(ctx context.Context, url string, outDir string) (domain.FetchedAudio, error)
}

type videoLookup interface {
	Watch(ctx context.Context, videoID string) (ytmsearch.Watch, error)
}

var _ ports.AudioSource = (*Source)(nil)

type Source struct {
	fetcher audioFetcher
	lookup  videoLookup
}

func NewSource(fetcher audioFetcher, lookup videoLookup) *Source {
	return &Source{fetcher: fetcher, lookup: lookup}
}

func (s *Source) Name() domain.SourceName { return SourceName }

func (s *Source) Find(ctx context.Context, req domain.FindRequest) ([]domain.AudioCandidate, error) {
	videoID, fromCatalogPin := pinnedVideoID(req)
	if videoID == "" {
		return nil, nil
	}
	if !domain.IsYouTubeVideoID(videoID) {
		slog.WarnContext(ctx, "acquisition.ytmusic_video_id_rejected",
			"video_id", videoID, "title", req.Title)
		return nil, nil
	}

	slog.InfoContext(ctx, "acquisition.ytmusic_resolved",
		"video_id", videoID, "title", req.Title)

	return []domain.AudioCandidate{s.pinnedCandidate(ctx, videoID, fromCatalogPin)}, nil
}

func pinnedVideoID(req domain.FindRequest) (videoID string, fromCatalogPin bool) {
	for _, pin := range req.CatalogSources {
		if pin.Provider == string(identityKey) && pin.ExternalID != "" {
			return string(pin.ExternalID), true
		}
	}
	resolved, _ := req.Identity.SourceFor(identityKey)
	return string(resolved.ExternalID), false
}

func (s *Source) pinnedCandidate(ctx context.Context, videoID string, fromCatalogPin bool) domain.AudioCandidate {
	return CandidateForWatch(videoID, s.observe(ctx, videoID), fromCatalogPin)
}

func CandidateForWatch(videoID string, observed ytmsearch.Watch, pinned bool) domain.AudioCandidate {
	resolved := pinned || isCatalogVideo(observed.Type)
	kind := domain.KindUpload
	if resolved {
		kind = resolvedKind(observed.Type)
	}
	return domain.AudioCandidate{
		Title:       observed.Title,
		Artists:     observed.Artists,
		Explicit:    observed.Explicit,
		URL:         domain.YouTubeMusicWatchURL(videoID),
		Categories:  []string{"Music"},
		Kind:        kind,
		ObservedOMV: observed.Type == ytmsearch.VideoTypeOfficialVideo,
	}
}

func isCatalogVideo(videoType ytmsearch.VideoType) bool {
	return videoType == ytmsearch.VideoTypeAudioOnly || videoType == ytmsearch.VideoTypeOfficialVideo
}

func resolvedKind(videoType ytmsearch.VideoType) domain.CandidateKind {
	if videoType == ytmsearch.VideoTypeAudioOnly {
		return domain.KindArtTrack
	}
	return domain.KindPinnedVideo
}

func (s *Source) observe(ctx context.Context, videoID string) ytmsearch.Watch {
	watch, err := s.lookup.Watch(ctx, videoID)
	if err != nil {
		slog.WarnContext(ctx, "acquisition.ytmusic_lookup_failed", "video_id", videoID, logging.KeyError, err)
		return ytmsearch.Watch{}
	}
	return watch
}

func (s *Source) Fetch(ctx context.Context, candidate domain.AudioCandidate, outDir string) (domain.FetchedAudio, error) {
	r0, err := s.fetcher.Download(ctx, candidate.URL, outDir)
	if err != nil {
		return r0, fmt.Errorf("download audio: %w", err)
	}
	return r0, nil
}
