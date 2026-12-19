package shell_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/search/searchtest"
	"altune/api/shared/clock"
	"errors"
	"testing"
	"time"
)

const (
	factsISRC    = "USRC17607839"
	factsTimeout = 20 * time.Millisecond
)

func storedISRC() map[core.SourceRef]core.ItemFacts {
	ref := core.SourceRef{Provider: core.ProviderDeezer, ExternalID: "d1", Kind: core.ResultKindTrack}
	return map[core.SourceRef]core.ItemFacts{ref: {ISRCs: []string{factsISRC}}}
}

func trackWithoutISRC() core.SearchResult {
	return memory.Track("Humble", "Kendrick Lamar", core.ProviderDeezer, memory.WithSource(core.ProviderDeezer, "d1", ""), memory.WithPopularity(80))
}

func factsSearch(t *testing.T, facts *memory.FakeFacts, p *memory.CountingProvider, cache *memory.FakeResultCache) *shell.SearchService {
	t.Helper()
	bg := memory.NewTracker(t)
	breaker := shell.NewCircuitBreaker(clock.Now)
	return searchtest.NewSearchServiceWith(t, bg, []ports.SearchProvider{p}, breaker, func(c *shell.Collaborators) {
		c.ResultCache = cache
		c.Facts = searchtest.NewFacts(t, bg, breaker, facts, factsTimeout)
	})
}

func TestFacts_AStoredIsrcFillsAnItemTheProviderGaveNone(t *testing.T) {
	facts := &memory.FakeFacts{Found: storedISRC()}
	p := &memory.CountingProvider{Provider: core.ProviderDeezer, Results: []core.SearchResult{trackWithoutISRC()}}
	cache := memory.NewFakeResultCache()

	out := runSearch(t, factsSearch(t, facts, p, cache), "humble")

	if len(out.Results) != 1 || out.Results[0].ISRC != factsISRC {
		t.Fatalf("results = %+v, want the stored ISRC filled in", out.Results)
	}
	if cache.Sets != 1 {
		t.Errorf("cache sets = %d, want the complete slate cached", cache.Sets)
	}
	if facts.Reads() != 1 {
		t.Errorf("facts reads = %d, want one batched read", facts.Reads())
	}
}

func TestFacts_AnItemThatCarriesItsIdIsNotLookedUp(t *testing.T) {
	facts := &memory.FakeFacts{Found: storedISRC()}
	carried := memory.Track("Humble", "Kendrick Lamar", core.ProviderDeezer, memory.WithSource(core.ProviderDeezer, "d1", ""), memory.WithISRCCode("GBAYE0601498"))
	p := &memory.CountingProvider{Provider: core.ProviderDeezer, Results: []core.SearchResult{carried}}

	out := runSearch(t, factsSearch(t, facts, p, memory.NewFakeResultCache()), "humble")

	if facts.Reads() != 0 || out.Results[0].ISRC != "GBAYE0601498" {
		t.Fatalf("reads = %d, isrc = %q, want no read and the provider's own id", facts.Reads(), out.Results[0].ISRC)
	}
}

func TestFacts_AStoreThatTimesOutRanksWithoutFactsAndIsNotCached(t *testing.T) {
	facts := &memory.FakeFacts{Found: storedISRC(), Hang: true}
	p := &memory.CountingProvider{Provider: core.ProviderDeezer, Results: []core.SearchResult{trackWithoutISRC()}}
	cache := memory.NewFakeResultCache()
	svc := factsSearch(t, facts, p, cache)

	out := runSearch(t, svc, "humble")

	if len(out.Results) != 1 || out.Results[0].ISRC != "" {
		t.Fatalf("results = %+v, want the slate ranked without stored facts", out.Results)
	}
	if cache.Sets != 0 {
		t.Fatalf("cache sets = %d, a slate ranked without facts must not be cached", cache.Sets)
	}
	runSearch(t, svc, "humble")
	if p.Calls != 2 {
		t.Errorf("provider calls = %d, want the second search to resolve again", p.Calls)
	}
}

