package itunes_test

import (
	"altune/api/search/internal/adapters/itunes"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func creditsAt(t *testing.T, status int, answer string, seen *[]string) *itunes.StoreCredits {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if seen != nil {
			*seen = append(*seen, r.URL.Path+"?"+r.URL.RawQuery)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(srv.Close)
	credits, err := itunes.NewStoreCredits(contracttest.NewClient(srv.URL))
	if err != nil {
		t.Fatalf("NewStoreCredits: %v", err)
	}
	return credits
}

func TestStoreCredits_KeepsTheCreditsContract(t *testing.T) {
	contracttest.CreditsContract(t, func(t *testing.T) ports.Credits {
		return creditsAt(t, http.StatusOK, `{"resultCount":0,"results":[]}`, nil)
	})
}

func TestNewStoreCredits_RefusesAMissingClient(t *testing.T) {
	if _, err := itunes.NewStoreCredits(nil); !errors.Is(err, itunes.ErrStoreClientRequired) {
		t.Errorf("err = %v, want a client required", err)
	}
}

func TestStoreCredits_AnAlbumLookedUpByItsBarcodeGivesItsCopyright(t *testing.T) {
	var seen []string
	answer := `{"resultCount":1,"results":[{"wrapperType":"collection","collectionType":"Album","collectionName":"I Barely Know Her","copyright":"℗ 2025 SMB Music, under exclusive license to Warner Records Inc."}]}`
	credits := creditsAt(t, http.StatusOK, answer, &seen)

	got, err := credits.Copyright(t.Context(), "093624838741")

	if err != nil || !got.Found || got.Text != "℗ 2025 SMB Music, under exclusive license to Warner Records Inc." {
		t.Errorf("Copyright = %+v, %v; want the album's copyright", got, err)
	}
	if len(seen) != 1 || seen[0] != "/lookup?entity=album&upc=093624838741" {
		t.Errorf("requests = %v, want one album lookup by upc", seen)
	}
}

func TestStoreCredits_AForbiddenAnswerIsARefusal(t *testing.T) {
	_, err := creditsAt(t, http.StatusForbidden, "", nil).Copyright(t.Context(), "093624838741")

	var refused *store.RefusedError
	if !errors.As(err, &refused) {
		t.Errorf("err = %v, want a refusal", err)
	}
}

func TestStoreCredits_AnArtistsSongsAreLookedUpByItsAppleIDTwoHundredAtMost(t *testing.T) {
	var seen []string
	credits := creditsAt(t, http.StatusOK, `{"resultCount":0,"results":[]}`, &seen)

	if _, err := credits.ArtistSongs(t.Context(), "271256"); err != nil {
		t.Fatalf("ArtistSongs: %v", err)
	}

	if len(seen) != 1 || seen[0] != "/lookup?entity=song&id=271256&limit=200" {
		t.Errorf("requests = %v, want one song lookup of the artist", seen)
	}
}

func TestStoreCredits_EachSongGivesItsAlbumWithTheAlbumArtistsLeadAndTheTypeOfItsSuffix(t *testing.T) {
	answer, err := os.ReadFile(filepath.Join("testdata", "itunes_artist_songs_drake.json"))
	if err != nil {
		t.Fatal(err)
	}

	got, err := creditsAt(t, http.StatusOK, string(answer), nil).ArtistSongs(t.Context(), "271256")

	want := []store.AppleSong{
		{Candidate: store.AppearanceCandidate{Collection: "1017053934", Title: "DS2 (Deluxe)", Lead: "Future", Release: core.RecordTypeAlbum}, LeadApple: "128050210"},
		{Candidate: store.AppearanceCandidate{Collection: "472627106", Title: "Round of Applause (feat. Drake)", Lead: "Waka Flocka Flame", Release: core.RecordTypeSingle}, LeadApple: "342826213"},
		{Candidate: store.AppearanceCandidate{Collection: "1418213110", Title: "Scorpion", Lead: "Drake", Release: core.RecordTypeAlbum}, LeadApple: "271256"},
		{Candidate: store.AppearanceCandidate{Collection: "399911435", Title: "Deuces Remix", Lead: "Chris Brown", Release: core.RecordTypeEP}, LeadApple: "95705522"},
		{Candidate: store.AppearanceCandidate{Collection: "1384782173", Title: "Harder Than Ever", Lead: "Lil Baby", Release: core.RecordTypeAlbum}, LeadApple: "1276656483"},
		{Candidate: store.AppearanceCandidate{Collection: "1358772949", Title: "Lemon (feat. Drake) [Drake Remix]", Lead: "N.E.R.D & Rihanna", Release: core.RecordTypeSingle}, LeadApple: "626510"},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("ArtistSongs = %+v, %v; want %+v", got, err, want)
	}
}

func TestStoreCredits_AnAlbumArtistIsKeptWholeWithTheAppleIDOfTheAlbumsArtist(t *testing.T) {
	answer := `{"resultCount":2,"results":[` +
		`{"wrapperType":"track","artistId":420368335,"artistName":"Tyler, The Creator","collectionId":1576150680,"collectionName":"Call Me If You Get Lost"},` +
		`{"wrapperType":"track","artistId":271256,"artistName":"Drake","collectionArtistId":420368335,"collectionArtistName":"Tyler, The Creator","collectionId":1576150681,"collectionName":"Igor"}]}`

	got, err := creditsAt(t, http.StatusOK, answer, nil).ArtistSongs(t.Context(), "271256")

	want := []store.AppleSong{
		{Candidate: store.AppearanceCandidate{Collection: "1576150680", Title: "Call Me If You Get Lost", Lead: "Tyler, The Creator", Release: core.RecordTypeAlbum}, LeadApple: "420368335"},
		{Candidate: store.AppearanceCandidate{Collection: "1576150681", Title: "Igor", Lead: "Tyler, The Creator", Release: core.RecordTypeAlbum}, LeadApple: "420368335"},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("ArtistSongs = %+v, %v; want %+v", got, err, want)
	}
}

func TestStoreCredits_ASongWithNoAlbumIsLeftOutAndOneWithNoArtistIDHasNoAppleLead(t *testing.T) {
	answer := `{"resultCount":2,"results":[` +
		`{"wrapperType":"track","artistId":271256,"artistName":"Drake","collectionName":"Loose Song"},` +
		`{"wrapperType":"track","artistName":"Lil Baby","collectionId":1384782173,"collectionName":"Harder Than Ever"}]}`

	got, err := creditsAt(t, http.StatusOK, answer, nil).ArtistSongs(t.Context(), "271256")

	want := []store.AppleSong{
		{Candidate: store.AppearanceCandidate{Collection: "1384782173", Title: "Harder Than Ever", Lead: "Lil Baby", Release: core.RecordTypeAlbum}},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("ArtistSongs = %+v, %v; want %+v", got, err, want)
	}
}

func TestStoreCredits_CreditedTitlesAreTheTrackNamesOfEverySongTheArtistIsOn(t *testing.T) {
	answer, err := os.ReadFile(filepath.Join("testdata", "itunes_artist_songs_drake.json"))
	if err != nil {
		t.Fatal(err)
	}
	var seen []string

	got, err := creditsAt(t, http.StatusOK, string(answer), &seen).CreditedTitles(t.Context(), "271256")

	want := []string{
		"Where Ya At (feat. Drake)", "Round of Applause (feat. Drake)", "In My Feelings",
		"Deuces (Remix) [feat. Drake, T.I., Kanye West, Fabolous, Rick Ross & André 3000]", "Yes Indeed", "Lemon (feat. Drake) [Drake Remix]",
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("CreditedTitles = %q, %v; want %q", got, err, want)
	}
	if len(seen) != 1 || !strings.Contains(seen[0], "id=271256") || !strings.Contains(seen[0], "entity=song") || !strings.Contains(seen[0], "limit=200") {
		t.Errorf("requests = %v, want one song lookup of the artist, 200 at most", seen)
	}
}

func TestStoreCredits_CreditedTitlesLeaveOutARowThatIsNoTrack(t *testing.T) {
	answer := `{"resultCount":2,"results":[{"wrapperType":"artist","artistId":271256,"trackName":"Drake"},{"wrapperType":"track","kind":"song","trackName":"Yes Indeed"}]}`

	got, err := creditsAt(t, http.StatusOK, answer, nil).CreditedTitles(t.Context(), "271256")

	if want := []string{"Yes Indeed"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("CreditedTitles = %q, %v; want %q", got, err, want)
	}
}

func TestStoreCredits_CreditedTitlesOfAnUnknownArtistAreNoneAndARateLimitIsARefusal(t *testing.T) {
	if got, err := creditsAt(t, http.StatusNotFound, "", nil).CreditedTitles(t.Context(), "271256"); err != nil || len(got) != 0 {
		t.Errorf("unknown: CreditedTitles = %q, %v; want none", got, err)
	}
	var refused *store.RefusedError
	if _, err := creditsAt(t, http.StatusTooManyRequests, "", nil).CreditedTitles(t.Context(), "271256"); !errors.As(err, &refused) {
		t.Errorf("rate limited: err = %v, want a refusal", err)
	}
}

func TestStoreCredits_AnArtistAppleDoesNotKnowHasNoSongs(t *testing.T) {
	got, err := creditsAt(t, http.StatusNotFound, "", nil).ArtistSongs(t.Context(), "271256")

	if err != nil || len(got) != 0 {
		t.Errorf("ArtistSongs = %+v, %v; want no songs and no error", got, err)
	}
}

func TestStoreCredits_ARateLimitedSongLookupIsARefusal(t *testing.T) {
	_, err := creditsAt(t, http.StatusTooManyRequests, "", nil).ArtistSongs(t.Context(), "271256")

	var refused *store.RefusedError
	if !errors.As(err, &refused) {
		t.Errorf("err = %v, want a refusal", err)
	}
}

func TestStoreCredits_ASongLookupOfAnotherShapeIsAnError(t *testing.T) {
	if _, err := creditsAt(t, http.StatusOK, `[1,2]`, nil).ArtistSongs(t.Context(), "271256"); err == nil {
		t.Error("ArtistSongs of an answer that is not an object returned no error")
	}
}
