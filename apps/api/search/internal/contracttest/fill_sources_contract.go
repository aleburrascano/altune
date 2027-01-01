package contracttest

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/ports"
	"context"
	"testing"
)

func RemoteCatalogContract(t *testing.T, newEmpty func(t *testing.T) ports.RemoteCatalog) {
	t.Helper()
	t.Run("a recording search MusicBrainz finds nothing for is no candidate, not an error", func(t *testing.T) {
		candidates, err := newEmpty(t).RecordingCandidates(t.Context(), wantedSong("c-8abSPAPOU"))
		if err != nil || len(candidates) != 0 {
			t.Errorf("RecordingCandidates = %+v, %v; want none and no error", candidates, err)
		}
	})
	t.Run("a cancelled request is an error, not an empty answer", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := newEmpty(t).RecordingCandidates(ctx, wantedSong("c-8abSPAPOU")); err == nil {
			t.Error("RecordingCandidates on a cancelled request returned no error")
		}
	})
}

func ListensContract(t *testing.T, newEmpty func(t *testing.T) ports.Listens) {
	t.Helper()
	t.Run("an id ListenBrainz does not count is a known absent count, not an error", func(t *testing.T) {
		counts, err := newEmpty(t).Counts(t.Context(), find.KindTrack, []core.MusicBrainzID{StoreRecordingA})
		if err != nil || len(counts) != 1 || counts[0].MusicBrainz != StoreRecordingA || counts[0].Known {
			t.Errorf("Counts = %+v, %v; want one known absent count for the id", counts, err)
		}
	})
}

func CoversContract(t *testing.T, newEmpty func(t *testing.T) ports.Covers) {
	t.Helper()
	t.Run("a release group without a cover is not found, not an error", func(t *testing.T) {
		cover, err := newEmpty(t).Front(t.Context(), StoreGroup)
		if err != nil || cover.Found || cover.URL != "" {
			t.Errorf("Front = %+v, %v; want not found and no error", cover, err)
		}
	})
}

func CreditsContract(t *testing.T, newEmpty func(t *testing.T) ports.Credits) {
	t.Helper()
	t.Run("a barcode Apple does not know has no copyright, not an error", func(t *testing.T) {
		copyright, err := newEmpty(t).Copyright(t.Context(), storeBarcode)
		if err != nil || copyright.Found || copyright.Text != "" {
			t.Errorf("Copyright = %+v, %v; want not found and no error", copyright, err)
		}
	})
	t.Run("an Apple artist with no songs gives no candidate, not an error", func(t *testing.T) {
		songs, err := newEmpty(t).ArtistSongs(t.Context(), storeAppleArtist)
		if err != nil || len(songs) != 0 {
			t.Errorf("ArtistSongs = %+v, %v; want none and no error", songs, err)
		}
	})
	t.Run("a cancelled song lookup is an error, not an empty answer", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := newEmpty(t).ArtistSongs(ctx, storeAppleArtist); err == nil {
			t.Error("ArtistSongs on a cancelled request returned no error")
		}
	})
}

func AlbumFinderContract(t *testing.T, newEmpty func(t *testing.T) ports.AlbumFinder) {
	t.Helper()
	t.Run("a search that finds no album gives none, not an error", func(t *testing.T) {
		hits, err := newEmpty(t).FindAlbums(t.Context(), "Harder Than Ever Lil Baby")
		if err != nil || len(hits) != 0 {
			t.Errorf("FindAlbums = %+v, %v; want none and no error", hits, err)
		}
	})
	t.Run("a cancelled search is an error, not an empty answer", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := newEmpty(t).FindAlbums(ctx, "Harder Than Ever Lil Baby"); err == nil {
			t.Error("FindAlbums on a cancelled request returned no error")
		}
	})
}
