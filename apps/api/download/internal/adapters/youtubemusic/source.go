package youtubemusic

import (
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/adapters/youtube"
	"altune/api/download/internal/adapters/ytmsearch"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
)

const (
	SourceName  core.SourceName = "ytmusic"
	identityKey                 = youtube.Provider
)

type audioFetcher interface {
	Download(ctx context.Context, url string, outDir string) (core.FetchedAudio, error)
}

type videoLookup interface {
	Watch(ctx context.Context, videoID youtube.VideoID) (ytmsearch.Watch, error)
}

var _ ports.AudioSource = (*Source)(nil)

type Source struct {
	fetcher audioFetcher
	lookup  videoLookup
}

func NewSource(fetcher audioFetcher, lookup videoLookup) *Source {
	return &Source{fetcher: fetcher, lookup: lookup}
}

func (s *Source) Name() core.SourceName { return SourceName }

func (s *Source) Find(ctx context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	videoID, fromCatalogPin := pinnedVideoID(req)
	if videoID == "" {
		return nil, nil
	}
	if !videoID.IsValid() {
		slog.WarnContext(ctx, "acquisition.ytmusic_video_id_rejected",
			"video_id", string(videoID), "title", req.Title)
		return nil, nil
	}

	slog.InfoContext(ctx, "acquisition.ytmusic_resolved",
		"video_id", string(videoID), "title", req.Title)

	return []core.AudioCandidate{s.pinnedCandidate(ctx, videoID, fromCatalogPin)}, nil
}

func pinnedVideoID(req core.FindRequest) (videoID youtube.VideoID, fromCatalogPin bool) {
	for _, pin := range req.CatalogSources {
		if pin.Provider == string(identityKey) && pin.ExternalID != "" {
			return youtube.VideoID(pin.ExternalID), true
		}
	}
	resolved, _ := req.Identity.SourceFor(identityKey)
	return youtube.VideoID(resolved.ExternalID), false
}

func (s *Source) pinnedCandidate(ctx context.Context, videoID youtube.VideoID, fromCatalogPin bool) core.AudioCandidate {
	return CandidateForWatch(videoID, s.observe(ctx, videoID), fromCatalogPin)
}

func CandidateForWatch(videoID youtube.VideoID, observed ytmsearch.Watch, pinned bool) core.AudioCandidate {
	resolved := pinned || isCatalogVideo(observed.Type)
	kind := core.KindUpload
	if resolved {
		kind = resolvedKind(observed.Type)
	}
	return core.AudioCandidate{
		Title:                 observed.Title,
		Artists:               observed.Artists,
		Explicit:              observed.Explicit,
		URL:                   videoID.MusicWatchURL(),
		SourceKey:             sourcekey.Of(videoID.MusicWatchURL()),
		Categories:            []string{"Music"},
		Kind:                  kind,
		ObservedOfficialVideo: observed.Type == ytmsearch.VideoTypeOfficialVideo,
	}
}

func isCatalogVideo(videoType ytmsearch.VideoType) bool {
	return videoType == ytmsearch.VideoTypeAudioOnly || videoType == ytmsearch.VideoTypeOfficialVideo
}

func resolvedKind(videoType ytmsearch.VideoType) core.CandidateKind {
	if videoType == ytmsearch.VideoTypeAudioOnly {
		return core.KindOfficialAudio
	}
	return core.KindPinnedVideo
}

func (s *Source) observe(ctx context.Context, videoID youtube.VideoID) ytmsearch.Watch {
	watch, err := s.lookup.Watch(ctx, videoID)
	if err != nil {
		slog.WarnContext(ctx, "acquisition.ytmusic_lookup_failed", "video_id", string(videoID), logging.KeyError, err)
		return ytmsearch.Watch{}
	}
	return watch
}

func (s *Source) Fetch(ctx context.Context, candidate core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	r0, err := s.fetcher.Download(ctx, candidate.URL, outDir)
	if err != nil {
		return r0, fmt.Errorf("download audio: %w", err)
	}
	return r0, nil
}
