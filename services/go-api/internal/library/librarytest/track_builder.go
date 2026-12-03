package librarytest

import (
	"altune/go-api/internal/library/internal/adapters/memory"
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/ids"
)

type TrackSnapshot = domain.TrackSnapshot

type TrackOption func(*domain.NewTrackInput)

func WithUser(userId ids.UserId) TrackOption {
	return func(in *domain.NewTrackInput) { in.UserId = userId }
}

func WithTitle(title string) TrackOption {
	return func(in *domain.NewTrackInput) { in.Title = title }
}

func WithArtist(artist string) TrackOption {
	return func(in *domain.NewTrackInput) { in.Artist = artist }
}

func WithAlbum(album string) TrackOption {
	return func(in *domain.NewTrackInput) { in.Album = album }
}

func Track(t memory.TB, opts ...TrackOption) *domain.Track {
	t.Helper()
	suffix := randomIDs().String()[:8]
	in := domain.NewTrackInput{
		UserId: ids.NewUserId(randomIDs()),
		Title:  "Title-" + suffix,
		Artist: "Artist-" + suffix,
		Album:  "Album",
	}
	for _, opt := range opts {
		opt(&in)
	}
	track, err := domain.NewTrack(in, clock.Now, randomIDs)
	if err != nil {
		t.Fatalf("librarytest.Track: %v", err)
	}
	return track
}

func RestoreTrack(s TrackSnapshot) *domain.Track { return domain.RestoreTrack(s) }

func AmendTrack(track *domain.Track, change func(*TrackSnapshot)) *domain.Track {
	snapshot := track.Snapshot()
	change(&snapshot)
	*track = *domain.RestoreTrack(snapshot)
	return track
}
