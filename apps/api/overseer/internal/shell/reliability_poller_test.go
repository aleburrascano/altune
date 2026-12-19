package shell_test

import (
	"altune/api/overseer/internal/core"
	"altune/api/overseer/internal/shell"
	"altune/api/shared/clock"
	"altune/api/shared/timingtest"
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
		pollHealth core.Health
		pollErr    error
		wantReach  string
	}{
		{"both up", nil, core.Health{Status: "ok"}, nil, "up"},
		{"app fully down (observe + poll down)", reliabilitySrcDown("GET /observe/health"), core.Health{}, reliabilitySrcDown("GET /health"), "down"},
		{"observe up but app unreachable — poll still down", nil, core.Health{}, reliabilitySrcDown("GET /health"), "down"},
		{"observe down but app reachable — poll stays up", reliabilitySrcDown("GET /observe/health"), core.Health{Status: "ok"}, nil, "up"},
		{"app reachable but degraded — poll stays up", nil, core.Health{Status: "degraded"}, nil, core.ReasonDegraded},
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

func (p *panicChecker) Health(context.Context) (core.Health, error) {
	p.calls.Add(1)
	panic("reachability probe blew up")
}

func TestPollerContainsProbePanic(t *testing.T) {
	checker := &panicChecker{}
	b := shell.NewReliabilityBucket(shell.ReliabilityDeps{Now: clock.Now, NewTicker: clock.NewTicker, Checker: checker, Interval: time.Millisecond})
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
	checker.set(core.Health{}, errors.New("down"))
	b := shell.NewReliabilityBucket(shell.ReliabilityDeps{Now: clock.Now, NewTicker: clock.NewTicker, Checker: checker, Interval: time.Millisecond})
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
	if snap.State == core.StateSourceDown {
		t.Errorf("state = %q, want reachable: go-api answered, just degraded", snap.State)
	}
	if snap.Reason != core.ReasonDegraded {
		t.Errorf("Reason = %q, want %q", snap.Reason, core.ReasonDegraded)
	}
	if got := reliabilitySnapData(t, snap).Reachability; got != core.ReasonDegraded {
		t.Errorf("reachability = %q, want %q", got, core.ReasonDegraded)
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
	if snap.Reason != core.ReasonDegraded {
		t.Errorf("Reason = %q, want %q", snap.Reason, core.ReasonDegraded)
	}
	if snap.State != core.StateLive {
		t.Errorf("state = %q, want live — go-api is reachable, just degraded", snap.State)
	}
	if snap.Severity != core.SeverityWarn {
		t.Errorf("severity = %q, want warn", snap.Severity)
	}
}

type alternatingChecker struct{ calls atomic.Int64 }

func (a *alternatingChecker) Health(context.Context) (core.Health, error) {
	if a.calls.Add(1)%2 == 0 {
		return core.Health{}, reliabilitySrcDown("GET /health")
	}
	return degraded()
}

func TestSnapshotNeverPairsDownWithDegraded(t *testing.T) {
	const polls = 20000
	checker := &alternatingChecker{}
	b := shell.NewReliabilityBucket(shell.ReliabilityDeps{Now: clock.Now, NewTicker: clock.NewTicker, Reader: &reliabilityFakeReader{}, Checker: checker, Interval: fastInterval})
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(func() {
		cancel()
		b.Wait()
	})
	b.Start(ctx)

	torn := 0
	for checker.calls.Load() < polls {
		snap := b.Snapshot()
		if snap.State == core.StateSourceDown && (snap.Reason == core.ReasonDegraded || reliabilitySnapData(t, snap).Reachability == core.ReasonDegraded) {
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
		wantState  core.State
		wantReason string
		wantReach  string
	}{
		{"connecting", nil, core.StateStale, "", core.StatusConnecting.String()},
		{"up", []reply{{health: core.Health{Status: "ok"}}}, core.StateLive, "", core.StatusUp.String()},
		{"degraded", []reply{{health: core.Health{Status: "degraded"}}}, core.StateLive, core.ReasonDegraded, core.ReasonDegraded},
		{"down", []reply{{err: reliabilitySrcDown("GET /health")}}, core.StateSourceDown, "", core.StatusDown.String()},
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
