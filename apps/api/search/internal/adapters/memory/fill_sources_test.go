package memory_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/ports"
	"testing"
)

func TestCatalog_KeepsTheCatalogContract(t *testing.T) {
	contracttest.CatalogContract(t, func(*testing.T) ports.Catalog { return &memory.Catalog{} })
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
