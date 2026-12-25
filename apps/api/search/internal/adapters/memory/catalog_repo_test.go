package memory_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core/catalog"
	"testing"
)

func TestCatalogMirror_KeepsTheCatalogMirrorContract(t *testing.T) {
	contracttest.CatalogMirrorContract(t, func(*testing.T) contracttest.MirrorRig {
		m := memory.NewCatalogMirror()
		return contracttest.MirrorRig{Mirror: m, Local: m, Rows: func(_ *testing.T, table string) [][]catalog.Cell { return m.Rows(table) }}
	})
}
