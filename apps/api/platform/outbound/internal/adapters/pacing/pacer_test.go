package pacing_test

import (
	"altune/api/platform/outbound/internal/adapters/pacing"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/resilience"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const shortDeadline = 50 * time.Millisecond

func newPacer(t testing.TB) *pacing.Pacer {
	t.Helper()
	p, err := pacing.New(clock.Now, clock.Sleep)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPacer_RefusesAMissingClock(t *testing.T) {
	p, err := pacing.New(nil, clock.Sleep)

	if p != nil || !errors.Is(err, pacing.ErrClockRequired) {
		t.Fatalf("got (%v, %v), want a refusal wrapping ErrClockRequired", p, err)
	}
}

func TestPacer_RefusesAMissingSleeper(t *testing.T) {
	p, err := pacing.New(clock.Now, nil)

	if p != nil || !errors.Is(err, pacing.ErrSleeperRequired) || !strings.Contains(err.Error(), "pacing.New") {
		t.Fatalf("got (%v, %v), want a refusal naming pacing.New wrapping ErrSleeperRequired", p, err)
	}
}

func waitsWithin(t *testing.T, p *pacing.Pacer, host string, requests int) []error {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), shortDeadline)
	defer cancel()
	errs := make([]error, requests)
	for i := range errs {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+host+"/x", http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		errs[i] = p.Wait(req)
	}
	return errs
}

func assertBurstThenRefusal(t *testing.T, p *pacing.Pacer, host string, burst int) {
	t.Helper()
	errs := waitsWithin(t, p, host, burst+1)
	for i, err := range errs[:burst] {
		if err != nil {
			t.Errorf("%s: request %d of a burst of %d waited: %v", host, i+1, burst, err)
		}
	}
	if errs[burst] == nil {
		t.Errorf("%s: request %d passed at once, want it paced past a %v deadline", host, burst+1, shortDeadline)
	}
}

func TestPacer_MusicBrainzAllowsNoBurst(t *testing.T) {
	assertBurstThenRefusal(t, newPacer(t), "musicbrainz.org", 1)
}

func TestPacer_OtherProvidersAllowABurstOfFour(t *testing.T) {
	assertBurstThenRefusal(t, newPacer(t), "api.deezer.com", 4)
}

func TestPacer_LeavesUnlistedHostsUnpaced(t *testing.T) {
	p := newPacer(t)
	for i, err := range waitsWithin(t, p, "unlisted.example.com", 100) {
		if err != nil {
			t.Fatalf("request %d to an unlisted host waited: %v", i+1, err)
		}
	}
}

func TestPacer_KeepsEachHostsBudgetApart(t *testing.T) {
	p := newPacer(t)
	waitsWithin(t, p, "musicbrainz.org", 2)

	assertBurstThenRefusal(t, p, "api.deezer.com", 4)
}

func TestPacer_StopsWaitingWhenTheRequestIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://musicbrainz.org/x", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	if err := newPacer(t).Wait(req); err == nil {
		t.Fatal("a cancelled request to a paced host was let through")
	}
}

type paced struct {
	err     error
	elapsed time.Duration
}

func waitOn(ctx context.Context, t *testing.T, p *pacing.Pacer, host string) paced {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+host+"/x", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	start := clock.Now()
	err = p.Wait(req)
	return paced{err: err, elapsed: clock.Now().Sub(start)}
}

func waitTogether(t *testing.T, p *pacing.Pacer, host string, callers int) []paced {
	t.Helper()
	results := make([]paced, callers)
	wg := timingtest.NewGroup(t)
	for i := range results {
		wg.Go(t.Context(), func() { results[i] = waitOn(t.Context(), t, p, host) })
	}
	wg.Wait()
	return results
}

func assertQueueTimeout(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, resilience.ErrQueueTimeout) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want a queue timeout that is also a DeadlineExceeded", err)
	}
}

