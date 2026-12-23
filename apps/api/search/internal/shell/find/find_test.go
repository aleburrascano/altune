package find_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	shellfind "altune/api/search/internal/shell/find"
	shellstore "altune/api/search/internal/shell/store"
	"context"
	"errors"
	"testing"

	findcore "altune/api/search/internal/core/find"
)

func TestNew_RefusesAMissingCatalogOrMemory(t *testing.T) {
	_, noCatalog := shellfind.New(nil, shellstore.NoMemory{})
	_, noMemory := shellfind.New(&memory.LiveCatalog{}, nil)

	if !errors.Is(noCatalog, shellfind.ErrCatalogRequired) || !errors.Is(noMemory, shellfind.ErrMemoryRequired) {
		t.Errorf("errors = %v, %v; want a catalog and a memory required", noCatalog, noMemory)
	}
}

type markingMemory struct {
	remembered int
}

func (m *markingMemory) Recall(_ context.Context, copies findcore.Copies) (findcore.Copies, error) {
	for i := range copies.Results {
		copies.Results[i].Year = 2025
	}
	return copies, nil
}

func (m *markingMemory) Remember(_ context.Context, slate findcore.Slate) (findcore.Slate, error) {
	if slate.Top != nil {
		m.remembered++
	}
	return slate, nil
}

func TestFind_TheStoreFillsTheCopiesBeforeRankingAndRemembersTheSlate(t *testing.T) {
	catalog := &memory.LiveCatalog{Items: []findcore.Item{{
		Kind: findcore.KindAlbum, Title: "I Barely Know Her", Artists: []string{"sombr"}, Release: core.RecordTypeAlbum,
		Source: core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: "MPREb_Va0lfSWvZTo"},
	}}}
	mem := &markingMemory{}
	finder, err := shellfind.New(catalog, mem)
	if err != nil {
		t.Fatal(err)
	}
	query, err := findcore.NewQuery("i barely know her")
	if err != nil {
		t.Fatal(err)
	}

	slate, err := finder.Find(t.Context(), query)

	if err != nil || slate.Top == nil || slate.Top.Year != 2025 || mem.remembered != 1 {
		t.Errorf("Find = %+v, %v, remembered %d; want the recalled year on the top result and the slate remembered once", slate, err, mem.remembered)
	}
}
