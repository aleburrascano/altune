package ytmusic_test

import (
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/find"
	"errors"
	"fmt"
	"slices"
	"testing"
)

func TestAlbumPage_APageWhoseHeaderItCannotReadIsASourceFailedErrorNotAnUnknownAlbum(t *testing.T) {
	server := &albumServer{page: "ytmusic_album_unread_header.json"}

	_, err := server.catalog(t).AlbumPage(t.Context(), albumIDOf(t, lowWaterAlbum))

	var source *find.SourceError
	if !errors.As(err, &source) || source.Reason != find.SourceFailed {
		t.Errorf("AlbumPage error = %v, want a SourceError for a failure", err)
	}
	if errors.Is(err, album.ErrUnknownAlbum) {
		t.Errorf("AlbumPage error = %v, want it not to be the unknown album error", err)
	}
}

func TestAlbumPage_ARowWithNoVideoIDIsLeftOutAndTheOthersKeepTheirNumbers(t *testing.T) {
	tracks := askAlbum(t, (&albumServer{page: "ytmusic_album_greyed_row.json"}).catalog(t), lowWaterAlbum).Tracks

	got := make([]string, 0, len(tracks))
	for _, track := range tracks {
		got = append(got, fmt.Sprintf("%d %s %s", track.Number, track.Title, track.Source.ExternalID))
	}
	want := []string{"1 Shore shoreSong01", "3 Gulls shoreSong02"}
	if !slices.Equal(got, want) {
		t.Errorf("tracks = %q, want %q: a greyed row with no video id cannot be played or saved", got, want)
	}
}

func TestAlbumPage_AnIDYouTubeDoesNotKnowIsTheUnknownAlbumError(t *testing.T) {
	_, err := (&albumServer{}).catalog(t).AlbumPage(t.Context(), albumIDOf(t, "MPREb_zzzzzzzzzz0"))

	if !errors.Is(err, album.ErrUnknownAlbum) {
		t.Errorf("AlbumPage error = %v, want the unknown album error", err)
	}
}