func TestPacer_QueuesUpToThreeIntervalsThenFailsFastWithTheQueueTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const callers = 6
		p := newPacer(t)

		results := waitTogether(t, p, "musicbrainz.org", callers)

		var admittedAt []time.Duration
		shed := 0
		for _, r := range results {
			if r.err == nil {
				admittedAt = append(admittedAt, r.elapsed)
				continue
			}
			assertQueueTimeout(t, r.err)
			if r.elapsed != 0 {
				t.Errorf("a shed caller waited %v, want it refused at once", r.elapsed)
			}
			shed++
		}
		slices.Sort(admittedAt)
		wantAdmitted := []time.Duration{0, time.Second, 2 * time.Second, 3 * time.Second}
		if !slices.Equal(admittedAt, wantAdmitted) {
			t.Errorf("admitted after %v, want the burst of 1 then a queue of 3 spaced 1s apart: %v", admittedAt, wantAdmitted)
		}
		if shed != callers-len(wantAdmitted) {
			t.Errorf("shed %d callers, want %d", shed, callers-len(wantAdmitted))
		}
		if next := waitOn(t.Context(), t, p, "musicbrainz.org"); next.err != nil || next.elapsed != time.Second {
			t.Errorf("the next caller waited %v (err %v), want 1s because the shed callers kept no slot", next.elapsed, next.err)
		}
	})
}

func TestPacer_EveryBoundedQueueHostShedsTheCallerPastThreeIntervals(t *testing.T) {
	for _, host := range []string{"musicbrainz.org", "api.discogs.com", "itunes.apple.com"} {
		t.Run(host, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p := newPacer(t)
				burst := waitTogether(t, p, host, 8)
				shed := 0
				for _, r := range burst {
					if r.err != nil {
						shed++
					}
				}

				if shed == 0 {
					t.Fatalf("8 callers at once on %s all queued, want the ones past three intervals shed", host)
				}
			})
		})
	}
}

func TestPacer_ABackgroundSuccessNeverReopensAHaltedHost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		live, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.deezer.com/x", http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		background := live.Clone(pacing.Background(t.Context()))
		p.Observe(live, http.StatusTooManyRequests, 0)

		p.Observe(background, http.StatusOK, 0)

		if r := waitOn(pacing.Background(t.Context()), t, p, "api.deezer.com"); !errors.Is(r.err, pacing.ErrBackgroundHalted) {
			t.Fatalf("err = %v after a background success, want the host still halted until a live success", r.err)
		}
	})
}

func TestPacer_AHaltedHostStaysHaltedWhileItIsIdleAndOtherHostsAreCalled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		refused, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.deezer.com/x", http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		p.Observe(refused, http.StatusTooManyRequests, 0)
		for range 3 {
			if err := clock.Sleep(t.Context(), 11*time.Minute); err != nil {
				t.Fatal(err)
			}
			waitOn(t.Context(), t, p, "musicbrainz.org")
		}

		r := waitOn(pacing.Background(t.Context()), t, p, "api.deezer.com")

		if !errors.Is(r.err, pacing.ErrBackgroundHalted) {
			t.Fatalf("err = %v after 33 idle minutes, want the host still halted until a live success", r.err)
		}
	})
}

func TestPacer_TwoShedCallersBackToBackKeepNoSlotSoTheNextCallerWaitsOneInterval(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		const host = "musicbrainz.org"
		queued := timingtest.NewGroup(t)
		for range 4 {
			queued.Go(t.Context(), func() { waitOn(t.Context(), t, p, host) })
		}
		synctest.Wait()

		first := waitOn(t.Context(), t, p, host)
		second := waitOn(t.Context(), t, p, host)
		queued.Wait()
		next := waitOn(t.Context(), t, p, host)

		assertQueueTimeout(t, first.err)
		assertQueueTimeout(t, second.err)
		if next.err != nil || next.elapsed != time.Second {
			t.Errorf("the next caller waited %v (err %v), want exactly 1s because neither shed caller kept a slot", next.elapsed, next.err)
		}
	})
}

