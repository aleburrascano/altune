package catalog_test

import (
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/core/store"
	"slices"
	"testing"
)

func TestKindOfURL_KeepsYouTubeChannelsAppleArtistsGeniusArtistsAndWikidataItemsOnly(t *testing.T) {
	cases := map[string]catalog.URLKind{
		"https://www.youtube.com/channel/UCxT2xdKl8a8KOCUb7DqJO1Q":        catalog.URLYouTubeChannel,
		"https://music.youtube.com/channel/UCxT2xdKl8a8KOCUb7DqJO1Q":      catalog.URLYouTubeChannel,
		"http://youtube.com/channel/UCxT2xdKl8a8KOCUb7DqJO1Q/":            catalog.URLYouTubeChannel,
		"https://www.youtube.com/user/daftpunkalive":                      catalog.URLNotKept,
		"https://www.youtube.com/channel/UCshort":                         catalog.URLNotKept,
		"https://music.apple.com/us/artist/daft-punk/5468295":             catalog.URLAppleArtist,
		"https://itunes.apple.com/us/artist/id5468295":                    catalog.URLAppleArtist,
		"https://music.apple.com/us/album/discovery/697194953":            catalog.URLNotKept,
		"https://genius.com/artists/Daft-punk":                            catalog.URLGeniusArtist,
		"https://genius.com/Daft-punk-one-more-time-lyrics":               catalog.URLNotKept,
		"https://www.wikidata.org/wiki/Q185828":                           catalog.URLWikidataItem,
		"https://www.wikidata.org/wiki/Property:P2373":                    catalog.URLNotKept,
		"https://www.discogs.com/artist/1289":                             catalog.URLNotKept,
		"https://music.apple.com/gb/artist/billie-eilish/1065981054?l=en": catalog.URLAppleArtist,
		"https://music.apple.com.example.org/us/artist/1065981054":        catalog.URLNotKept,
		"https://genius.com/artists/Playboi-carti/":                       catalog.URLGeniusArtist,
		"https://genius.com/artists/Drake/albums":                         catalog.URLNotKept,
		"https://genius.com.example.org/artists/Drake":                    catalog.URLNotKept,
		"https://www.wikidata.org/wiki/Q33240/history":                    catalog.URLNotKept,
		"https://wikidata.example.org/wiki/Q33240":                        catalog.URLNotKept,
	}
	for url, want := range cases {
		if got := catalog.KindOfURL(url); got != want {
			t.Errorf("KindOfURL(%q) = %d, want %d", url, got, want)
		}
	}
}

func TestChannelURLs_AreTheChannelsWWWAndMusicAddresses(t *testing.T) {
	got := catalog.ChannelURLs("UCxT2xdKl8a8KOCUb7DqJO1Q")

	want := []string{"https://www.youtube.com/channel/UCxT2xdKl8a8KOCUb7DqJO1Q", "https://music.youtube.com/channel/UCxT2xdKl8a8KOCUb7DqJO1Q"}
	if !slices.Equal(got, want) {
		t.Errorf("ChannelURLs = %v, want %v", got, want)
	}
}

func TestLinksOf_ReadsTheAppleArtistGeniusPageAndWikidataItemTheURLsName(t *testing.T) {
	got := catalog.LinksOf([]string{
		"https://www.youtube.com/channel/UCxT2xdKl8a8KOCUb7DqJO1Q",
		"https://music.apple.com/us/artist/daft-punk/5468295",
		"https://itunes.apple.com/us/artist/id5468295",
		"https://genius.com/artists/Daft-punk",
		"https://www.wikidata.org/wiki/Q185828",
	})

	if got.Apple != "5468295" || got.Genius != "Daft-punk" || got.Wikidata != "Q185828" {
		t.Errorf("LinksOf = %+v, want Apple 5468295, Genius Daft-punk and Wikidata Q185828", got)
	}
}

func TestLinksOf_TheAppleArtistIsTheOneAnAppleMusicOrITunesURLNames(t *testing.T) {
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
			if got := catalog.LinksOf(c.urls); got.Apple != c.want {
				t.Errorf("LinksOf(%v) = %+v, want Apple artist %q", c.urls, got, c.want)
			}
		})
	}
}

func TestLinksOf_TheGeniusPageAndWikidataItemAreTheOnesTheURLsName(t *testing.T) {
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
			if got := catalog.LinksOf(c.urls); got.Genius != c.genius || got.Wikidata != c.wikidata {
				t.Errorf("LinksOf(%v) = %+v, want Genius %q and Wikidata %q", c.urls, got, c.genius, c.wikidata)
			}
		})
	}
}

func TestLinksOf_TwoDifferentIdsOfOneKindNameNone(t *testing.T) {
	got := catalog.LinksOf([]string{
		"https://music.apple.com/us/artist/daft-punk/5468295",
		"https://music.apple.com/us/artist/thomas-bangalter/2911342",
		"https://www.wikidata.org/wiki/Q185828",
		"https://www.wikidata.org/wiki/Q312520",
		"https://genius.com/artists/Daft-punk",
	})

	if got.Apple != "" || got.Wikidata != "" || got.Genius != "Daft-punk" {
		t.Errorf("LinksOf = %+v, want no Apple id, no Wikidata item and the one Genius page", got)
	}
}