func TestFacts_AStoreThatFailsRanksWithoutFactsAndIsNotCached(t *testing.T) {
	facts := &memory.FakeFacts{Found: storedISRC(), Err: errors.New("connection reset")}
	p := &memory.CountingProvider{Provider: core.ProviderDeezer, Results: []core.SearchResult{trackWithoutISRC()}}
	cache := memory.NewFakeResultCache()

	out := runSearch(t, factsSearch(t, facts, p, cache), "humble")

	if len(out.Results) != 1 || out.Results[0].ISRC != "" || cache.Sets != 0 {
		t.Fatalf("results = %+v, cache sets = %d, want the slate ranked without facts and not cached", out.Results, cache.Sets)
	}
}

func TestFacts_AnOpenBreakerSkipsTheStoreAndDoesNotCache(t *testing.T) {
	facts := &memory.FakeFacts{Found: storedISRC(), Hang: true}
	p := &memory.CountingProvider{Provider: core.ProviderDeezer, Results: []core.SearchResult{trackWithoutISRC()}}
	cache := memory.NewFakeResultCache()
	svc := factsSearch(t, facts, p, cache)
	for range shell.FailureThreshold {
		runSearch(t, svc, "humble")
	}
	readsWhenOpened := facts.Reads()

	out := runSearch(t, svc, "humble")

	if facts.Reads() != readsWhenOpened {
		t.Errorf("reads = %d after the breaker opened at %d, want the store skipped", facts.Reads(), readsWhenOpened)
	}
	if len(out.Results) != 1 || cache.Sets != 0 {
		t.Errorf("results = %d, cache sets = %d, want a ranked slate that is not cached", len(out.Results), cache.Sets)
	}
}

func TestFacts_TheWriteRunsUnderItsOwnTimeoutNotTheReadTimeout(t *testing.T) {
	facts := &memory.FakeFacts{ObserveDelay: 5 * factsTimeout}
	carried := memory.Track("Humble", "Kendrick Lamar", core.ProviderDeezer, memory.WithSource(core.ProviderDeezer, "d1", ""), memory.WithISRCCode(factsISRC))
	p := &memory.CountingProvider{Provider: core.ProviderDeezer, Results: []core.SearchResult{carried}}
	bg := memory.NewTracker(t)
	breaker := shell.NewCircuitBreaker(clock.Now)
	svc := searchtest.NewSearchServiceWith(t, bg, []ports.SearchProvider{p}, breaker, func(c *shell.Collaborators) {
		c.Facts = searchtest.NewFacts(t, bg, breaker, facts, factsTimeout)
	})

	runSearch(t, svc, "humble")
	bg.Wait()

	if len(facts.Observed()) == 0 {
		t.Fatalf("a write that takes %v was cut off at the %v read timeout, want it to run under the write timeout", facts.ObserveDelay, factsTimeout)
	}
}

func TestNewFacts_RefusesANonPositiveWriteTimeout(t *testing.T) {
	_, err := shell.NewFacts(searchtest.FactsDepsWith(t, shell.FactsSettings{Timeout: time.Second, WriteTimeout: 0, QueueSize: 1, FetchBudget: time.Second}))

	if !errors.Is(err, core.ErrInvalidSearchOption) {
		t.Fatalf("err = %v, want ErrInvalidSearchOption", err)
	}
}

func TestFacts_TheIdsAnAnswerCarriedAreObservedInTheBackground(t *testing.T) {
	facts := &memory.FakeFacts{}
	carried := memory.Track("Humble", "Kendrick Lamar", core.ProviderDeezer, memory.WithSource(core.ProviderDeezer, "d1", ""), memory.WithISRCCode(factsISRC))
	p := &memory.CountingProvider{Provider: core.ProviderDeezer, Results: []core.SearchResult{carried}}
	bg := memory.NewTracker(t)
	breaker := shell.NewCircuitBreaker(clock.Now)
	svc := searchtest.NewSearchServiceWith(t, bg, []ports.SearchProvider{p}, breaker, func(c *shell.Collaborators) {
		c.Facts = searchtest.NewFacts(t, bg, breaker, facts, factsTimeout)
	})

	runSearch(t, svc, "humble")
	bg.Wait()

	for _, o := range facts.Observed() {
		if o.Ref.ExternalID == "d1" && o.Origin == core.FactOriginListing && o.Facts.ISRCs[0] == factsISRC {
			return
		}
	}
	t.Fatalf("observed = %+v, want a listing observation of the carried ISRC for deezer d1", facts.Observed())
}
