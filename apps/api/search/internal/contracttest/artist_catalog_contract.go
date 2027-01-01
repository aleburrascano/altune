package contracttest

import (
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/ports"
	"context"
	"errors"
	"testing"
)

const (
	ContractArtistChannel = "UCmapleSailsChannel00001"
	contractUnknownArtist = "UCnobodyKnowsThis0000001"
)

func ArtistCatalogContract(t *testing.T, newCatalog func(t *testing.T) ports.ArtistCatalog) {
	t.Helper()
	contracts := map[string]func(*testing.T, ports.ArtistCatalog){
		"the page names the channel it was asked":                     contractArtistNamesTheChannel,
		"every item has a kind, a title and a source with an id":      contractArtistItemsAreComplete,
		"a channel with no artist page is the unknown artist error":   contractArtistUnknown,
		"a cancelled request is an error, not an empty page":          contractArtistRefusesACancelledRequest,
		"top songs are tracks, releases are albums, fans are artists": contractArtistKinds,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newCatalog(t)) })
	}
}

func contractChannel(t *testing.T, text string) artist.Channel {
	t.Helper()
	channel, err := artist.NewChannel(text)
	if err != nil {
		t.Fatalf("NewChannel: %v", err)
	}
	return channel
}

func contractPage(t *testing.T, catalog ports.ArtistCatalog) artist.Page {
	t.Helper()
	page, err := catalog.ArtistPage(t.Context(), contractChannel(t, ContractArtistChannel))
	if err != nil {
		t.Fatalf("ArtistPage: %v", err)
	}
	return page
}

func contractArtistNamesTheChannel(t *testing.T, catalog ports.ArtistCatalog) {
	page := contractPage(t, catalog)

	if page.Channel != contractChannel(t, ContractArtistChannel) || page.Header.Name == "" {
		t.Errorf("page = %+v, want the channel asked and the artist's name", page.Header)
	}
}

func pageItems(page artist.Page) []find.Item {
	items := append([]find.Item{}, page.TopSongs...)
	items = append(items, page.Albums.Items...)
	items = append(items, page.Singles.Items...)
	return append(items, page.Fans...)
}

func contractArtistItemsAreComplete(t *testing.T, catalog ports.ArtistCatalog) {
	items := pageItems(contractPage(t, catalog))

	if len(items) == 0 {
		t.Fatal("the page holds no item, so nothing was checked")
	}
	for i, item := range items {
		if item.Kind == 0 || item.Title == "" || item.Source.Provider == "" || item.Source.ExternalID == "" {
			t.Errorf("item %d = %+v, want a kind, a title and a source with a provider and an id", i, item)
		}
	}
}

func contractArtistKinds(t *testing.T, catalog ports.ArtistCatalog) {
	page := contractPage(t, catalog)

	check := func(name string, items []find.Item, kind find.Kind) {
		if len(items) == 0 {
			t.Errorf("%s holds no item, so nothing was checked", name)
		}
		for _, item := range items {
			if item.Kind != kind {
				t.Errorf("%s item %+v, want kind %d", name, item, kind)
			}
		}
	}
	check("top songs", page.TopSongs, find.KindTrack)
	check("albums", page.Albums.Items, find.KindAlbum)
	check("singles", page.Singles.Items, find.KindAlbum)
	check("fans", page.Fans, find.KindArtist)
}

func contractArtistUnknown(t *testing.T, catalog ports.ArtistCatalog) {
	_, err := catalog.ArtistPage(t.Context(), contractChannel(t, contractUnknownArtist))

	if !errors.Is(err, artist.ErrUnknownArtist) {
		t.Errorf("ArtistPage = %v, want the unknown artist error", err)
	}
}

func contractArtistRefusesACancelledRequest(t *testing.T, catalog ports.ArtistCatalog) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := catalog.ArtistPage(ctx, contractChannel(t, ContractArtistChannel))

	if err == nil || errors.Is(err, artist.ErrUnknownArtist) {
		t.Errorf("ArtistPage on a cancelled request = %v, want an error that is not the unknown artist", err)
	}
}
