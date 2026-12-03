package deezer_test

import (
	"altune/go-api/internal/search/internal/adapters/deezer"
	"altune/go-api/internal/search/internal/contracttest"
	"altune/go-api/internal/search/internal/domain"
	"net/http/httptest"
	"testing"
)

func TestProviderContracts(t *testing.T) {
	contracttest.RunContracts(t, []contracttest.Contract{
		{
			Name:   "deezer track",
			Golden: "contract_deezer_track.json",
			Search: func(t *testing.T, srv *httptest.Server) ([]domain.SearchResult, error) {
				return deezer.NewDeezerAdapter(contracttest.NewClient(srv.URL)).Search(t.Context(), "bohemian rhapsody", contracttest.TrackKinds())
			},
			Required: func(t *testing.T, r domain.SearchResult) {
				if r.ISRC == "" {
					t.Error("ISRC empty — merge's identifier tier consumes it")
				}
				if !r.Duration.Known() {
					t.Error("Duration zero — track detail consumes it")
				}
				if r.Album == "" {
					t.Error("Album empty — identity bridge consumes it")
				}
				if r.DeezerAlbumID == "" {
					t.Error("DeezerAlbumID empty — album-tracks lookup consumes it")
				}
				if r.ProviderRank == 0 {
					t.Error("ProviderRank zero — ranking signal consumes it")
				}
			},
		},
	})
}

func TestProviderContracts_ArtistAndAlbum(t *testing.T) {
	contracttest.RunContracts(t, []contracttest.Contract{
		{
			Name:   "deezer artist",
			Golden: "contract_deezer_artist.json",
			Search: func(t *testing.T, srv *httptest.Server) ([]domain.SearchResult, error) {
				return deezer.NewDeezerAdapter(contracttest.NewClient(srv.URL)).Search(t.Context(), "radiohead", contracttest.ArtistKinds())
			},
			Required: func(t *testing.T, r domain.SearchResult) {
				if r.FanCount == 0 {
					t.Error("FanCount zero — artist prominence consumes it")
				}
			},
		},
		{
			Name:   "deezer album",
			Golden: "contract_deezer_album.json",
			Search: func(t *testing.T, srv *httptest.Server) ([]domain.SearchResult, error) {
				return deezer.NewDeezerAdapter(contracttest.NewClient(srv.URL)).Search(t.Context(), "ok computer", contracttest.AlbumKinds())
			},
			Required: func(t *testing.T, r domain.SearchResult) {
				if r.ReleaseDate == "" {
					t.Error("ReleaseDate empty — discography ordering consumes it")
				}
				if r.TrackCount == 0 {
					t.Error("TrackCount zero — album detail consumes it")
				}
				if r.RecordType == "" {
					t.Error("RecordType missing — discography bucketing consumes it")
				}
			},
		},
	})
}

func TestAdapterNames(t *testing.T) {
	tests := []struct {
		got, want domain.ProviderName
	}{
		{(&deezer.DeezerAdapter{}).Name(), domain.ProviderDeezer},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("Name() = %v, want %v", tt.got, tt.want)
		}
	}
}

func TestAdapterSupportedKinds_allThree(t *testing.T) {
	for name, kinds := range map[string]map[domain.ResultKind]bool{
		"deezer": (&deezer.DeezerAdapter{}).SupportedKinds(),
	} {
		if !kinds[domain.ResultKindTrack] || !kinds[domain.ResultKindAlbum] || !kinds[domain.ResultKindArtist] {
			t.Errorf("%s SupportedKinds = %v, want track+album+artist", name, kinds)
		}
	}
}

func TestArtworkSourceTags(t *testing.T) {
	tests := []struct {
		got  domain.ProviderKey
		want string
	}{
		{(&deezer.DeezerAdapter{}).ArtworkSource(), "deezer"},
	}
	for _, tt := range tests {
		if tt.got.String() != tt.want {
			t.Errorf("ArtworkSource = %q, want %q", tt.got, tt.want)
		}
	}
}
