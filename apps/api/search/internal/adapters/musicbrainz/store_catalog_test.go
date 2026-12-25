package musicbrainz_test

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/musicbrainz"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"altune/api/shared/music"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	storeSombrArtist  = "a74b1b7f-71a5-4011-9441-d0b5e4122711"
	storeBtfRecording = "b5f8d0a1-2c3e-4f5a-8b9c-0d1e2f3a4b5c"
	storeBtfWork      = "d1e2f3a4-b5c6-4d7e-8f9a-0b1c2d3e4f5a"
	storeIbkhGroup    = "c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f"
	storeSombrChannel = "UCyI0V6RmULLsRxegMTCmkWQ"
	storeUserAgent    = "altune-test/0.1 ( mailto:dev@altune.test )"

	storeChannelURLAnswer = `{"url-count":1,"url-offset":0,"urls":[{"id":"f0f0f0f0-0000-4000-8000-000000000001","resource":"https://music.youtube.com/channel/UCyI0V6RmULLsRxegMTCmkWQ","relations":[{"type":"free streaming","target-type":"artist","artist":{"id":"a74b1b7f-71a5-4011-9441-d0b5e4122711","name":"sombr"}}]}]}`
	storeBothURLsAnswer   = `{"url-count":2,"url-offset":0,"urls":[
{"id":"f0f0f0f0-0000-4000-8000-000000000001","resource":"https://www.youtube.com/channel/UCyI0V6RmULLsRxegMTCmkWQ","relations":[{"type":"youtube","target-type":"artist","artist":{"id":"a74b1b7f-71a5-4011-9441-d0b5e4122711","name":"sombr"}}]},
{"id":"f0f0f0f0-0000-4000-8000-000000000002","resource":"https://music.youtube.com/channel/UCyI0V6RmULLsRxegMTCmkWQ","relations":[{"type":"free streaming","target-type":"artist","artist":{"id":"a74b1b7f-71a5-4011-9441-d0b5e4122711","name":"sombr"}}]}]}`
	storeTwoArtistsURLsAnswer = `{"url-count":2,"url-offset":0,"urls":[
{"id":"f0f0f0f0-0000-4000-8000-000000000001","resource":"https://www.youtube.com/channel/UCyI0V6RmULLsRxegMTCmkWQ","relations":[{"type":"youtube","target-type":"artist","artist":{"id":"a74b1b7f-71a5-4011-9441-d0b5e4122711","name":"sombr"}}]},
{"id":"f0f0f0f0-0000-4000-8000-000000000002","resource":"https://music.youtube.com/channel/UCyI0V6RmULLsRxegMTCmkWQ","relations":[{"type":"free streaming","target-type":"artist","artist":{"id":"e1f2a3b4-c5d6-4e7f-8a9b-0c1d2e3f4a5b","name":"sombr"}}]}]}`
	storeNoURLsAnswer    = `{"url-count":0,"url-offset":0,"urls":[]}`
	storeLiveGroupLookup = `{"id":"c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f","title":"Live at the Pier","primary-type":"Album","secondary-types":["Live"],"first-release-date":"2019-06-01","artist-credit":[{"name":"sombr","artist":{"id":"a74b1b7f-71a5-4011-9441-d0b5e4122711","name":"sombr"}}]}`
	storeRecordingSearch = `{"count":2,"recordings":[
{"id":"b5f8d0a1-2c3e-4f5a-8b9c-0d1e2f3a4b5c","score":100,"title":"back to friends","length":199826,"artist-credit":[{"name":"sombr","artist":{"id":"a74b1b7f-71a5-4011-9441-d0b5e4122711","name":"sombr"}}],"first-release-date":"2024-12-06"},
{"id":"e1f2a3b4-c5d6-4e7f-8a9b-0c1d2e3f4a5b","score":90,"title":"back to friends (sped up)","artist-credit":[{"name":"sombr","artist":{"id":"a74b1b7f-71a5-4011-9441-d0b5e4122711","name":"sombr"}}]}]}`
	storeGroupSearch = `{"count":3,"release-groups":[
{"id":"c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f","score":100,"title":"I Barely Know Her","primary-type":"Album","secondary-types":[],"artist-credit":[{"name":"sombr","artist":{"id":"a74b1b7f-71a5-4011-9441-d0b5e4122711","name":"sombr"}}],"first-release-date":"2025-08-22"},
{"id":"c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e60","score":80,"title":"in another life","primary-type":"EP","artist-credit":[{"name":"sombr"}]},
{"id":"c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e61","score":70,"title":"Best Of","primary-type":"Album","secondary-types":["Compilation"],"artist-credit":[{"name":"sombr"}]}]}`
	storeArtistSearch    = `{"count":1,"artists":[{"id":"a74b1b7f-71a5-4011-9441-d0b5e4122711","score":100,"name":"sombr"}]}`
	storeRecordingLookup = `{"id":"b5f8d0a1-2c3e-4f5a-8b9c-0d1e2f3a4b5c","title":"back to friends","length":199826,"first-release-date":"2024-12-06","isrcs":["USWB12404562"],"rating":{"value":4.5,"votes-count":2},
"tags":[{"name":"indie pop","count":3},{"name":"sad","count":1}],"genres":[{"name":"indie pop","count":3},{"name":"alternative rock","count":1}],
"artist-credit":[{"name":"sombr","joinphrase":"","artist":{"id":"a74b1b7f-71a5-4011-9441-d0b5e4122711","name":"sombr"}}],
"relations":[{"type":"performance","target-type":"work","work":{"id":"d1e2f3a4-b5c6-4d7e-8f9a-0b1c2d3e4f5a","title":"back to friends","relations":[
{"type":"composer","target-type":"artist","artist":{"id":"a74b1b7f-71a5-4011-9441-d0b5e4122711","name":"Shane Boose"}},
{"type":"lyricist","target-type":"artist","artist":{"id":"e1f2a3b4-c5d6-4e7f-8a9b-0c1d2e3f4a5b","name":"Someone Else"}}]}}]}`
	storeArtistLookup  = `{"id":"a74b1b7f-71a5-4011-9441-d0b5e4122711","name":"sombr","area":{"name":"United States"},"rating":{"value":null,"votes-count":0},"tags":[{"name":"indie rock","count":2}],"genres":[{"name":"indie rock","count":2}]}`
	storeGroupLookup   = `{"id":"c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f","title":"I Barely Know Her","primary-type":"Album","secondary-types":[],"first-release-date":"2025-08-22","rating":{"value":4,"votes-count":1},"tags":[],"genres":[{"name":"indie pop","count":1}],"artist-credit":[{"name":"sombr","artist":{"id":"a74b1b7f-71a5-4011-9441-d0b5e4122711","name":"sombr"}}]}`
	storeReleaseBrowse = `{"release-count":2,"releases":[
{"id":"r1","date":"2025-08-22","barcode":"093624838741","label-info":[{"label":{"name":"SMB Music"}}]},
{"id":"r2","date":"2025","barcode":"","label-info":[]}]}`
)

