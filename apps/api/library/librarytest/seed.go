package librarytest

import (
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/ids"

	"github.com/google/uuid"
)

var randomIDs ids.Source = ids.Real

func fixedUserId(fill byte) ids.UserId {
	var id uuid.UUID
	for i := range id {
		id[i] = fill
	}
	return ids.NewUserId(id)
}

func UserId() ids.UserId { return fixedUserId(0xaa) }

func OtherUserId() ids.UserId { return fixedUserId(0xbb) }

func SeedTrack(t memory.TB, repo *memory.TrackRepo, userId ids.UserId, title, artist, album string) *core.Track {
	t.Helper()
	track := Track(t, WithUser(userId), WithTitle(title), WithArtist(artist), WithAlbum(album))
	repo.Seed(track)
	return track
}

func SeedReadyTrack(t memory.TB, repo *memory.TrackRepo, userId ids.UserId, title, artist, album, audioRef string) *core.Track {
	t.Helper()
	track := SeedTrack(t, repo, userId, title, artist, album)
	if err := track.MarkReady(audioRef, randomIDs); err != nil {
		t.Fatalf("seedReadyTrack: %v", err)
	}
	return track
}

func SeedPlaylist(t memory.TB, repo *memory.PlaylistRepo, userId ids.UserId, name string) *core.Playlist {
	t.Helper()
	playlist, err := core.NewPlaylist(userId, name, clock.Now(), randomIDs)
	if err != nil {
		t.Fatalf("seedPlaylist: %v", err)
	}
	repo.Seed(playlist)
	return playlist
}