func TestPacer_ARetryWaitIsNeverShedByTheQueueCap(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		wg := timingtest.NewGroup(t)
		errs := make([]error, 8)
		for i := range errs {
			wg.Go(t.Context(), func() {
				req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://musicbrainz.org/x", http.NoBody)
				if err != nil {
					t.Error(err)
					return
				}
				errs[i] = p.WaitRetry(req)
			})
		}
		wg.Wait()

		for i, err := range errs {
			if err != nil {
				t.Errorf("retry caller %d: err = %v, want it to wait its turn past the %v cap", i, err, resilience.MaxQueueWait)
			}
		}
	})
}

func TestPacer_AHostWithoutABoundedQueueKeepsQueueingEveryCaller(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const callers = 12
		p := newPacer(t)

		results := waitTogether(t, p, "krakenfiles.com", callers)

		for i, r := range results {
			if r.err != nil {
				t.Errorf("caller %d: err = %v, want every caller to wait its turn", i, r.err)
			}
		}
	})
}

func TestPacer_AnUnboundedHostsShortDeadlineIsNeverClassifiedAsAQueueTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		waitTogether(t, p, "krakenfiles.com", 4)
		ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
		defer cancel()

		err := waitOn(ctx, t, p, "krakenfiles.com").err

		if err == nil || errors.Is(err, resilience.ErrQueueTimeout) {
			t.Fatalf("err = %v, want a plain failure the breaker still counts", err)
		}
	})
}

type pacedTransport struct{ pacer *pacing.Pacer }

func (p pacedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := p.pacer.Wait(req); err != nil {
		return nil, errtest.Surface(err)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: req}, nil
}

func TestPacer_AWaitPastTheQueueCapThroughAClientWithATimeoutIsAQueueTimeoutNotAClientTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := &http.Client{Transport: pacedTransport{pacer: newPacer(t)}, Timeout: 10 * time.Second}
		get := func() (time.Duration, error) {
			start := clock.Now()
			resp, err := timingtest.GetVia(t, client, "https://itunes.apple.com/search")
			if err == nil {
				_ = resp.Body.Close()
			}
			return clock.Now().Sub(start), err
		}
		for range 4 {
			_, _ = get()
		}
		queued := make(chan error, 2)
		for range 2 {
			go func() { _, err := get(); queued <- err }()
		}
		synctest.Wait()

		elapsed, err := get()

		assertQueueTimeout(t, err)
		if elapsed != 0 {
			t.Errorf("a 12s wait under a 10s client timeout waited %v before refusing, want it refused at once", elapsed)
		}
		for range 2 {
			if err := <-queued; err != nil {
				t.Errorf("a wait inside the client timeout failed: %v", err)
			}
		}
	})
}

func TestPacer_TheQueueCapNeverPromisesMoreThanTheLongestWaitAClientAllows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		waitTogether(t, p, "itunes.apple.com", 4)

		results := waitTogether(t, p, "itunes.apple.com", 5)

		var admittedAt []time.Duration
		for _, r := range results {
			if r.err == nil {
				admittedAt = append(admittedAt, r.elapsed)
				continue
			}
			assertQueueTimeout(t, r.err)
		}
		slices.Sort(admittedAt)
		if want := []time.Duration{4 * time.Second, resilience.MaxQueueWait}; !slices.Equal(admittedAt, want) {
			t.Errorf("admitted after %v, want %v: one request per 4s, none queued past %v", admittedAt, want, resilience.MaxQueueWait)
		}
	})
}

func TestPacer_HoldsEachHostToItsStrictestRate(t *testing.T) {
	cases := []struct {
		host  string
		burst int
		gap   time.Duration
	}{
		{"musicbrainz.org", 1, time.Second},
		{"api.discogs.com", 1, time.Second},
		{"itunes.apple.com", 4, 4 * time.Second},
		{"api.acoustid.org", 3, time.Second / 3},
		{"cdnt-preview.dzcdn.net", 1, time.Second},
		{"www.youtube.com", 1, 200 * time.Millisecond},
	}
	for _, tc := range cases {
		t.Run(tc.host, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) { requireBurstThenGap(t, tc.host, tc.burst, tc.gap) })
		})
	}
}