type mbRoute struct {
	answer string
	status int
}

func storeCatalogAt(t *testing.T, routes map[string]mbRoute, seen *[]string) *musicbrainz.StoreCatalog {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if seen != nil {
			*seen = append(*seen, r.URL.Path+"?"+r.URL.RawQuery+" ua="+r.Header.Get("User-Agent"))
		}
		route, ok := routes[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"Not Found"}`))
			return
		}
		if route.status != 0 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(route.status)
		}
		_, _ = w.Write([]byte(route.answer))
	}))
	t.Cleanup(srv.Close)
	catalog, err := musicbrainz.NewStoreCatalog(contracttest.NewClient(srv.URL), storeUserAgent)
	if err != nil {
		t.Fatalf("NewStoreCatalog: %v", err)
	}
	return catalog
}

func TestStoreCatalog_KeepsTheCatalogContract(t *testing.T) {
	contracttest.CatalogContract(t, func(t *testing.T) ports.Catalog {
		return storeCatalogAt(t, map[string]mbRoute{"/ws/2/recording": {answer: `{"count":0,"recordings":[]}`}}, nil)
	})
}

func TestNewStoreCatalog_RefusesAMissingClientOrUserAgent(t *testing.T) {
	_, noClient := musicbrainz.NewStoreCatalog(nil, storeUserAgent)
	_, noAgent := musicbrainz.NewStoreCatalog(&http.Client{}, "")

	if !errors.Is(noClient, musicbrainz.ErrStoreClientRequired) || !errors.Is(noAgent, musicbrainz.ErrStoreUserAgentRequired) {
		t.Errorf("errors = %v, %v; want a client and a user agent required", noClient, noAgent)
	}
}

func TestStoreCatalog_FindsTheArtistAYouTubeChannelLinkNamesAndSendsItsUserAgent(t *testing.T) {
	var seen []string
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/url": {answer: storeChannelURLAnswer}}, &seen)

	channel, err := catalog.ArtistOfChannel(t.Context(), storeSombrChannel)

	if err != nil || channel != store.ChannelOf(storeSombrArtist) {
		t.Fatalf("ArtistOfChannel = %+v, %v; want the artist sombr", channel, err)
	}
	if len(seen) != 1 || !strings.Contains(seen[0], "resource=https%3A%2F%2Fwww.youtube.com%2Fchannel%2FUCyI0V6RmULLsRxegMTCmkWQ") ||
		!strings.Contains(seen[0], "resource=https%3A%2F%2Fmusic.youtube.com%2Fchannel%2FUCyI0V6RmULLsRxegMTCmkWQ") || !strings.HasSuffix(seen[0], "ua="+storeUserAgent) {
		t.Errorf("requests = %v, want one url lookup of both the www and the music channel address with the user agent", seen)
	}
}

func TestStoreCatalog_AChannelLinkedUnderBothAddressesToOneArtistNamesIt(t *testing.T) {
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/url": {answer: storeBothURLsAnswer}}, nil)

	channel, err := catalog.ArtistOfChannel(t.Context(), storeSombrChannel)

	if err != nil || channel != store.ChannelOf(storeSombrArtist) {
		t.Errorf("ArtistOfChannel = %+v, %v; want the artist sombr", channel, err)
	}
}

func TestStoreCatalog_AChannelItsTwoAddressesLinkToTwoArtistsNamesNone(t *testing.T) {
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/url": {answer: storeTwoArtistsURLsAnswer}}, nil)

	channel, err := catalog.ArtistOfChannel(t.Context(), storeSombrChannel)

	if err != nil || channel != store.NoChannel {
		t.Errorf("ArtistOfChannel = %+v, %v; want no channel artist", channel, err)
	}
}

func TestStoreCatalog_AChannelMusicBrainzKnowsUnderNeitherAddressNamesNone(t *testing.T) {
	for name, route := range map[string]mbRoute{
		"no url in the answer": {answer: storeNoURLsAnswer},
		"not found":            {answer: `{"error":"Not Found"}`, status: http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/url": route}, nil)

			channel, err := catalog.ArtistOfChannel(t.Context(), storeSombrChannel)

			if err != nil || channel != store.NoChannel {
				t.Errorf("ArtistOfChannel = %+v, %v; want no channel artist", channel, err)
			}
		})
	}
}

func TestStoreCatalog_AReleaseGroupMusicBrainzListsAsLiveIsLive(t *testing.T) {
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/release-group/" + storeIbkhGroup: {answer: storeLiveGroupLookup}}, nil)

	got, err := catalog.ReleaseGroup(t.Context(), storeIbkhGroup)

	if err != nil || !got.Live || got.Release != core.RecordTypeAlbum || got.Year != 2019 {
		t.Errorf("ReleaseGroup = %+v, %v; want a live album of 2019", got, err)
	}
}

func TestStoreCatalog_AStudioReleaseGroupIsNotLive(t *testing.T) {
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/release-group/" + storeIbkhGroup: {answer: storeGroupLookup}}, nil)

	got, err := catalog.ReleaseGroup(t.Context(), storeIbkhGroup)

	if err != nil || got.Live {
		t.Errorf("ReleaseGroup = %+v, %v; want a studio album", got, err)
	}
}

func TestStoreCatalog_ATrackIsSearchedByTitleAndArtistAndEachRecordingIsACandidate(t *testing.T) {
	var seen []string
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/recording": {answer: storeRecordingSearch}}, &seen)
	wanted := store.Wanted{Key: store.Key{Kind: find.KindTrack, YouTube: "c-8abSPAPOU"}, Title: "back to friends", Artist: "sombr", Length: music.KnownTrackLength(200)}

	got, err := catalog.Candidates(t.Context(), wanted)
	if err != nil {
		t.Fatalf("Candidates: %v", err)
	}

	if len(got) != 2 || got[0].MusicBrainz != storeBtfRecording || got[0].Title != "back to friends" || got[0].Artist != "sombr" || got[0].Length.WholeSeconds() != 199 || got[1].Length.Known() {
		t.Errorf("Candidates = %+v, want both recordings, the first 199 s by sombr and the second without a length", got)
	}
	if len(seen) != 1 || !strings.Contains(seen[0], "query=recording%3A%22back+to+friends%22+AND+artist%3A%22sombr%22") {
		t.Errorf("requests = %v, want one recording search by title and artist", seen)
	}
}

func TestStoreCatalog_AnItemWithNoArtistIsSearchedByItsTitleAlone(t *testing.T) {
	var seen []string
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/recording": {answer: storeRecordingSearch}, "/ws/2/release-group": {answer: storeGroupSearch}}, &seen)
	track := store.Wanted{Key: store.Key{Kind: find.KindTrack, YouTube: "c-8abSPAPOU"}, Title: "back to friends", Length: music.KnownTrackLength(200)}
	album := store.Wanted{Key: store.Key{Kind: find.KindAlbum, YouTube: "MPREb_x"}, Title: "I Barely Know Her", Release: core.RecordTypeAlbum}

	_, trackErr := catalog.Candidates(t.Context(), track)
	_, albumErr := catalog.Candidates(t.Context(), album)

	if trackErr != nil || albumErr != nil {
		t.Fatalf("Candidates = %v, %v; want both searched", trackErr, albumErr)
	}
	if len(seen) != 2 || !strings.Contains(seen[0], "query=recording%3A%22back+to+friends%22 ua=") || !strings.Contains(seen[1], "query=releasegroup%3A%22I+Barely+Know+Her%22 ua=") {
		t.Errorf("requests = %v, want each searched by its title with no empty artist term", seen)
	}
}

func TestStoreCatalog_AnAlbumsCandidatesCarryTheirReleaseType(t *testing.T) {
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/release-group": {answer: storeGroupSearch}}, nil)
	wanted := store.Wanted{Key: store.Key{Kind: find.KindAlbum, YouTube: "MPREb_Va0lfSWvZTo"}, Title: "I Barely Know Her", Artist: "sombr", Release: core.RecordTypeAlbum}

	got, err := catalog.Candidates(t.Context(), wanted)
	if err != nil {
		t.Fatalf("Candidates: %v", err)
	}

	types := make([]core.RecordType, len(got))
	for i, c := range got {
		types[i] = c.Release
	}
	if len(got) != 3 || got[0].MusicBrainz != storeIbkhGroup || got[0].Artist != "sombr" || !slices.Equal(types, []core.RecordType{core.RecordTypeAlbum, core.RecordTypeEP, core.RecordTypeCompilation}) {
		t.Errorf("Candidates = %+v, want an album, an ep and a compilation", got)
	}
}

func TestStoreCatalog_AnArtistsCandidatesAreTheArtistsOfThatName(t *testing.T) {
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/artist": {answer: storeArtistSearch}}, nil)
	wanted := store.Wanted{Key: store.Key{Kind: find.KindArtist, YouTube: storeSombrChannel}, Title: "sombr"}

	got, err := catalog.Candidates(t.Context(), wanted)

	if err != nil || len(got) != 1 || got[0].MusicBrainz != storeSombrArtist || got[0].Title != "sombr" {
		t.Errorf("Candidates = %+v, %v; want the artist sombr", got, err)
	}
}

func TestStoreCatalog_ARecordingsDetailsHoldItsISRCsYearRatingTagsCreditsAndComposers(t *testing.T) {
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/recording/" + storeBtfRecording: {answer: storeRecordingLookup}}, nil)

	got, err := catalog.Recording(t.Context(), storeBtfRecording)
	if err != nil {
		t.Fatalf("Recording: %v", err)
	}

	tags := map[string]store.Tag{}
	for _, tag := range got.Tags {
		tags[tag.Name] = tag
	}
	if got.MusicBrainz != storeBtfRecording || got.Year != 2024 || !slices.Equal(got.ISRCs, []string{"USWB12404562"}) || got.Rating != (store.Rating{Value: 4.5, Votes: 2, Known: true}) {
		t.Errorf("recording = %+v, want 2024, its ISRC and a 4.5 rating of 2 votes", got)
	}
	if len(tags) != 3 || !tags["indie pop"].Genre || tags["indie pop"].Votes != 3 || tags["sad"].Genre || !tags["alternative rock"].Genre {
		t.Errorf("tags = %+v, want indie pop and alternative rock as genres and sad as a plain tag", got.Tags)
	}
	if len(got.Credits) != 1 || got.Credits[0] != (store.Credit{Artist: storeSombrArtist, Name: "sombr"}) {
		t.Errorf("credits = %+v, want sombr", got.Credits)
	}
	if len(got.Composers) != 1 || got.Composers[0] != (store.Composer{Work: storeBtfWork, Artist: storeSombrArtist, Name: "Shane Boose"}) {
		t.Errorf("composers = %+v, want only the composer of the work", got.Composers)
	}
}

func TestStoreCatalog_AnArtistsDetailsHoldItsAreaAndTagsAndAnUnratedArtistHasNoRating(t *testing.T) {
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/artist/" + storeSombrArtist: {answer: storeArtistLookup}}, nil)

	got, err := catalog.Artist(t.Context(), storeSombrArtist)

	if err != nil || got.Area != "United States" || got.Rating.Known || len(got.Tags) != 1 || !got.Tags[0].Genre || got.Name != "sombr" {
		t.Errorf("Artist = %+v, %v; want sombr of the United States, unrated, with one genre", got, err)
	}
}

func artistWithURLs(urls ...string) string {
	relations := make([]string, len(urls))
	for i, u := range urls {
		relations[i] = `{"type":"streaming","target-type":"url","url":{"id":"f0f0f0f0-0000-4000-8000-00000000000` + fmt.Sprint(i) + `","resource":"` + u + `"}}`
	}
	return `{"id":"a74b1b7f-71a5-4011-9441-d0b5e4122711","name":"sombr","rating":{"value":null,"votes-count":0},"tags":[],"genres":[],"relations":[` + strings.Join(relations, ",") + `]}`
}

func TestStoreCatalog_AnArtistIsAskedWithItsURLRelations(t *testing.T) {
	var seen []string
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/artist/" + storeSombrArtist: {answer: storeArtistLookup}}, &seen)

	if _, err := catalog.Artist(t.Context(), storeSombrArtist); err != nil {
		t.Fatalf("Artist: %v", err)
	}

	if len(seen) != 1 || !strings.Contains(seen[0], "inc=tags+genres+ratings+url-rels") {
		t.Errorf("requests = %v, want one artist lookup with its URL relations", seen)
	}
}

func TestStoreCatalog_TheAppleArtistIsTheOneAnAppleMusicOrITunesURLNames(t *testing.T) {
	cases := map[string]struct {
		urls []string
		want store.AppleArtistID
	}{
		"music.apple.com":            {[]string{"https://music.apple.com/us/artist/1065981054"}, "1065981054"},
		"itunes.apple.com with id":   {[]string{"https://itunes.apple.com/us/artist/billie-eilish/id1065981054"}, "1065981054"},
		"a name and a query":         {[]string{"https://music.apple.com/gb/artist/billie-eilish/1065981054?l=en"}, "1065981054"},
		"both naming one artist":     {[]string{"https://music.apple.com/us/artist/1065981054", "https://itunes.apple.com/us/artist/id1065981054"}, "1065981054"},
		"two different artists":      {[]string{"https://music.apple.com/us/artist/1065981054", "https://music.apple.com/us/artist/657515"}, ""},
		"an Apple album, not artist": {[]string{"https://music.apple.com/us/album/1450695723"}, ""},
		"another host":               {[]string{"https://www.deezer.com/artist/9635624", "https://music.apple.com.example.org/us/artist/1065981054"}, ""},
		"no URL":                     {nil, ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/artist/" + storeSombrArtist: {answer: artistWithURLs(c.urls...)}}, nil)

			got, err := catalog.Artist(t.Context(), storeSombrArtist)

			if err != nil || got.Apple != c.want {
				t.Errorf("Artist = %+v, %v; want Apple artist %q", got, err, c.want)
			}
		})
	}
}

func TestStoreCatalog_TheGeniusPageAndWikidataItemAreTheOnesTheURLsName(t *testing.T) {
	cases := map[string]struct {
		urls     []string
		genius   store.GeniusPage
		wikidata store.WikidataID
	}{
		"both":                         {[]string{"https://genius.com/artists/Drake", "https://www.wikidata.org/wiki/Q33240"}, "Drake", "Q33240"},
		"a trailing slash":             {[]string{"https://genius.com/artists/Playboi-carti/"}, "Playboi-carti", ""},
		"two Genius pages":             {[]string{"https://genius.com/artists/Drake", "https://genius.com/artists/Drizzy"}, "", ""},
		"a Genius song, not an artist": {[]string{"https://genius.com/Drake-gods-plan-lyrics"}, "", ""},
		"a page under the artist":      {[]string{"https://genius.com/artists/Drake/albums", "https://www.wikidata.org/wiki/Q33240/history"}, "", ""},
		"a Wikidata property":          {[]string{"https://www.wikidata.org/wiki/Property:P2373"}, "", ""},
		"another host":                 {[]string{"https://genius.com.example.org/artists/Drake", "https://wikidata.example.org/wiki/Q33240"}, "", ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/artist/" + storeSombrArtist: {answer: artistWithURLs(c.urls...)}}, nil)

			got, err := catalog.Artist(t.Context(), storeSombrArtist)

			if err != nil || got.Genius != c.genius || got.Wikidata != c.wikidata {
				t.Errorf("Artist = %+v, %v; want Genius %q and Wikidata %q", got, err, c.genius, c.wikidata)
			}
		})
	}
}

func TestStoreCatalog_AReleaseGroupsDetailsHoldItsTypeYearRatingAndCredits(t *testing.T) {
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/release-group/" + storeIbkhGroup: {answer: storeGroupLookup}}, nil)

	got, err := catalog.ReleaseGroup(t.Context(), storeIbkhGroup)

	if err != nil || got.Release != core.RecordTypeAlbum || got.Year != 2025 || got.Rating != (store.Rating{Value: 4, Votes: 1, Known: true}) || len(got.Credits) != 1 || len(got.Tags) != 1 {
		t.Errorf("ReleaseGroup = %+v, %v; want an album of 2025 rated 4, by sombr, with one genre", got, err)
	}
}

func TestStoreCatalog_EachReleaseOfAGroupHoldsItsYearBarcodeAndLabel(t *testing.T) {
	var seen []string
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/release": {answer: storeReleaseBrowse}}, &seen)

	got, err := catalog.Releases(t.Context(), storeIbkhGroup)

	want := []store.Release{{Year: 2025, Barcode: "093624838741", Label: "SMB Music"}, {Year: 2025}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("Releases = %+v, %v; want %+v", got, err, want)
	}
	if len(seen) != 1 || !strings.Contains(seen[0], "release-group="+storeIbkhGroup) {
		t.Errorf("requests = %v, want the releases browsed by release group", seen)
	}
}

func TestStoreCatalog_AThrottledAnswerIsARefusalCarryingItsRetryAfter(t *testing.T) {
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/recording/" + storeBtfRecording: {status: http.StatusServiceUnavailable}}, nil)

	_, err := catalog.Recording(t.Context(), storeBtfRecording)

	var refused *store.RefusedError
	if !errors.As(err, &refused) || refused.RetryAfter != time.Second {
		t.Errorf("err = %v, want a refusal with a Retry-After of 1s", err)
	}
}

func TestStoreCatalog_AServerErrorIsAnErrorButNotARefusal(t *testing.T) {
	catalog := storeCatalogAt(t, map[string]mbRoute{"/ws/2/recording/" + storeBtfRecording: {status: http.StatusInternalServerError}}, nil)

	_, err := catalog.Recording(t.Context(), storeBtfRecording)

	var refused *store.RefusedError
	if err == nil || errors.As(err, &refused) || errors.Is(err, store.ErrBusy) {
		t.Errorf("err = %v, want a plain error", err)
	}
}

type pacerSays struct{ err error }

func (p pacerSays) RoundTrip(*http.Request) (*http.Response, error) { return nil, p.err }

func TestStoreCatalog_APacerWithNoSpareCapacityIsBusyAndAHaltedLaneIsARefusal(t *testing.T) {
	busyCatalog, err := musicbrainz.NewStoreCatalog(&http.Client{Transport: pacerSays{fmt.Errorf("pace: %w", outbound.ErrNoSpareCapacity)}}, storeUserAgent)
	if err != nil {
		t.Fatal(err)
	}
	haltedCatalog, err := musicbrainz.NewStoreCatalog(&http.Client{Transport: pacerSays{fmt.Errorf("pace: %w", outbound.ErrBackgroundHalted)}}, storeUserAgent)
	if err != nil {
		t.Fatal(err)
	}

	_, busy := busyCatalog.Recording(t.Context(), storeBtfRecording)
	_, halted := haltedCatalog.Recording(t.Context(), storeBtfRecording)

	var refused *store.RefusedError
	if !errors.Is(busy, store.ErrBusy) || !errors.As(halted, &refused) {
		t.Errorf("errors = %v and %v, want busy and a refusal", busy, halted)
	}
}
