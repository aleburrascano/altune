package ytmusic_test

import (
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/find"
	"errors"
	"io"
	"testing"
)

func TestArtistPage_APageWhoseHeaderItCannotReadIsASourceFailedErrorNotAnUnknownArtist(t *testing.T) {
	server := &artistServer{page: "ytmusic_artist_page_unread_header.json"}

	_, err := server.catalog(t, io.Discard).ArtistPage(t.Context(), mapleChannelID(t))

	var source *find.SourceError
	if !errors.As(err, &source) || source.Reason != find.SourceFailed {
		t.Errorf("ArtistPage error = %v, want a SourceError for a failure", err)
	}
	if errors.Is(err, artist.ErrUnknownArtist) {
		t.Errorf("ArtistPage error = %v, want it not to be the unknown artist error", err)
	}
}