func requireBurstThenGap(t *testing.T, host string, burst int, gap time.Duration) {
	t.Helper()
	p := newPacer(t)
	for i := range burst {
		if r := waitOn(t.Context(), t, p, host); r.err != nil || r.elapsed != 0 {
			t.Fatalf("request %d of the burst waited %v (err %v), want none", i+1, r.elapsed, r.err)
		}
	}

	if r := waitOn(t.Context(), t, p, host); r.err != nil || r.elapsed != gap {
		t.Errorf("first request past the burst waited %v (err %v), want %v", r.elapsed, r.err, gap)
	}
}

func TestPacer_FailsFastWhenTheDeadlineIsShorterThanTheWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		waitOn(t.Context(), t, p, "musicbrainz.org")
		ctx, cancel := context.WithTimeout(t.Context(), time.Second/2)
		defer cancel()

		r := waitOn(ctx, t, p, "musicbrainz.org")

		assertQueueTimeout(t, r.err)
		if r.elapsed != 0 {
			t.Errorf("waited %v before refusing, want 0", r.elapsed)
		}
	})
}

func TestPacer_WaitsWhenTheDeadlineCoversTheWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		waitOn(t.Context(), t, p, "musicbrainz.org")
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		defer cancel()

		r := waitOn(ctx, t, p, "musicbrainz.org")

		if r.err != nil || r.elapsed != time.Second {
			t.Errorf("waited %v (err %v), want 1s and no error", r.elapsed, r.err)
		}
	})
}

func TestPacer_ABackgroundRequestIsRefusedWhenItWouldHaveToWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		waitOn(t.Context(), t, p, "musicbrainz.org")

		r := waitOn(pacing.Background(t.Context()), t, p, "musicbrainz.org")

		if !errors.Is(r.err, pacing.ErrNoSpareCapacity) || r.elapsed != 0 {
			t.Fatalf("waited %v with err %v, want an immediate ErrNoSpareCapacity", r.elapsed, r.err)
		}
	})
}

func TestPacer_ALiveRequestAfterABackgroundOneWaitsNoLongerThanWithNoBackgroundTraffic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		alone := newPacer(t)
		baseline := waitOn(t.Context(), t, alone, "api.deezer.com")

		p := newPacer(t)
		background := waitOn(pacing.Background(t.Context()), t, p, "api.deezer.com")
		live := waitOn(t.Context(), t, p, "api.deezer.com")

		if background.err != nil || background.elapsed != 0 {
			t.Fatalf("background request on a full bucket: waited %v, err %v", background.elapsed, background.err)
		}
		if live.err != nil || live.elapsed > baseline.elapsed {
			t.Fatalf("live request after a background one waited %v (err %v), want no more than the %v it waits with no background traffic", live.elapsed, live.err, baseline.elapsed)
		}
	})
}

func TestPacer_ABackgroundRequestIsRefusedOnceALiveOneHasTakenFromTheBucket(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		waitOn(t.Context(), t, p, "api.deezer.com")

		r := waitOn(pacing.Background(t.Context()), t, p, "api.deezer.com")

		if !errors.Is(r.err, pacing.ErrNoSpareCapacity) || r.elapsed != 0 {
			t.Fatalf("waited %v with err %v, want an immediate ErrNoSpareCapacity while the bucket is not full", r.elapsed, r.err)
		}
	})
}

func TestPacer_APatientRequestWaitsForTheBucketToRefillInsteadOfBeingRefused(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		waitOn(t.Context(), t, p, "api.deezer.com")

		r := waitOn(pacing.PatientBackground(t.Context()), t, p, "api.deezer.com")

		if r.err != nil || r.elapsed != 200*time.Millisecond {
			t.Fatalf("waited %v with err %v, want the 200ms the host takes to refill one token and no error", r.elapsed, r.err)
		}
	})
}

