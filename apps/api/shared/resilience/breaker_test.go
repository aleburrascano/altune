package resilience_test

import (
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/resilience"
	"altune/api/shared/timingtest"
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	threshold = 5
	openFor   = 30 * time.Second
	lease     = 20 * time.Second
)

type recorder struct {
	mu      sync.Mutex
	changes []resilience.CircuitChange
}

func (r *recorder) record(_ context.Context, c resilience.CircuitChange) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.changes = append(r.changes, c)
}

func (r *recorder) recorded() []resilience.CircuitChange {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]resilience.CircuitChange(nil), r.changes...)
}

func newBreaker() (*resilience.CircuitBreaker, *clocktest.Manual, *recorder) {
	clk := clocktest.NewManual(time.Unix(1_700_000_000, 0))
	rec := &recorder{}
	b := resilience.MustNewCircuitBreaker(resilience.CircuitBreakerConfig{Threshold: threshold, OpenFor: openFor, ProbeLease: lease, Now: clk.Now, OnChange: rec.record})
	return b, clk, rec
}

func trip(t *testing.T, b *resilience.CircuitBreaker) {
	t.Helper()
	for range threshold {
		b.Failure(t.Context(), resilience.CircuitAdmission{})
	}
}

func probe(t *testing.T, b *resilience.CircuitBreaker, clk *clocktest.Manual) resilience.CircuitAdmission {
	t.Helper()
	trip(t, b)
	clk.Advance(openFor + time.Nanosecond)
	adm, ok := b.Allow(t.Context())
	if !ok {
		t.Fatal("the probe was refused after the open window")
	}
	return adm
}

func TestBreaker_AClosedCircuitAdmitsEveryCaller(t *testing.T) {
	b, _, _ := newBreaker()
	for range 10 {
		if _, ok := b.Allow(t.Context()); !ok {
			t.Fatal("a closed circuit refused a caller")
		}
	}
}

func TestBreaker_OpensOnTheFailureThatReachesTheThreshold(t *testing.T) {
	b, _, rec := newBreaker()
	for range threshold - 1 {
		b.Failure(t.Context(), resilience.CircuitAdmission{})
	}
	if _, ok := b.Allow(t.Context()); !ok {
		t.Fatal("the circuit opened one failure early")
	}

	b.Failure(t.Context(), resilience.CircuitAdmission{})

	if _, ok := b.Allow(t.Context()); ok {
		t.Error("the circuit stayed closed at the threshold")
	}
	if got := rec.changes; len(got) != 1 || got[0] != (resilience.CircuitChange{Kind: resilience.CircuitTripped, Failures: threshold}) {
		t.Errorf("changes = %v, want one trip at %d failures", got, threshold)
	}
}

func TestBreaker_ASuccessWhileClosedResetsTheFailureCount(t *testing.T) {
	b, _, _ := newBreaker()
	adm, _ := b.Allow(t.Context())
	for range threshold - 1 {
		b.Failure(t.Context(), resilience.CircuitAdmission{})
	}

	b.Success(t.Context(), adm)
	for range threshold - 1 {
		b.Failure(t.Context(), resilience.CircuitAdmission{})
	}

	if _, ok := b.Allow(t.Context()); !ok {
		t.Error("the circuit refused a caller, want the count to have restarted so the circuit stays closed")
	}
}

func TestBreaker_AnOpenCircuitRefusesUntilTheWindowHasPassed(t *testing.T) {
	b, clk, rec := newBreaker()
	trip(t, b)

	clk.Advance(openFor)
	if _, ok := b.Allow(t.Context()); ok {
		t.Fatal("the circuit admitted a caller at exactly the open window")
	}

	clk.Advance(time.Nanosecond)
	if _, ok := b.Allow(t.Context()); !ok {
		t.Error("the circuit refused the probe once the window had passed")
	}
	if got := rec.recorded(); len(got) != 2 || got[1].Kind != resilience.CircuitProbing {
		t.Errorf("changes = %v, want tripped, then probing", got)
	}
}

func TestBreaker_AFailureWhileOpenExtendsTheWindow(t *testing.T) {
	b, clk, _ := newBreaker()
	trip(t, b)
	clk.Advance(openFor - time.Second)

	b.Failure(t.Context(), resilience.CircuitAdmission{})
	clk.Advance(2 * time.Second)

	if _, ok := b.Allow(t.Context()); ok {
		t.Error("a failure recorded while open did not restart the window")
	}
}

