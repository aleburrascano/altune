package memory_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/ports"
	"testing"
)

func TestCatalog_KeepsTheRemoteCatalogContract(t *testing.T) {
	contracttest.RemoteCatalogContract(t, func(*testing.T) ports.RemoteCatalog { return &memory.Catalog{} })
}

func TestListens_KeepsTheListensContract(t *testing.T) {
	contracttest.ListensContract(t, func(*testing.T) ports.Listens { return &memory.Listens{} })
}

func TestCovers_KeepsTheCoversContract(t *testing.T) {
	contracttest.CoversContract(t, func(*testing.T) ports.Covers { return &memory.Covers{} })
}

func TestCredits_KeepsTheCreditsContract(t *testing.T) {
	contracttest.CreditsContract(t, func(*testing.T) ports.Credits { return &memory.Credits{} })
}

func TestAlbums_KeepsTheAlbumFinderContract(t *testing.T) {
	contracttest.AlbumFinderContract(t, func(*testing.T) ports.AlbumFinder { return &memory.Albums{} })
}
