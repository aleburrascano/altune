package shell_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/shell"
	"altune/api/shared/clock"
	"altune/api/shared/timingtest"
	"errors"
	"testing"
)

func TestRunAdmitted_SettlesWithMappedOutcome(t *testing.T) {
	cb := shell.NewCircuitBreaker(clock.Now)
	c, ok := shell.AdmitProviderCall(t.Context(), cb, core.ProviderDeezer)
	if !ok {
		t.Fatal("fresh breaker refused a call")
	}
	_, err := shell.RunAdmitted(t.Context(), c,
		func(error) error { return nil },
		func() (int, error) { return 1, memory.ErrUpstreamDown })
	if !errors.Is(err, memory.ErrUpstreamDown) {
		t.Fatalf("err = %v, want the call's own error returned unmapped", err)
	}
	for i := 0; i < 10; i++ {
		if _, ok := cb.AllowRequest(t.Context(), core.ProviderDeezer); !ok {
			t.Fatal("mapper returned nil, so failures must not be recorded")
		}
	}
}

func TestRunAdmitted_PanicRecordsOneFailureAndPropagates(t *testing.T) {
	cb := shell.NewCircuitBreaker(clock.Now)
	c, _ := shell.AdmitProviderCall(t.Context(), cb, core.ProviderDeezer)
	timingtest.ExpectPanic(t, "panic was swallowed", func() {
		_, _ = shell.RunAdmitted(t.Context(), c, shell.BreakerOutcome,
			func() (int, error) { panic("boom") })
	})
	if failures := cb.Snapshot(core.ProviderDeezer).Failures; failures != 1 {
		t.Errorf("failures = %d, want exactly 1", failures)
	}
}
