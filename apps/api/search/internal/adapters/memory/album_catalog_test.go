package memory_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/ports"
	"testing"
)

func TestAlbumCatalog_KeepsTheAlbumCatalogContract(t *testing.T) {
	contracttest.AlbumCatalogContract(t, func(t *testing.T) ports.AlbumCatalog {
		id, err := album.NewID(contracttest.ContractAlbumID)
		if err != nil {
			t.Fatalf("NewID: %v", err)
		}
		page := album.Page{
			ID:     id,
			Source: link(contracttest.ContractAlbumID),
			Header: album.Header{Title: "Low Water", Artists: []string{"Maple Sails"}},
			Tracks: []album.Track{{Title: "Harbour Song 1", Artists: []string{"Maple Sails"}, Number: 1, Source: link("mapleSong01")}},
		}
		return &memory.AlbumCatalog{Pages: map[album.ID]album.Page{id: page}}
	})
}