func TestPacer_ThreePatientRequestsInARowAreAllServedAndLeaveALiveBurstItsTokens(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		ctx := pacing.PatientBackground(t.Context())

		for i := range 3 {
			if r := waitOn(ctx, t, p, "api.deezer.com"); r.err != nil {
				t.Fatalf("patient request %d: %v", i+1, r.err)
			}
		}

		assertLiveBurstDoesNotWait(t, p, 3, 0)
	})
}

func TestPacer_APatientRequestGivesUpWhenItsDeadlineIsShorterThanTheRefill(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		waitOn(t.Context(), t, p, "musicbrainz.org")
		ctx, cancel := context.WithTimeout(pacing.PatientBackground(t.Context()), 100*time.Millisecond)
		defer cancel()

		r := waitOn(ctx, t, p, "musicbrainz.org")

		if !errors.Is(r.err, pacing.ErrNoSpareCapacity) || r.elapsed != 0 {
			t.Fatalf("waited %v with err %v, want an immediate ErrNoSpareCapacity", r.elapsed, r.err)
		}
	})
}

func TestPacer_APatientRequestIsNeverSentToAHostThatRefusedUs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.deezer.com/x", http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		p.Observe(req, http.StatusTooManyRequests, 0)

		r := waitOn(pacing.PatientBackground(t.Context()), t, p, "api.deezer.com")

		if !errors.Is(r.err, pacing.ErrBackgroundHalted) {
			t.Fatalf("err = %v, want ErrBackgroundHalted", r.err)
		}
	})
}

func TestPacer_ABusyBackgroundQueueNeverMakesLiveBurstsWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		ctx, stop := context.WithCancel(t.Context())
		queue := timingtest.NewGroup(t)
		var counts queueCounts
		between := func(c context.Context) { _ = clock.Sleep(c, 20*time.Millisecond) }
		queue.Go(ctx, func() { counts = busyBackgroundQueue(ctx, t, p, between) })

		for round := 0; round < 5; round++ {
			if err := clock.Sleep(t.Context(), time.Second); err != nil {
				t.Fatal(err)
			}
			assertLiveBurstDoesNotWait(t, p, 3, round)
		}
		stop()
		queue.Wait()

		if counts.served == 0 || counts.refused == 0 {
			t.Fatalf("background requests served %d and refused %d, want the queue to use spare capacity and be refused when there is none", counts.served, counts.refused)
		}
	})
}

type queueCounts struct{ served, refused int }

func busyBackgroundQueue(ctx context.Context, t *testing.T, p *pacing.Pacer, between func(context.Context)) queueCounts {
	var counts queueCounts
	for ctx.Err() == nil {
		r := waitOn(pacing.Background(ctx), t, p, "api.deezer.com")
		switch {
		case r.err == nil:
			counts.served++
		case errors.Is(r.err, pacing.ErrNoSpareCapacity):
			counts.refused++
		}
		between(ctx)
	}
	return counts
}

func assertLiveBurstDoesNotWait(t *testing.T, p *pacing.Pacer, size, round int) {
	t.Helper()
	for i := 0; i < size; i++ {
		if r := waitOn(t.Context(), t, p, "api.deezer.com"); r.err != nil || r.elapsed != 0 {
			t.Fatalf("round %d: live request %d waited %v (err %v) behind a busy background queue, want no wait", round, i+1, r.elapsed, r.err)
		}
	}
}

func TestPacer_ARefusedBackgroundRequestKeepsNoSlotFromALiveOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		waitOn(t.Context(), t, p, "musicbrainz.org")
		waitOn(pacing.Background(t.Context()), t, p, "musicbrainz.org")

		live := waitOn(t.Context(), t, p, "musicbrainz.org")

		if live.err != nil || live.elapsed != time.Second {
			t.Fatalf("live request waited %v (err %v), want one interval", live.elapsed, live.err)
		}
	})
}

