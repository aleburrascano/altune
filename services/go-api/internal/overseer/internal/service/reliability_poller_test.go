package service_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestPollSignalIndependentOfAdminRead(t *testing.T) {
	cases := []struct {
		name       string
		adminErr   error
		pollHealth domain.Health
		pollErr    error
		wantReach  string
	}{
		{"both up", nil, domain.Health{Status: "ok"}, nil, "up"},
		{"app fully down (observe + poll down)", reliabilitySrcDown("GET /observe/health"), domain.Health{}, reliabilitySrcDown("GET /health"), "down"},
		{"observe up but app unreachable — poll still down", nil, domain.Health{}, reliabilitySrcDown("GET /health"), "down"},
		{"observe down but app reachable — poll stays up", reliabilitySrcDown("GET /observe/health"), domain.Health{Status: "ok"}, nil, "up"},
		{"app reachable but degraded — poll stays up", nil, domain.Health{Status: "degraded"}, nil, domain.ReasonDegraded},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reader := &reliabilityFakeReader{}
			reader.set(healthyHealth(), tc.adminErr)

			b, probe := probedBucket(t, reader)
			_, _ = b.Collect(t.Context())
			probe.answer(tc.pollHealth, tc.pollErr)

			if got := reliabilitySnapData(t, b.Snapshot()).Reachability; got != tc.wantReach {
				t.Errorf("reachability = %q, want %q (admin path must not influence it)", got, tc.wantReach)
			}
		})
	}
}

func TestPollerBoundedSamples(t *testing.T) {
	b, probe := probedBucket(t, &reliabilityFakeReader{})

	for i := 0; i < 4*pollCapacity; i++ {
		probe.answer(up())
	}
	if got := len(reliabilitySnapData(t, b.Snapshot()).Poll); got != pollCapacity {
		t.Errorf("retained %d poll samples, want capped at %d", got, pollCapacity)
	}
}

type panicChecker struct{ calls atomic.Int64 }

func (p *panicChecker) Health(context.Context) (domain.Health, error) {
	p.calls.Add(1)
	panic("reachability probe blew up")
}

func TestPollerContainsProbePanic(t *testing.T) {
	checker := &panicChecker{}
	b := service.NewReliabilityBucket(service.ReliabilityDeps{Now: clock.Now, NewTicker: clock.NewTicker, Checker: checker, Interval: time.Millisecond})
	ctx, cancel := context.WithCancel(t.Context())

	b.Start(ctx)
	reliabilityEventually(t, "probes after the first panic", func() bool { return checker.calls.Load() >= 3 })
	cancel()

	joined := make(chan struct{})
	go func() {
		b.Wait()
		close(joined)
	}()
	select {
	case <-joined:
	case <-timingtest.After(2 * time.Second):
		t.Fatal("the poller did not stop after panicking probes — panic escaped containment")
	}
}

func TestPollerStartsConnecting(t *testing.T) {
	if got := reliabilitySnapData(t, reliabilityNewBucket(&reliabilityFakeReader{}).Snapshot()).Reachability; got != "connecting" {
		t.Errorf("initial reachability = %q, want connecting", got)
	}
}

func TestPollerRunExitsOnCancel(t *testing.T) {
	checker := &fakeChecker{}
	checker.set(domain.Health{}, errors.New("down"))
	b := service.NewReliabilityBucket(service.ReliabilityDeps{Now: clock.Now, NewTicker: clock.NewTicker, Checker: checker, Interval: time.Millisecond})
	ctx, cancel := context.WithCancel(t.Context())

	b.Start(ctx)
	reliabilityEventually(t, "a probe of the down app", func() bool { return checker.probes() > 0 })
	cancel()

	joined := make(chan struct{})
	go func() {
		b.Wait()
		close(joined)
	}()
	select {
	case <-joined:
	case <-timingtest.After(2 * time.Second):
		t.Fatal("the poller did not stop within 2s of ctx cancel — goroutine leak")
	}
	if got := reliabilitySnapData(t, b.Snapshot()).Reachability; got != "down" {
		t.Errorf("after probing a down app, reachability = %q, want down", got)
	}
}

