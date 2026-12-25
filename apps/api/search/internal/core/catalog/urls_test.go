package catalog_test

import (
	"altune/api/search/internal/core/catalog"
	"slices"
	"testing"
)

func TestKindOfURL_KeepsYouTubeChannelsAppleArtistsGeniusArtistsAndWikidataItemsOnly(t *testing.T) {
	cases := map[string]catalog.URLKind{
		"https://www.youtube.com/channel/UCxT2xdKl8a8KOCUb7DqJO1Q":   catalog.URLYouTubeChannel,
		"https://music.youtube.com/channel/UCxT2xdKl8a8KOCUb7DqJO1Q": catalog.URLYouTubeChannel,
		"http://youtube.com/channel/UCxT2xdKl8a8KOCUb7DqJO1Q/":       catalog.URLYouTubeChannel,
		"https://www.youtube.com/user/daftpunkalive":                 catalog.URLNotKept,
		"https://www.youtube.com/channel/UCshort":                    catalog.URLNotKept,
		"https://music.apple.com/us/artist/daft-punk/5468295":        catalog.URLAppleArtist,
		"https://itunes.apple.com/us/artist/id5468295":               catalog.URLAppleArtist,
		"https://music.apple.com/us/album/discovery/697194953":       catalog.URLNotKept,
		"https://genius.com/artists/Daft-punk":                       catalog.URLGeniusArtist,
		"https://genius.com/Daft-punk-one-more-time-lyrics":          catalog.URLNotKept,
		"https://www.wikidata.org/wiki/Q185828":                      catalog.URLWikidataItem,
		"https://www.wikidata.org/wiki/Property:P2373":               catalog.URLNotKept,
		"https://www.discogs.com/artist/1289":                        catalog.URLNotKept,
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
