package deezer_test

import (
	"altune/api/search/internal/adapters/deezer"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/domain"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func albumFactsServer(t *testing.T, upc string) *deezer.DeezerAlbumFacts {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/album/99" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"id": 99, "upc": "` + upc + `", "label": "Def Jam", "record_type": "album"}`))
	}))
	t.Cleanup(server.Close)
	return deezer.NewDeezerAlbumFacts(deezer.NewDeezerAdapter(contracttest.NewClient(server.URL)))
}

func deezerAlbum(id string) domain.SourceRef {
	return domain.SourceRef{Provider: domain.ProviderDeezer, ExternalID: domain.ProviderExternalID(id), Kind: domain.ResultKindAlbum}
}

func TestDeezerAlbumFacts_ReturnsTheAlbumsUPC(t *testing.T) {
	facts, err := albumFactsServer(t, "012345678905").Fetch(t.Context(), deezerAlbum("99"))

	if err != nil || len(facts.UPCs) != 1 || facts.UPCs[0] != "012345678905" {
		t.Fatalf("Fetch = (%+v, %v), want the album's UPC", facts, err)
	}
}

func TestDeezerAlbumFacts_DropsAUPCWithABadCheckDigit(t *testing.T) {
	facts, err := albumFactsServer(t, "012345678906").Fetch(t.Context(), deezerAlbum("99"))

	if err != nil || !facts.Empty() {
		t.Fatalf("Fetch = (%+v, %v), want no facts for a bad UPC", facts, err)
	}
}

func TestDeezerAlbumFacts_FailsWhenTheDetailCallFails(t *testing.T) {
	if _, err := albumFactsServer(t, "012345678905").Fetch(t.Context(), deezerAlbum("404")); err == nil {
		t.Fatal("Fetch of an unknown album returned no error")
	}
}

func TestDeezerAlbumFacts_RefusesAnItemItDoesNotServe(t *testing.T) {
	track := domain.SourceRef{Provider: domain.ProviderDeezer, ExternalID: "99", Kind: domain.ResultKindTrack}

	_, err := albumFactsServer(t, "012345678905").Fetch(t.Context(), track)

	if !errors.Is(err, domain.ErrNoFactFetcher) {
		t.Fatalf("Fetch of a track = %v, want ErrNoFactFetcher", err)
	}
}
