package contracttest

import (
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/ports"
	"context"
	"errors"
	"testing"
)

const (
	ContractAlbumID      = "MPREb_mapleLow001"
	contractUnknownAlbum = "MPREb_AAAAAAAAAAA"
)

func AlbumCatalogContract(t *testing.T, newCatalog func(t *testing.T) ports.AlbumCatalog) {
	t.Helper()
	contracts := map[string]func(*testing.T, ports.AlbumCatalog){
		"the page names the album it was asked, with its title and artists":  contractAlbumNamesTheAlbum,
		"every track has a title, artists, a number and a source with an id": contractAlbumTracksAreComplete,
		"an album with no page is the unknown album error":                   contractAlbumUnknown,
		"a cancelled request is an error, not an empty page":                 contractAlbumRefusesACancelledRequest,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newCatalog(t)) })
	}
}

func contractAlbumID(t *testing.T, text string) album.ID {
	t.Helper()
	id, err := album.NewID(text)
	if err != nil {
		t.Fatalf("NewID: %v", err)
	}
	return id
}

func contractAlbumPage(t *testing.T, catalog ports.AlbumCatalog) album.Page {
	t.Helper()
	page, err := catalog.AlbumPage(t.Context(), contractAlbumID(t, ContractAlbumID))
	if err != nil {
		t.Fatalf("AlbumPage: %v", err)
	}
	return page
}

func contractAlbumNamesTheAlbum(t *testing.T, catalog ports.AlbumCatalog) {
	page := contractAlbumPage(t, catalog)

	if page.ID != contractAlbumID(t, ContractAlbumID) || page.Header.Title == "" || len(page.Header.Artists) == 0 || page.Source.ExternalID != ContractAlbumID {
		t.Errorf("page = %+v, want the album asked, its link, a title and its artists", page)
	}
}

func contractAlbumTracksAreComplete(t *testing.T, catalog ports.AlbumCatalog) {
	tracks := contractAlbumPage(t, catalog).Tracks

	if len(tracks) == 0 {
		t.Fatal("the page holds no track, so nothing was checked")
	}
	for i, track := range tracks {
		if track.Title == "" || len(track.Artists) == 0 || track.Number <= 0 || track.Source.Provider == "" || track.Source.ExternalID == "" {
			t.Errorf("track %d = %+v, want a title, artists, a number and a source with a provider and an id", i, track)
		}
	}
}

func contractAlbumUnknown(t *testing.T, catalog ports.AlbumCatalog) {
	_, err := catalog.AlbumPage(t.Context(), contractAlbumID(t, contractUnknownAlbum))

	if !errors.Is(err, album.ErrUnknownAlbum) {
		t.Errorf("AlbumPage = %v, want the unknown album error", err)
	}
}

func contractAlbumRefusesACancelledRequest(t *testing.T, catalog ports.AlbumCatalog) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := catalog.AlbumPage(ctx, contractAlbumID(t, ContractAlbumID))

	if err == nil || errors.Is(err, album.ErrUnknownAlbum) {
		t.Errorf("AlbumPage on a cancelled request = %v, want an error that is not the unknown album", err)
	}
}
