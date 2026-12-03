package fakesources

import (
	"altune/go-api/internal/download/internal/adapters/ytdlp"
	"altune/go-api/internal/download/internal/adapters/ytmsearch"
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/download/internal/ports"
	"altune/go-api/internal/shared/music"
	"bytes"
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

const (
	SourceName       domain.SourceName = "fixture"
	UploadSourceName domain.SourceName = "fixture-upload"
	ArtTrackURL                        = "https://fixture.invalid/art-track.mp3"
	UploadURL                          = "https://fixture.invalid/upload.mp3"
	uploadChannel                      = "Fixture Uploads"
	unknownLength                      = 180
	clipSeconds                        = 1.032
	maxClipRepeats                     = 1200
	fetchedName                        = "fixture.mp3"
)

var _ ports.AudioSource = (*Source)(nil)

type Source struct {
	name domain.SourceName
	emit func(domain.FindRequest) domain.AudioCandidate
	clip []byte
}

func NewArtTrackSource(clip []byte) *Source {
	return &Source{name: SourceName, emit: artTrackCandidate, clip: clip}
}

func NewUploadSource(clip []byte) *Source {
	return &Source{name: UploadSourceName, emit: uploadCandidate, clip: clip}
}

func (s *Source) Name() domain.SourceName { return s.name }

func (s *Source) Find(_ context.Context, req domain.FindRequest) ([]domain.AudioCandidate, error) {
	return []domain.AudioCandidate{s.emit(req)}, nil
}

func artTrackCandidate(req domain.FindRequest) domain.AudioCandidate {
	candidate := ytmsearch.CandidateFor(ytmsearch.Song{
		Type:     ytmsearch.VideoTypeAudioOnly,
		Title:    req.Title,
		Artists:  []string{req.Artist},
		Album:    req.Album,
		Duration: fixtureLength(req.Duration),
	})
	candidate.URL = ArtTrackURL
	return candidate
}

func uploadCandidate(req domain.FindRequest) domain.AudioCandidate {
	return ytdlp.CandidateFromEntry(ytdlp.Entry{
		Title:      req.Title,
		Duration:   fixtureLength(req.Duration),
		WebpageURL: UploadURL,
		Channel:    uploadChannel,
	})
}

func fixtureLength(length music.TrackLength) music.TrackLength {
	if !length.Known() {
		return music.KnownTrackLength(unknownLength)
	}
	return music.KnownTrackLength(math.Round(length.Seconds()))
}

func (s *Source) Fetch(ctx context.Context, candidate domain.AudioCandidate, outDir string) (domain.FetchedAudio, error) {
	if err := ctx.Err(); err != nil {
		return domain.FetchedAudio{}, fmt.Errorf("fixture fetch: %w", err)
	}
	path := filepath.Join(outDir, fetchedName)
	audio := bytes.Repeat(s.clip, clipRepeats(candidate.Duration.Seconds()))
	if err := os.WriteFile(path, audio, 0o600); err != nil {
		return domain.FetchedAudio{}, fmt.Errorf("write the fixture clip: %w", err)
	}
	return domain.FetchedAudio{Path: path}, nil
}

func clipRepeats(seconds float64) int {
	if !(seconds > clipSeconds) {
		return 1
	}
	return int(math.Min(math.Ceil(seconds/clipSeconds), maxClipRepeats))
}
