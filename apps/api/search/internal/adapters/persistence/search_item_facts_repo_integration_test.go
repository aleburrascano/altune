package persistence_test

import (
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/timingtest"
	"fmt"
	"slices"
	"testing"
)

const overlapRounds = 25

func factRef(round, item int) domain.SourceRef {
	return domain.SourceRef{Provider: domain.ProviderDeezer, ExternalID: domain.ProviderExternalID(fmt.Sprintf("overlap-%d-%d", round, item)), Kind: domain.ResultKindTrack}
}

func factObservations(round, items, salt int) []domain.Observation {
	out := make([]domain.Observation, 0, items)
	for i := range items {
		isrc := fmt.Sprintf("USRC1%07d", salt*1_000_000+round*1_000+i)
		out = append(out, domain.Observation{Ref: factRef(round, i), Origin: domain.FactOriginListing, Facts: domain.ItemFacts{ISRCs: []string{isrc}}})
	}
	return out
}

func observeTogether(t *testing.T, repo *persistence.PostgresFactsRepository, first, second []domain.Observation) {
	t.Helper()
	start := make(chan struct{})
	errs := make([]error, 2)
	group := timingtest.NewGroup(t)
	for i, batch := range [][]domain.Observation{first, second} {
		group.Go(t.Context(), func() {
			<-start
			errs[i] = repo.Observe(t.Context(), batch)
		})
	}
	close(start)
	group.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("Observe call %d failed while another overlapped it: %v", i+1, err)
		}
	}
}

func wipeFacts(t *testing.T, repo *persistence.PostgresFactsRepository) {
	t.Helper()
	pool := dbtest.Pool(t)
	wipe := func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM search_item_facts WHERE external_id LIKE 'overlap-%'`)
	}
	wipe()
	t.Cleanup(wipe)
}

func TestPostgresFactsRepository_TwoOverlappingObservesInOppositeOrdersNeitherDeadlockNorFail(t *testing.T) {
	dbtest.RequireIntegration(t)
	repo := persistence.NewPostgresFactsRepository(dbtest.Pool(t), clock.Now)
	wipeFacts(t, repo)
	for round := range overlapRounds {
		forward := factObservations(round, 40, 0)
		backward := slices.Clone(forward)
		slices.Reverse(backward)

		observeTogether(t, repo, forward, backward)
	}

	got, err := repo.FactsFor(t.Context(), []domain.SourceRef{factRef(0, 0), factRef(overlapRounds-1, 39)})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("read back facts for %d of 2 items after the overlapping writes", len(got))
	}
}

func TestPostgresFactsRepository_RecordingsOfISRCs_ReadsOnlyMusicBrainzTrackRecordingsOfTheAskedCodes(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresFactsRepository(pool, clock.Now)
	ctx := t.Context()
	cleanup := func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM search_item_facts WHERE external_id LIKE 'recording-%'`)
	}
	cleanup()
	t.Cleanup(cleanup)
	observe := func(provider domain.Provider, id, isrc string) domain.Observation {
		return domain.Observation{
			Ref:    domain.SourceRef{Provider: provider, ExternalID: domain.ProviderExternalID(id), Kind: domain.ResultKindTrack},
			Origin: domain.FactOriginDetail, Facts: domain.ItemFacts{ISRCs: []string{isrc}},
		}
	}
	err := repo.Observe(ctx, []domain.Observation{
		observe(domain.ProviderMusicBrainz, "recording-a", "USRC17000001"),
		observe(domain.ProviderMusicBrainz, "recording-b", "USRC17000002"),
		observe(domain.ProviderDeezer, "recording-deezer", "USRC17000001"),
	})
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}

	got, err := repo.RecordingsOfISRCs(ctx, []string{"USRC17000001", "USRC17000099"})
	if err != nil {
		t.Fatalf("RecordingsOfISRCs: %v", err)
	}

	if len(got) != 1 || !slices.Equal(got["USRC17000001"], []string{"recording-a"}) {
		t.Errorf("index = %v, want only the MusicBrainz recording of the one known code", got)
	}
	empty, err := repo.RecordingsOfISRCs(ctx, nil)
	if err != nil || len(empty) != 0 {
		t.Errorf("no codes gave %v, %v, want an empty index", empty, err)
	}
}

func TestPostgresFactsRepository_TwoOverlappingObservesOfDifferentValuesLeaveOneActiveValuePerItem(t *testing.T) {
	dbtest.RequireIntegration(t)
	repo := persistence.NewPostgresFactsRepository(dbtest.Pool(t), clock.Now)
	wipeFacts(t, repo)
	const items = 20
	refs := make([]domain.SourceRef, 0, overlapRounds*items)
	for round := range overlapRounds {
		for i := range items {
			refs = append(refs, factRef(round, i))
		}
		a := factObservations(round, items, 1)
		b := factObservations(round, items, 2)
		slices.Reverse(b)

		observeTogether(t, repo, a, b)
	}

	got, err := repo.FactsFor(t.Context(), refs)
	if err != nil {
		t.Fatal(err)
	}
	for _, ref := range refs {
		if n := len(got[ref].ISRCs); n != 1 {
			t.Fatalf("%v holds %d active ISRCs after two overlapping listings, want the later one to have retracted the earlier", ref, n)
		}
	}
}
