package find_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	shellfind "altune/api/search/internal/shell/find"
	shellstore "altune/api/search/internal/shell/store"
	"altune/api/search/searchtest"
	"altune/api/shared/ids"
	"context"
	"errors"
	"testing"

	findcore "altune/api/search/internal/core/find"
)

func TestNew_RefusesAMissingCatalogOrMemory(t *testing.T) {
	deps := searchtest.FindDeps(t, memory.NewTracker(t), &memory.LiveCatalog{}, shellstore.NoMemory{}, &memory.FakeEventStore{})
	withoutCatalog, withoutMemory := deps, deps
	withoutCatalog.Catalog, withoutMemory.Memory = nil, nil
	_, noCatalog := shellfind.New(withoutCatalog)
	_, noMemory := shellfind.New(withoutMemory)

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
	finder, err := shellfind.New(searchtest.FindDeps(t, memory.NewTracker(t), catalog, mem, &memory.FakeEventStore{}))
	if err != nil {
		t.Fatal(err)
	}
	query, err := findcore.NewQuery("i barely know her")
	if err != nil {
		t.Fatal(err)
	}

	slate, err := finder.Find(t.Context(), ids.SystemUserId(), query)

	if err != nil || slate.Top == nil || slate.Top.Year != 2025 || mem.remembered != 1 {
		t.Errorf("Find = %+v, %v, remembered %d; want the recalled year on the top result and the slate remembered once", slate, err, mem.remembered)
	}
}
