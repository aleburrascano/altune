package searchtest

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/service"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"time"
)

func NewFacts(t memory.TB, bg *background.Tracker, breaker *service.CircuitBreaker, facts *memory.FakeFacts, timeout time.Duration) *service.Facts {
	t.Helper()
	svc, err := service.NewFacts(service.FactsDeps{
		Reader:  facts,
		Writer:  facts,
		Breaker: breaker,
		Tracker: bg,
		Now:     clock.Now,
		Timeout: timeout,
	})
	if err != nil {
		t.Fatalf("service.NewFacts: %v", err)
	}
	return svc
}