func TestBreaker_HalfOpenAdmitsExactlyOneConcurrentProbe(t *testing.T) {
	b, clk, _ := newBreaker()
	trip(t, b)
	clk.Advance(openFor + time.Second)

	var admitted atomic.Int32
	wg := timingtest.NewGroup(t)
	for range 16 {
		wg.Go(t.Context(), func() {
			if _, ok := b.Allow(t.Context()); ok {
				admitted.Add(1)
			}
		})
	}
	wg.Wait()

	if got := admitted.Load(); got != 1 {
		t.Errorf("half-open admitted %d probes, want exactly 1", got)
	}
}

func TestBreaker_AProbeSuccessClosesTheCircuitAndResetsTheCount(t *testing.T) {
	b, clk, rec := newBreaker()
	adm := probe(t, b, clk)

	b.Success(t.Context(), adm)

	for range threshold - 1 {
		b.Failure(t.Context(), resilience.CircuitAdmission{})
	}
	for range 2 {
		if _, ok := b.Allow(t.Context()); !ok {
			t.Fatal("the circuit refused a caller, want it closed, with its count reset and no probe in flight")
		}
	}
	got := rec.recorded()
	if len(got) != 3 || got[0].Kind != resilience.CircuitTripped || got[1].Kind != resilience.CircuitProbing || got[2].Kind != resilience.CircuitRecovered {
		t.Errorf("changes = %v, want tripped, probing, recovered", got)
	}
}

func TestBreaker_AProbeFailureReopensAtOnce(t *testing.T) {
	b, clk, _ := newBreaker()
	adm := probe(t, b, clk)

	b.Failure(t.Context(), adm)

	if _, ok := b.Allow(t.Context()); ok {
		t.Error("the circuit admitted a caller right after a failed probe")
	}
	clk.Advance(openFor + time.Nanosecond)
	if _, ok := b.Allow(t.Context()); !ok {
		t.Error("the circuit refused the next probe once the window had passed")
	}
}

func TestBreaker_ASuccessAdmittedBeforeTheTripCannotCloseAnOpenCircuit(t *testing.T) {
	b, _, _ := newBreaker()
	stale, _ := b.Allow(t.Context())
	trip(t, b)

	b.Success(t.Context(), stale)

	if _, ok := b.Allow(t.Context()); ok {
		t.Error("the circuit admitted a caller, want a stale success to leave it open")
	}
}

func TestBreaker_AStaleSuccessDoesNotResetTheCountOfALaterRun(t *testing.T) {
	b, clk, _ := newBreaker()
	stale, _ := b.Allow(t.Context())
	adm := probe(t, b, clk)
	b.Success(t.Context(), adm)
	for range threshold - 1 {
		b.Failure(t.Context(), resilience.CircuitAdmission{})
	}

	b.Success(t.Context(), stale)
	b.Failure(t.Context(), resilience.CircuitAdmission{})

	if _, ok := b.Allow(t.Context()); ok {
		t.Error("the circuit admitted a caller, want the stale success to have left the failure count alone")
	}
}

func TestBreaker_AProbeSuccessAfterTheCircuitReopenedIsIgnored(t *testing.T) {
	b, clk, _ := newBreaker()
	first := probe(t, b, clk)
	b.Failure(t.Context(), resilience.CircuitAdmission{})
	clk.Advance(openFor + time.Second)
	if _, ok := b.Allow(t.Context()); !ok {
		t.Fatal("the second probe was refused")
	}

	b.Success(t.Context(), first)

	if _, ok := b.Allow(t.Context()); ok {
		t.Error("the circuit admitted a caller, want the first probe's late success to leave the second probe in charge")
	}
}

func TestBreaker_ReleasingAProbeAdmitsTheNextOne(t *testing.T) {
	b, clk, _ := newBreaker()
	adm := probe(t, b, clk)
	if _, ok := b.Allow(t.Context()); ok {
		t.Fatal("a second probe was admitted while the first was in flight")
	}

	b.Release(adm)

	if _, ok := b.Allow(t.Context()); !ok {
		t.Error("a released probe slot did not admit the next probe")
	}
	if _, ok := b.Allow(t.Context()); ok {
		t.Error("the re-admitted probe was not exclusive")
	}
}

func TestBreaker_ReleasingACallThatWasNotAProbeChangesNothing(t *testing.T) {
	b, clk, _ := newBreaker()
	closed, _ := b.Allow(t.Context())
	probe(t, b, clk)

	b.Release(closed)

	if _, ok := b.Allow(t.Context()); ok {
		t.Error("releasing an ordinary admission freed the probe slot")
	}
}

