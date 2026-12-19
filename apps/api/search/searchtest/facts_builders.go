package searchtest

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"context"
	"time"
)

const factsQueueSize = 16

type StubFactFetcher struct {
	ISRC map[string]string
	UPC  map[string]string
	Fail map[string]error

	Calls []string
}

func (s *StubFactFetcher) Fetch(_ context.Context, ref core.SourceRef) (core.ItemFacts, error) {
	key := string(ref.Provider) + ":" + string(ref.ExternalID)
	s.Calls = append(s.Calls, key)
	if err := s.Fail[key]; err != nil {
		return core.ItemFacts{}, err
	}
	var facts core.ItemFacts
	if isrc := s.ISRC[key]; isrc != "" {
		facts.ISRCs = []string{isrc}
	}
	if upc := s.UPC[key]; upc != "" {
		facts.UPCs = []string{upc}
	}
	return facts, nil
}

func NewFacts(t memory.TB, bg *background.Tracker, breaker *shell.CircuitBreaker, facts *memory.FakeFacts, timeout time.Duration) *shell.Facts {
	t.Helper()
	return NewFactsFetching(t, bg, breaker, facts, timeout, &memory.FakeFetcher{})
}

func NewFactsFetching(t memory.TB, bg *background.Tracker, breaker *shell.CircuitBreaker, facts *memory.FakeFacts, timeout time.Duration, fetcher ports.FactFetcher) *shell.Facts {
	t.Helper()
	settings := shell.FactsSettings{Timeout: timeout, WriteTimeout: time.Second, QueueSize: factsQueueSize, FetchBudget: time.Second}
	svc, err := shell.NewFacts(factsDeps(bg, breaker, facts, fetcher, settings))
	if err != nil {
		t.Fatalf("service.NewFacts: %v", err)
	}
	return svc
}

func FactsDepsWith(t memory.TB, settings shell.FactsSettings) shell.FactsDeps {
	t.Helper()
	return factsDeps(memory.NewTracker(t), shell.NewCircuitBreaker(clock.Now), &memory.FakeFacts{}, &memory.FakeFetcher{}, settings)
}

func factsDeps(bg *background.Tracker, breaker *shell.CircuitBreaker, facts *memory.FakeFacts, fetcher ports.FactFetcher, settings shell.FactsSettings) shell.FactsDeps {
	return shell.FactsDeps{
		Reader: facts,
		Writer: facts,
		Fetchers: shell.NewFactFetchers(map[shell.FetchKey]ports.FactFetcher{
			{Provider: core.ProviderDeezer, Kind: core.ResultKindAlbum}: fetcher,
			{Provider: core.ProviderDeezer, Kind: core.ResultKindTrack}: fetcher,
		}),
		Lane:     memory.FakeLane{},
		Breaker:  breaker,
		Tracker:  bg,
		Now:      clock.Now,
		Settings: settings,
	}
}
