package memory_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/ports"
	"testing"
)

func link(id string) core.ProviderLink {
	return core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: core.ProviderExternalID(id)}
}

func TestArtistCatalog_KeepsTheArtistCatalogContract(t *testing.T) {
	contracttest.ArtistCatalogContract(t, func(t *testing.T) ports.ArtistCatalog {
		channel, err := artist.NewChannel(contracttest.ContractArtistChannel)
		if err != nil {
			t.Fatalf("NewChannel: %v", err)
		}
		page := artist.Page{
			Channel:  channel,
			Header:   artist.Header{Name: "Maple Sails"},
			TopSongs: []find.Item{{Kind: find.KindTrack, Title: "Harbour Song 1", Source: link("mapleSong01")}},
			Albums:   artist.Releases{Items: []find.Item{{Kind: find.KindAlbum, Title: "Low Water", Source: link("MPREb_mapleAlbum01")}}},
			Singles:  artist.Releases{Items: []find.Item{{Kind: find.KindAlbum, Title: "Tide", Release: core.RecordTypeSingle, Source: link("MPREb_mapleSingle01")}}},
			Fans:     []find.Item{{Kind: find.KindArtist, Title: "Quiet Ferry", Source: link("UCquietFerryChannel00001")}},
		}
		return &memory.ArtistCatalog{Pages: map[artist.Channel]artist.Page{channel: page}}
	})
}