func TestBreaker_ReleasingAnOpenCircuitDoesNotLetCallersThrough(t *testing.T) {
	b, _, _ := newBreaker()
	trip(t, b)

	b.Release(resilience.CircuitAdmission{})

	if _, ok := b.Allow(t.Context()); ok {
		t.Error("a release let a caller through an open circuit")
	}
}

func TestBreaker_AnAbandonedProbeLeaseExpiresAfterTheLease(t *testing.T) {
	b, clk, rec := newBreaker()
	probe(t, b, clk)

	clk.Advance(lease)
	if _, ok := b.Allow(t.Context()); ok {
		t.Fatal("a probe was re-admitted at exactly the lease")
	}

	clk.Advance(time.Nanosecond)
	if _, ok := b.Allow(t.Context()); !ok {
		t.Fatal("an expired lease did not admit a new probe")
	}
	if _, ok := b.Allow(t.Context()); ok {
		t.Error("the new probe did not hold a fresh lease")
	}
	changes := rec.recorded()
	if len(changes) == 0 || changes[len(changes)-1].Kind != resilience.ProbeLeaseExpired {
		t.Errorf("changes = %v, want the lease expiry reported", changes)
	}
}

func TestBreaker_AProbeThatLostItsLeaseCannotFreeTheNewProbesSlot(t *testing.T) {
	b, clk, _ := newBreaker()
	lost := probe(t, b, clk)
	clk.Advance(lease + time.Second)
	if _, ok := b.Allow(t.Context()); !ok {
		t.Fatal("the second probe was refused")
	}

	b.Release(lost)

	if _, ok := b.Allow(t.Context()); ok {
		t.Error("the expired probe's release freed the live probe's slot")
	}
}

func TestBreaker_AFailureFromAProbeThatLostItsLeaseStillReopens(t *testing.T) {
	b, clk, _ := newBreaker()
	lost := probe(t, b, clk)
	clk.Advance(lease + time.Second)
	live, _ := b.Allow(t.Context())

	b.Failure(t.Context(), lost)
	b.Success(t.Context(), live)

	if _, ok := b.Allow(t.Context()); ok {
		t.Error("the circuit admitted a caller, want the late failure to have reopened it and the stale probe's success to be ignored")
	}
}

func TestBreaker_AThresholdBelowOneCountsAsOne(t *testing.T) {
	b := resilience.MustNewCircuitBreaker(resilience.CircuitBreakerConfig{Threshold: 0, OpenFor: openFor, ProbeLease: lease, Now: clock.Now})

	b.Failure(t.Context(), resilience.CircuitAdmission{})

	if _, ok := b.Allow(t.Context()); ok {
		t.Error("the circuit admitted a caller, want one failure to open a breaker configured with no threshold")
	}
}

func TestMustNew_RefusesAConfigWithoutAClock(t *testing.T) {
	timingtest.ExpectPanicContaining(t, "breaker: the breaker requires a clock", func() {
		resilience.MustNewCircuitBreaker(resilience.CircuitBreakerConfig{Threshold: 1, OpenFor: time.Hour, ProbeLease: time.Hour})
	})
}

func TestBreaker_AWalkThroughEveryStateUnderConcurrency(t *testing.T) {
	b, clk, _ := newBreaker()
	hammer := func(n int, f func()) {
		wg := timingtest.NewGroup(t)
		for range n {
			wg.Go(t.Context(), f)
		}
		wg.Wait()
	}

	hammer(16, func() {
		if _, ok := b.Allow(t.Context()); !ok {
			t.Error("a closed circuit refused a caller")
		}
	})
	hammer(threshold, func() { b.Failure(t.Context(), resilience.CircuitAdmission{}) })
	if _, ok := b.Allow(t.Context()); ok {
		t.Fatal("the circuit stayed closed after the threshold")
	}

	clk.Advance(openFor + time.Second)
	var admitted atomic.Int32
	var live atomic.Value
	hammer(16, func() {
		if adm, ok := b.Allow(t.Context()); ok {
			admitted.Add(1)
			live.Store(adm)
		}
	})
	if admitted.Load() != 1 {
		t.Fatalf("half-open admitted %d probes, want 1", admitted.Load())
	}

	b.Success(t.Context(), live.Load().(resilience.CircuitAdmission))
	hammer(16, func() {
		if _, ok := b.Allow(t.Context()); !ok {
			t.Error("a recovered circuit refused a caller")
		}
	})
}