func TestPacer_AnExpiredCallerIsADeadlineErrorNotAQueueTimeout(t *testing.T) {
	ctx, cancel := context.WithDeadline(t.Context(), clock.Now().Add(-time.Second))
	defer cancel()

	err := waitOn(ctx, t, newPacer(t), "musicbrainz.org").err

	if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, resilience.ErrQueueTimeout) {
		t.Fatalf("err = %v, want a plain DeadlineExceeded", err)
	}
}

func TestPacer_ACancelledWaitIsCanceledNotAQueueTimeoutAndFreesItsSlot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		waitOn(t.Context(), t, p, "musicbrainz.org")
		ctx := timingtest.CancelAfter(t.Context(), t, time.Second/2)

		r := waitOn(ctx, t, p, "musicbrainz.org")

		if !errors.Is(r.err, context.Canceled) || errors.Is(r.err, resilience.ErrQueueTimeout) || r.elapsed != time.Second/2 {
			t.Fatalf("err = %v after %v, want Canceled after 500ms", r.err, r.elapsed)
		}
		if next := waitOn(t.Context(), t, p, "musicbrainz.org"); next.err != nil || next.elapsed != time.Second/2 {
			t.Errorf("the next caller waited %v (err %v), want the 500ms left of the first interval, so the cancelled caller kept no slot", next.elapsed, next.err)
		}
	})
}

func refuseLive(t *testing.T, p *pacing.Pacer, host string, retryAfter time.Duration) {
	t.Helper()
	live, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://"+host+"/x", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	p.Observe(live, http.StatusServiceUnavailable, retryAfter)
}

func TestPacer_ARefusedHostTakesBackgroundRequestsAgainOnceItsRetryAfterHasPassed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		refuseLive(t, p, "musicbrainz.org", 5*time.Second)

		if err := clock.Sleep(t.Context(), 4*time.Second); err != nil {
			t.Fatal(err)
		}
		early := waitOn(pacing.Background(t.Context()), t, p, "musicbrainz.org")
		if err := clock.Sleep(t.Context(), time.Second); err != nil {
			t.Fatal(err)
		}
		late := waitOn(pacing.Background(t.Context()), t, p, "musicbrainz.org")

		if !errors.Is(early.err, pacing.ErrBackgroundHalted) || late.err != nil {
			t.Fatalf("errs = %v at 4s and %v at 5s, want halted until the Retry-After of 5s has passed, then open", early.err, late.err)
		}
	})
}

func TestPacer_ARefusalWithoutARetryAfterHoldsTheBackgroundLaneForAnHour(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		refuseLive(t, p, "musicbrainz.org", 0)

		if err := clock.Sleep(t.Context(), 59*time.Minute); err != nil {
			t.Fatal(err)
		}
		early := waitOn(pacing.Background(t.Context()), t, p, "musicbrainz.org")
		if err := clock.Sleep(t.Context(), time.Minute); err != nil {
			t.Fatal(err)
		}
		late := waitOn(pacing.Background(t.Context()), t, p, "musicbrainz.org")

		if !errors.Is(early.err, pacing.ErrBackgroundHalted) || late.err != nil {
			t.Fatalf("errs = %v at 59m and %v at 60m, want halted for an hour, then open", early.err, late.err)
		}
	})
}

func TestPacer_ARetryAfterPastAnHourHoldsTheBackgroundLaneForAnHourOnly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPacer(t)
		refuseLive(t, p, "musicbrainz.org", 3*time.Hour)

		if err := clock.Sleep(t.Context(), time.Hour); err != nil {
			t.Fatal(err)
		}

		if r := waitOn(pacing.Background(t.Context()), t, p, "musicbrainz.org"); r.err != nil {
			t.Fatalf("err = %v after an hour, want a Retry-After of 3h held for an hour at most", r.err)
		}
	})
}
