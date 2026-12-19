package fakesources

import (
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/adapters/ytdlp"
	"altune/api/download/internal/adapters/ytmsearch"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/music"
	"bytes"
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

const (
	SourceName       core.SourceName = "fixture"
	UploadSourceName core.SourceName = "fixture-upload"
	ArtTrackURL                      = "https://fixture.invalid/art-track.mp3"
	UploadURL                        = "https://fixture.invalid/upload.mp3"
	uploadChannel                    = "Fixture Uploads"
	unknownLength                    = 180
	clipSeconds                      = 1.032
	maxClipRepeats                   = 1200
	fetchedName                      = "fixture.mp3"
)

var _ ports.AudioSource = (*Source)(nil)

type Source struct {
	name core.SourceName
	emit func(core.FindRequest) core.AudioCandidate
	clip []byte
}

func NewArtTrackSource(clip []byte) *Source {
	return &Source{name: SourceName, emit: artTrackCandidate, clip: clip}
}

func NewUploadSource(clip []byte) *Source {
	return &Source{name: UploadSourceName, emit: uploadCandidate, clip: clip}
}

func (s *Source) Name() core.SourceName { return s.name }

func (s *Source) Find(_ context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	return []core.AudioCandidate{s.emit(req)}, nil
}

func artTrackCandidate(req core.FindRequest) core.AudioCandidate {
	candidate := ytmsearch.CandidateFor(ytmsearch.Song{
		Type:     ytmsearch.VideoTypeAudioOnly,
		Title:    req.Title,
		Artists:  []string{req.Artist},
		Album:    req.Album,
		Duration: fixtureLength(req.Duration),
	})
	candidate.URL, candidate.SourceKey = ArtTrackURL, sourcekey.Of(ArtTrackURL)
	return candidate
}

func uploadCandidate(req core.FindRequest) core.AudioCandidate {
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

func (s *Source) Fetch(ctx context.Context, candidate core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	if err := ctx.Err(); err != nil {
		return core.FetchedAudio{}, fmt.Errorf("fixture fetch: %w", err)
	}
	path := filepath.Join(outDir, fetchedName)
	audio := bytes.Repeat(s.clip, clipRepeats(candidate.Duration.Seconds()))
	if err := os.WriteFile(path, audio, 0o600); err != nil {
		return core.FetchedAudio{}, fmt.Errorf("write the fixture clip: %w", err)
	}
	return core.FetchedAudio{Path: path}, nil
}

func clipRepeats(seconds float64) int {
	if !(seconds > clipSeconds) {
		return 1
	}
	return int(math.Min(math.Ceil(seconds/clipSeconds), maxClipRepeats))
}
