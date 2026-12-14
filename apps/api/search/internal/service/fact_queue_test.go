package service_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"altune/api/search/searchtest"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"testing"
)

const queueUPC = "012345678905"

func albumWithoutUPC() domain.SearchResult {
	return memory.AlbumFrom(domain.ProviderDeezer, "dz-1", "Fully Loaded")
}

func albumRef() domain.SourceRef {
	return domain.SourceRef{Provider: domain.ProviderDeezer, ExternalID: "dz-1", Kind: domain.ResultKindAlbum}
}

func fetchingSearch(t *testing.T, bg *background.Tracker, facts *memory.FakeFacts, fetcher *memory.FakeFetcher, results ...domain.SearchResult) *service.SearchService {
	t.Helper()
	p := &memory.CountingProvider{Provider: domain.ProviderDeezer, Results: results}
	breaker := service.NewCircuitBreaker(clock.Now)
	return searchtest.NewSearchServiceWith(t, bg, []ports.SearchProvider{p}, breaker, func(c *service.Collaborators) {
		c.Facts = searchtest.NewFactsFetching(t, bg, breaker, facts, factsTimeout, fetcher)
	})
}

func detailObservations(facts *memory.FakeFacts) []domain.Observation {
	var detail []domain.Observation
	for _, o := range facts.Observed() {
		if o.Origin == domain.FactOriginDetail {
			detail = append(detail, o)
		}
	}
	return detail
}

func TestFactQueue_AnItemWithNoIdIsFetchedInTheBackgroundLaneAndObserved(t *testing.T) {
	bg := memory.NewTracker(t)
	facts := &memory.FakeFacts{}
	fetcher := &memory.FakeFetcher{Facts: map[domain.SourceRef]domain.ItemFacts{albumRef(): {UPCs: []string{queueUPC}}}}
	svc := fetchingSearch(t, bg, facts, fetcher, albumWithoutUPC())

	runSearch(t, svc, "fully loaded")
	bg.Wait()

	detail := detailObservations(facts)
	if len(detail) != 1 || detail[0].Ref != albumRef() || detail[0].Facts.UPCs[0] != queueUPC {
		t.Fatalf("detail observations = %+v, want the fetched UPC for deezer dz-1", detail)
	}
	if !fetcher.AllInTheBackgroundLane() {
		t.Error("a fetch ran outside the background lane")
	}
}

func TestFactQueue_AnItemTheStoreAlreadyHoldsIsNotFetched(t *testing.T) {
	bg := memory.NewTracker(t)
	facts := &memory.FakeFacts{Found: map[domain.SourceRef]domain.ItemFacts{albumRef(): {UPCs: []string{queueUPC}}}}
	fetcher := &memory.FakeFetcher{}
	svc := fetchingSearch(t, bg, facts, fetcher, albumWithoutUPC())

	runSearch(t, svc, "fully loaded")
	bg.Wait()

	if got := fetcher.Fetched(); len(got) != 0 {
		t.Fatalf("fetched %v, want nothing for an item the store holds", got)
	}
}

func TestFactQueue_AnItemTheStoreCouldNotBeReadForIsNotFetched(t *testing.T) {
	bg := memory.NewTracker(t)
	facts := &memory.FakeFacts{Hang: true}
	fetcher := &memory.FakeFetcher{}
	svc := fetchingSearch(t, bg, facts, fetcher, albumWithoutUPC())

	runSearch(t, svc, "fully loaded")
	bg.Wait()

	if got := fetcher.Fetched(); len(got) != 0 {
		t.Fatalf("fetched %v, want no fetch while the store's answer is unknown", got)
	}
}

func TestFactQueue_ARefusedFetchStoresNothingAndRunsAgainWhenTheItemIsSeenAgain(t *testing.T) {
	bg := memory.NewTracker(t)
	facts := &memory.FakeFacts{}
	fetcher := &memory.FakeFetcher{
		RefuseFirst: 1,
		Facts:       map[domain.SourceRef]domain.ItemFacts{albumRef(): {UPCs: []string{queueUPC}}},
	}
	svc := fetchingSearch(t, bg, facts, fetcher, albumWithoutUPC())

	runSearch(t, svc, "fully loaded")
	bg.Wait()
	if got := detailObservations(facts); len(got) != 0 {
		t.Fatalf("detail observations after a refusal = %+v, want none", got)
	}

	runSearch(t, svc, "fully loaded")
	bg.Wait()

	if got := fetcher.Fetched(); len(got) != 2 {
		t.Fatalf("fetches = %d, want the refused one retried on the next sighting", len(got))
	}
	if got := detailObservations(facts); len(got) != 1 {
		t.Fatalf("detail observations = %+v, want the retry's fact stored", got)
	}
}

func TestFactQueue_AnItemFetchedWithNothingIsNotAskedForAgain(t *testing.T) {
	bg := memory.NewTracker(t)
	facts := &memory.FakeFacts{}
	fetcher := &memory.FakeFetcher{}
	svc := fetchingSearch(t, bg, facts, fetcher, albumWithoutUPC())

	runSearch(t, svc, "fully loaded")
	bg.Wait()
	runSearch(t, svc, "fully loaded")
	bg.Wait()

	if got := fetcher.Fetched(); len(got) != 1 {
		t.Fatalf("fetches = %d, want an answered item left alone", len(got))
	}
}

func TestFactQueue_AnItemNoFetcherServesIsNeverQueued(t *testing.T) {
	bg := memory.NewTracker(t)
	facts := &memory.FakeFacts{}
	fetcher := &memory.FakeFetcher{}
	track := memory.TrackFrom(domain.ProviderSpotify, "sp-1", "Humble", "Kendrick Lamar")
	p := &memory.CountingProvider{Provider: domain.ProviderSpotify, Results: []domain.SearchResult{track}}
	breaker := service.NewCircuitBreaker(clock.Now)
	svc := searchtest.NewSearchServiceWith(t, bg, []ports.SearchProvider{p}, breaker, func(c *service.Collaborators) {
		c.Facts = searchtest.NewFactsFetching(t, bg, breaker, facts, factsTimeout, fetcher)
	})

	runSearch(t, svc, "humble")
	bg.Wait()

	if got := fetcher.Fetched(); len(got) != 0 {
		t.Fatalf("fetched %v, want no fetch for a provider without a fetcher", got)
	}
}
