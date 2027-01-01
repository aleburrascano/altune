package coverartarchive_test

import (
	"altune/api/search/internal/adapters/coverartarchive"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

const group core.MusicBrainzID = "c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f"

func coversAt(t *testing.T, status int, seen *[]string) *coverartarchive.StoreCovers {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if seen != nil {
			*seen = append(*seen, r.Method+" "+r.URL.Path)
		}
		if status == http.StatusTemporaryRedirect {
			w.Header().Set("Location", "https://archive.org/download/mbid-x/mbid-x-1_thumb500.jpg")
		}
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	covers, err := coverartarchive.NewStoreCovers(contracttest.NewClient(srv.URL))
	if err != nil {
		t.Fatalf("NewStoreCovers: %v", err)
	}
	return covers
}

func TestStoreCovers_KeepsTheCoversContract(t *testing.T) {
	contracttest.CoversContract(t, func(t *testing.T) ports.Covers { return coversAt(t, http.StatusNotFound, nil) })
}

func TestNewStoreCovers_RefusesAMissingClient(t *testing.T) {
	if _, err := coverartarchive.NewStoreCovers(nil); !errors.Is(err, coverartarchive.ErrStoreClientRequired) {
		t.Errorf("err = %v, want a client required", err)
	}
}

func TestStoreCovers_AFrontThatRedirectsIsFoundAtItsCoverArtArchiveAddress(t *testing.T) {
	var seen []string
	covers := coversAt(t, http.StatusTemporaryRedirect, &seen)

	cover, err := covers.Front(t.Context(), group)

	want := "https://coverartarchive.org/release-group/c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f/front-500"
	if err != nil || !cover.Found || cover.URL != want {
		t.Errorf("Front = %+v, %v; want found at %s", cover, err, want)
	}
	if len(seen) != 1 || seen[0] != "HEAD /release-group/c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f/front-500" {
		t.Errorf("requests = %v, want one HEAD of the front, the redirect not followed", seen)
	}
}

func TestStoreCovers_AServerErrorIsAnErrorNotAMissingCover(t *testing.T) {
	cover, err := coversAt(t, http.StatusBadGateway, nil).Front(t.Context(), group)

	if err == nil || cover.Found {
		t.Errorf("Front = %+v, %v; want an error", cover, err)
	}
}
