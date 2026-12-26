package libraryfromsearch_test

import (
	"altune/api/app/internal/adapters/libraryfromsearch"
	"altune/api/library"
	"altune/api/library/librarytest"
	"altune/api/search"
	"altune/api/search/searchtest"
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
)

const guestMBID = "f27ec8db-af05-4f36-916e-3d57f91ecf5e"

func resolverOverCatalogCredits(t *testing.T, feats []librarytest.FeaturedArtist, err error) library.FeaturedArtistResolver {
	if err != nil {
		return library.NewFeaturedArtistResolver(libraryfromsearch.NewFeaturedArtistCredits(searchtest.NewFailingTracks(t, err)))
	}
	song := searchtest.FoundTrack{Title: "Song", Artists: []string{"Artist"}, YouTube: "c-8abSPAPOU"}
	for _, f := range feats {
		song.Artists = append(song.Artists, f.Name)
		song.Credits = append(song.Credits, searchtest.FoundCredit{Name: f.Name, MusicBrainz: string(f.MBID)})
	}
	return library.NewFeaturedArtistResolver(libraryfromsearch.NewFeaturedArtistCredits(searchtest.NewTracks(t, song)))
}

func TestFeaturedArtistCredits_TheGuestOnTheFoundSongIsCreditedWithItsStoredID(t *testing.T) {
	song := searchtest.FoundTrack{
		Title: "Work", Artists: []string{"Drake", "Rihanna"}, YouTube: "HL1UzIK-flA",
		Credits: []searchtest.FoundCredit{{Name: "Rihanna", MusicBrainz: guestMBID}},
	}

	got, err := libraryfromsearch.NewFeaturedArtistCredits(searchtest.NewTracks(t, song)).FeaturedArtistCredits(t.Context(), "Drake", "Work")

	want := []library.FeaturedArtistCredit{{Name: "Rihanna", MBID: guestMBID}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("credits = %+v, %v; want %+v with no Deezer id", got, err, want)
	}
}

type stubSource struct {
	feats  []search.FeaturedArtist
	err    error
	artist string
	title  string
}

func (s *stubSource) FeaturedArtists(_ context.Context, artist, title string) ([]search.FeaturedArtist, error) {
	s.artist, s.title = artist, title
	return s.feats, s.err
}

func TestFeaturedArtistCredits_CarriesEachArtistsIdentityInOrder(t *testing.T) {
	source := &stubSource{feats: []search.FeaturedArtist{
		{Name: "Guest", MBID: "f27ec8db-af05-4f36-916e-3d57f91ecf5e", Role: "featured"},
		{Name: "  Unnamed  "},
	}}

	got, err := libraryfromsearch.NewFeaturedArtistCredits(source).FeaturedArtistCredits(t.Context(), "Artist", "Song")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []library.FeaturedArtistCredit{
		{Name: "Guest", MBID: "f27ec8db-af05-4f36-916e-3d57f91ecf5e"},
		{Name: "  Unnamed  "},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("credits = %+v, want %+v", got, want)
	}
	if source.artist != "Artist" || source.title != "Song" {
		t.Errorf("asked discovery for %q/%q, want Artist/Song", source.artist, source.title)
	}
}

func TestKnownCatalogProviders_AcceptTheProviderSearchAnswersFrom(t *testing.T) {
	found, err := searchtest.NewTracks(t, searchtest.FoundTrack{Title: "Song", Artists: []string{"Artist"}, YouTube: "c-8abSPAPOU"}).
		FindRecordings(t.Context(), "Artist Song", 1)
	if err != nil || len(found) != 1 || len(found[0].Sources) == 0 {
		t.Fatalf("FindRecordings = %+v, %v; want the one song with its source", found, err)
	}
	for _, source := range found[0].Sources {
		if !slices.Contains(librarytest.KnownCatalogProviders(), source.Provider) {
			t.Errorf("search answers from %q, which catalog source validation rejects", source.Provider)
		}
	}
}

func TestFeaturedArtistCredits_ReturnsDiscoverysError(t *testing.T) {
	cause := errors.New("provider down")

	got, err := libraryfromsearch.NewFeaturedArtistCredits(&stubSource{err: cause}).FeaturedArtistCredits(t.Context(), "Artist", "Song")

	if !errors.Is(err, cause) || got != nil {
		t.Errorf("credits = %v, err = %v; want none and %v", got, err, cause)
	}
}
