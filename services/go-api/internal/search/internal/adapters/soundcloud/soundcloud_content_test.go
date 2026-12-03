package soundcloud_test

import (
	"altune/go-api/internal/search/internal/adapters/soundcloud"
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/shared/dbtest"
	"net/http"
	"testing"
	"time"
)

func TestSoundCloudDiscographyLive(t *testing.T) {
	if dbtest.Getenv("SC_LIVE") != "1" {
		t.Skip("set SC_LIVE=1")
	}
	a := mustSoundCloudAPI(t, &http.Client{Timeout: 20 * time.Second}, soundcloud.NoFallback{})
	ctx := t.Context()

	albums, err := a.GetArtistAlbums(ctx, domain.ProviderSoundCloud, "che")
	if err != nil {
		t.Fatalf("GetArtistAlbums(handle): %v", err)
	}
	var eps, singles int
	var has14 bool
	for _, r := range albums {
		if r.RecordType == "single" {
			singles++
		} else {
			eps++
		}
		if r.Title == "14 HAHAHA LOL" {
			has14 = true
		}
	}
	t.Logf("discography: %d total (%d playlists/EPs, %d standalone singles); '14 HAHAHA LOL' present=%v",
		len(albums), eps, singles, has14)
	if !has14 {
		t.Errorf("expected the standalone single '14 HAHAHA LOL' in the discography")
	}
	if singles == 0 {
		t.Errorf("expected standalone singles, got none")
	}
}

func TestSoundCloudAlbumTracksLive(t *testing.T) {
	if dbtest.Getenv("SC_LIVE") != "1" {
		t.Skip("set SC_LIVE=1")
	}
	a := mustSoundCloudAPI(t, &http.Client{Timeout: 20 * time.Second}, soundcloud.NoFallback{})
	ctx := t.Context()

	albums, err := a.GetArtistAlbums(ctx, domain.ProviderSoundCloud, "che")
	if err != nil {
		t.Fatalf("GetArtistAlbums: %v", err)
	}
	var singleID, epID domain.ProviderExternalID
	for _, r := range albums {
		if r.Title == "14 HAHAHA LOL" && len(r.Sources) > 0 {
			singleID = r.Sources[0].ExternalID
		}
		if r.RecordType == "ep" && epID == "" && len(r.Sources) > 0 {
			epID = r.Sources[0].ExternalID
		}
	}
	if singleID == "" {
		t.Fatal("did not find '14 HAHAHA LOL' to test")
	}

	single, err := a.GetAlbumTracks(ctx, domain.ProviderSoundCloud, string(singleID))
	if err != nil {
		t.Fatalf("GetAlbumTracks(single): %v", err)
	}
	t.Logf("single %s -> %d track(s); first %q", singleID, len(single), titleOf(single))
	if len(single) != 1 || single[0].Title != "14 HAHAHA LOL" {
		t.Errorf("single tracklist = %+v, want just [14 HAHAHA LOL]", single)
	}

	if epID != "" {
		ep, err := a.GetAlbumTracks(ctx, domain.ProviderSoundCloud, string(epID))
		if err != nil {
			t.Fatalf("GetAlbumTracks(ep): %v", err)
		}
		t.Logf("ep %s -> %d track(s); first %q", epID, len(ep), titleOf(ep))
		if len(ep) == 0 {
			t.Errorf("EP tracklist empty")
		}
	}
}

func titleOf(rs []domain.SearchResult) string {
	if len(rs) == 0 {
		return ""
	}
	return rs[0].Title
}
