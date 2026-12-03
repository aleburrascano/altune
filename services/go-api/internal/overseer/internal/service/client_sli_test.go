package service_test

import (
	"altune/go-api/internal/overseer/internal/domain"
	"altune/go-api/internal/overseer/internal/service"
	"altune/go-api/internal/shared/clock"
	"context"
	"errors"
	"testing"
	"time"
)

type clientSLIWindow struct {
	since time.Time
	until time.Time
}

type fakeClientSLI struct {
	counts domain.ClientSLICounts
	err    error
	calls  []clientSLIWindow
}

func (f *fakeClientSLI) AdminClientSLI(_ context.Context, since, until time.Time) (domain.ClientSLICounts, error) {
	f.calls = append(f.calls, clientSLIWindow{since: since, until: until})
	return f.counts, f.err
}

type stepClock struct{ now time.Time }

func (c *stepClock) Now() time.Time { return c.now }

func clientSLIBucket(sli *fakeClientSLI, clk *stepClock) *service.DomainQualityBucket {
	return service.NewDomainQualityBucket(service.DomainQualityDeps{Reader: domainQualityFakeReader{}, ClientSLI: sli, Now: clk.Now})
}

func collectTwice(t *testing.T, b *service.DomainQualityBucket, clk *stepClock) {
	t.Helper()
	for range 2 {
		if _, err := b.Collect(context.Background()); err != nil {
			t.Fatalf("Collect: %v", err)
		}
		clk.now = clk.now.Add(time.Minute)
	}
}

func sloOf(t *testing.T, b *service.DomainQualityBucket, journey string) domain.SLOStatus {
	t.Helper()
	for _, s := range domainQualitySnapData(t, b.Snapshot()).SLOs {
		if s.Journey == journey {
			return s
		}
	}
	t.Fatalf("no SLO status for %q", journey)
	return domain.SLOStatus{}
}

func TestClientSLIs_ComputePlayAndSignInFromTheFixtureEvents(t *testing.T) {
	cases := []struct {
		name         string
		counts       domain.ClientSLICounts
		wantMeasured bool
		wantMet      bool
		playGood     uint64
		playTotal    uint64
		signInGood   uint64
		signInTotal  uint64
	}{
		{"good window", domain.ClientSLICounts{PlayAttempt: 400, PlayOK: 396, SignInOK: 300, AuthFailed: 3}, true, true, 396, 400, 300, 303},
		{"bad window", domain.ClientSLICounts{PlayAttempt: 400, PlayOK: 300, SignInOK: 100, AuthFailed: 200}, true, false, 300, 400, 100, 300},
		{"empty window", domain.ClientSLICounts{}, false, false, 0, 0, 0, 0},
		{"below the minimum count", domain.ClientSLICounts{PlayAttempt: 50, PlayOK: 50, SignInOK: 50}, false, false, 50, 50, 50, 50},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clk := &stepClock{now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
			b := clientSLIBucket(&fakeClientSLI{counts: tc.counts}, clk)

			collectTwice(t, b, clk)

			play, signIn := sloOf(t, b, "play a song"), sloOf(t, b, "sign in")
			if play.Good != tc.playGood || play.Total != tc.playTotal || play.Measured != tc.wantMeasured || (tc.wantMeasured && play.Met != tc.wantMet) {
				t.Errorf("play SLO = %+v, want %d of %d measured=%v met=%v", play, tc.playGood, tc.playTotal, tc.wantMeasured, tc.wantMet)
			}
			if signIn.Good != tc.signInGood || signIn.Total != tc.signInTotal || signIn.Measured != tc.wantMeasured || (tc.wantMeasured && signIn.Met != tc.wantMet) {
				t.Errorf("sign-in SLO = %+v, want %d of %d measured=%v met=%v", signIn, tc.signInGood, tc.signInTotal, tc.wantMeasured, tc.wantMet)
			}
			if tc.wantMeasured && !tc.wantMet && play.BudgetRemaining >= 0 {
				t.Errorf("play budget remaining = %v, want it spent", play.BudgetRemaining)
			}
		})
	}
}

func TestClientSLIs_FirstCollectOnlySetsTheCursorAndNextReadsFromIt(t *testing.T) {
	start := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	clk := &stepClock{now: start}
	sli := &fakeClientSLI{}
	b := clientSLIBucket(sli, clk)

	collectTwice(t, b, clk)

	if len(sli.calls) != 1 {
		t.Fatalf("reads = %d, want 1: the first collect only fixes the start of the window", len(sli.calls))
	}
	if got := sli.calls[0]; !got.since.Equal(start) || !got.until.Equal(start.Add(time.Minute)) {
		t.Errorf("window = %+v, want [%v, %v)", got, start, start.Add(time.Minute))
	}
}

func TestClientSLIs_AFailedReadKeepsTheCursorSoNothingIsLost(t *testing.T) {
	start := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	clk := &stepClock{now: start}
	sli := &fakeClientSLI{counts: domain.ClientSLICounts{PlayAttempt: 300, PlayOK: 300}}
	b := clientSLIBucket(sli, clk)
	collectTwice(t, b, clk)
	sli.err = errors.New("go-api down")
	clk.now = clk.now.Add(time.Minute)
	if _, err := b.Collect(context.Background()); err != nil {
		t.Fatalf("Collect during the outage: %v", err)
	}
	sli.err = nil
	clk.now = clk.now.Add(time.Minute)

	if _, err := b.Collect(context.Background()); err != nil {
		t.Fatalf("Collect after the outage: %v", err)
	}

	last, failed := sli.calls[len(sli.calls)-1], sli.calls[len(sli.calls)-2]
	if !last.since.Equal(failed.since) {
		t.Errorf("read after the outage starts at %v, want %v: the failed window is read again", last.since, failed.since)
	}
	if play := sloOf(t, b, "play a song"); play.Total != 600 {
		t.Errorf("play total = %d, want 600: the outage window counted once", play.Total)
	}
}

func TestClientSLIs_AreAbsentWithoutAClientSLIReader(t *testing.T) {
	b := service.NewDomainQualityBucket(service.DomainQualityDeps{Reader: domainQualityFakeReader{}, Now: clock.Now})

	slos := domainQualitySnapData(t, b.Snapshot()).SLOs

	if len(slos) != 1 || slos[0].Journey != "get a song" {
		t.Errorf("SLOs = %+v, want only the acquisition SLO", slos)
	}
}
