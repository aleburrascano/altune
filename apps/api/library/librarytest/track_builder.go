package librarytest

import (
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
)

type TrackSnapshot = core.TrackSnapshot

type TrackOption func(*core.NewTrackInput)

func WithUser(userId ids.UserId) TrackOption {
	return func(in *core.NewTrackInput) { in.UserId = userId }
}

func WithTitle(title string) TrackOption {
	return func(in *core.NewTrackInput) { in.Title = title }
}

func WithArtist(artist string) TrackOption {
	return func(in *core.NewTrackInput) { in.Artist = artist }
}

func WithAlbum(album string) TrackOption {
	return func(in *core.NewTrackInput) { in.Album = album }
}

func WithAlbumArtist(albumArtist string) TrackOption {
	return func(in *core.NewTrackInput) { in.AlbumArtist = &albumArtist }
}

func WithFeatured(names ...string) TrackOption {
	return func(in *core.NewTrackInput) {
		for _, name := range names {
			in.FeaturedArtists = append(in.FeaturedArtists, core.FeaturedArtist{Name: name, Role: core.RoleFeatured})
		}
	}
}

func Track(t memory.TB, opts ...TrackOption) *core.Track {
	t.Helper()
	suffix := randomIDs().String()[:8]
	in := core.NewTrackInput{
		UserId: ids.NewUserId(randomIDs()),
		Title:  "Title-" + suffix,
		Artist: "Artist-" + suffix,
		Album:  "Album",
	}
	for _, opt := range opts {
		opt(&in)
	}
	track, err := core.NewTrack(in, clock.Now, randomIDs)
	if err != nil {
		t.Fatalf("librarytest.Track: %v", err)
	}
	return track
}

func RestoreTrack(s TrackSnapshot) *core.Track { return core.RestoreTrack(s) }

func AmendTrack(track *core.Track, change func(*TrackSnapshot)) *core.Track {
	snapshot := track.Snapshot()
	change(&snapshot)
	*track = *core.RestoreTrack(snapshot)
	return track
}
