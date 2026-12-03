package service_test

import (
	"altune/go-api/internal/search/internal/adapters/memory"
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/service"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/timingtest"
	"errors"
	"testing"
)

func TestRunAdmitted_SettlesWithMappedOutcome(t *testing.T) {
	cb := service.NewCircuitBreaker(clock.Now)
	c, ok := service.AdmitProviderCall(t.Context(), cb, domain.ProviderDeezer)
	if !ok {
		t.Fatal("fresh breaker refused a call")
	}
	_, err := service.RunAdmitted(t.Context(), c,
		func(error) error { return nil },
		func() (int, error) { return 1, memory.ErrUpstreamDown })
	if !errors.Is(err, memory.ErrUpstreamDown) {
		t.Fatalf("err = %v, want the call's own error returned unmapped", err)
	}
	for i := 0; i < 10; i++ {
		if _, ok := cb.AllowRequest(t.Context(), domain.ProviderDeezer); !ok {
			t.Fatal("mapper returned nil, so failures must not be recorded")
		}
	}
}

func TestRunAdmitted_PanicRecordsOneFailureAndPropagates(t *testing.T) {
	cb := service.NewCircuitBreaker(clock.Now)
	c, _ := service.AdmitProviderCall(t.Context(), cb, domain.ProviderDeezer)
	timingtest.ExpectPanic(t, "panic was swallowed", func() {
		_, _ = service.RunAdmitted(t.Context(), c, service.BreakerOutcome,
			func() (int, error) { panic("boom") })
	})
	if failures := cb.Snapshot(domain.ProviderDeezer).Failures; failures != 1 {
		t.Errorf("failures = %d, want exactly 1", failures)
	}
}