func TestPollerReportsDegradedNotDown(t *testing.T) {
	b, probe := probedBucket(t, &reliabilityFakeReader{})

	probe.answer(degraded())

	snap := b.Snapshot()
	if snap.State == domain.StateSourceDown {
		t.Errorf("state = %q, want reachable: go-api answered, just degraded", snap.State)
	}
	if snap.Reason != domain.ReasonDegraded {
		t.Errorf("Reason = %q, want %q", snap.Reason, domain.ReasonDegraded)
	}
	if got := reliabilitySnapData(t, snap).Reachability; got != domain.ReasonDegraded {
		t.Errorf("reachability = %q, want %q", got, domain.ReasonDegraded)
	}
}

func TestSnapshotReasonIsDegradedOn503WithBody(t *testing.T) {
	reader := &reliabilityFakeReader{}
	reader.set(healthyHealth(), nil)

	b, probe := probedBucket(t, reader)
	if err := reliabilityCollectStore(t, b); err != nil {
		t.Fatalf("Collect = %v, want nil", err)
	}
	probe.answer(degraded())

	snap := b.Snapshot()
	if snap.Reason != domain.ReasonDegraded {
		t.Errorf("Reason = %q, want %q", snap.Reason, domain.ReasonDegraded)
	}
	if snap.State != domain.StateLive {
		t.Errorf("state = %q, want live — go-api is reachable, just degraded", snap.State)
	}
	if snap.Severity != domain.SeverityWarn {
		t.Errorf("severity = %q, want warn", snap.Severity)
	}
}

type alternatingChecker struct{ calls atomic.Int64 }

func (a *alternatingChecker) Health(context.Context) (domain.Health, error) {
	if a.calls.Add(1)%2 == 0 {
		return domain.Health{}, reliabilitySrcDown("GET /health")
	}
	return degraded()
}

func TestSnapshotNeverPairsDownWithDegraded(t *testing.T) {
	const polls = 20000
	checker := &alternatingChecker{}
	b := service.NewReliabilityBucket(service.ReliabilityDeps{Now: clock.Now, NewTicker: clock.NewTicker, Reader: &reliabilityFakeReader{}, Checker: checker, Interval: fastInterval})
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(func() {
		cancel()
		b.Wait()
	})
	b.Start(ctx)

	torn := 0
	for checker.calls.Load() < polls {
		snap := b.Snapshot()
		if snap.State == domain.StateSourceDown && (snap.Reason == domain.ReasonDegraded || reliabilitySnapData(t, snap).Reachability == domain.ReasonDegraded) {
			torn++
		}
	}
	if torn > 0 {
		t.Fatalf("%d snapshots paired a down probe with a degraded reason", torn)
	}
}

func TestReachOutcomeIsOneConsistentPair(t *testing.T) {
	cases := []struct {
		name       string
		probe      []reply
		wantState  domain.State
		wantReason string
		wantReach  string
	}{
		{"connecting", nil, domain.StateStale, "", domain.StatusConnecting.String()},
		{"up", []reply{{health: domain.Health{Status: "ok"}}}, domain.StateLive, "", domain.StatusUp.String()},
		{"degraded", []reply{{health: domain.Health{Status: "degraded"}}}, domain.StateLive, domain.ReasonDegraded, domain.ReasonDegraded},
		{"down", []reply{{err: reliabilitySrcDown("GET /health")}}, domain.StateSourceDown, "", domain.StatusDown.String()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b, probe := probedBucket(t, &reliabilityFakeReader{})
			for _, r := range tc.probe {
				probe.answer(r.health, r.err)
			}

			snap := b.Snapshot()
			if snap.State != tc.wantState {
				t.Errorf("state = %q, want %q", snap.State, tc.wantState)
			}
			if snap.Reason != tc.wantReason {
				t.Errorf("reason = %q, want %q", snap.Reason, tc.wantReason)
			}
			if got := reliabilitySnapData(t, snap).Reachability; got != tc.wantReach {
				t.Errorf("reachability = %q, want %q", got, tc.wantReach)
			}
		})
	}
}
