package searchtest

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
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

func (s *StubFactFetcher) Fetch(_ context.Context, ref domain.SourceRef) (domain.ItemFacts, error) {
	key := string(ref.Provider) + ":" + string(ref.ExternalID)
	s.Calls = append(s.Calls, key)
	if err := s.Fail[key]; err != nil {
		return domain.ItemFacts{}, err
	}
	var facts domain.ItemFacts
	if isrc := s.ISRC[key]; isrc != "" {
		facts.ISRCs = []string{isrc}
	}
	if upc := s.UPC[key]; upc != "" {
		facts.UPCs = []string{upc}
	}
	return facts, nil
}

func NewFacts(t memory.TB, bg *background.Tracker, breaker *service.CircuitBreaker, facts *memory.FakeFacts, timeout time.Duration) *service.Facts {
	t.Helper()
	return NewFactsFetching(t, bg, breaker, facts, timeout, &memory.FakeFetcher{})
}

func NewFactsFetching(t memory.TB, bg *background.Tracker, breaker *service.CircuitBreaker, facts *memory.FakeFacts, timeout time.Duration, fetcher ports.FactFetcher) *service.Facts {
	t.Helper()
	svc, err := service.NewFacts(service.FactsDeps{
		Reader: facts,
		Writer: facts,
		Fetchers: service.NewFactFetchers(map[service.FetchKey]ports.FactFetcher{
			{Provider: domain.ProviderDeezer, Kind: domain.ResultKindAlbum}: fetcher,
			{Provider: domain.ProviderDeezer, Kind: domain.ResultKindTrack}: fetcher,
		}),
		Lane:     memory.FakeLane{},
		Breaker:  breaker,
		Tracker:  bg,
		Now:      clock.Now,
		Settings: service.FactsSettings{Timeout: timeout, QueueSize: factsQueueSize, FetchBudget: time.Second},
	})
	if err != nil {
		t.Fatalf("service.NewFacts: %v", err)
	}
	return svc
}
