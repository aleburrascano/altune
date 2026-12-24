package ytmusic_test

import (
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/find"
	"errors"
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

func TestAlbumPage_AnIDYouTubeDoesNotKnowIsTheUnknownAlbumError(t *testing.T) {
	_, err := (&albumServer{}).catalog(t).AlbumPage(t.Context(), albumIDOf(t, "MPREb_zzzzzzzzzz0"))

	if !errors.Is(err, album.ErrUnknownAlbum) {
		t.Errorf("AlbumPage error = %v, want the unknown album error", err)
	}
}
