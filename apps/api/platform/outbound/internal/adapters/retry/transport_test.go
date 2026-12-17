package retry_test

import (
	"altune/api/platform/outbound/internal/adapters/pacing"
	"altune/api/platform/outbound/internal/adapters/retry"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"altune/api/shared/resilience"
	"altune/api/shared/timingtest"
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"pgregory.net/rapid"
)

type fakeRT struct {
	calls  int
	bodies []string
	steps  []fakeStep
}

type fakeStep struct {
	status int
	err    error
	header http.Header
	before func()
}

func (f *fakeRT) RoundTrip(req *http.Request) (*http.Response, error) {
	i := min(f.calls, len(f.steps)-1)
	f.calls++
	if req.Body != nil {
		raw, _ := io.ReadAll(req.Body)
		f.bodies = append(f.bodies, string(raw))
	}
	s := f.steps[i]
	if s.before != nil {
		s.before()
	}
	if s.err != nil {
		return nil, s.err
	}
	return &http.Response{StatusCode: s.status, Header: s.header, Body: io.NopCloser(strings.NewReader("body"))}, nil
}

func recordingSleep(rec *[]time.Duration) func(context.Context, time.Duration) error {
	return func(_ context.Context, d time.Duration) error {
		*rec = append(*rec, d)
		return nil
	}
}

func TestTransport_RefusesAMissingPacer(t *testing.T) {
	rt, err := retry.New(http.DefaultTransport, nil, retry.Options{Now: clock.Now})

	if rt != nil || !errors.Is(err, retry.ErrPacerRequired) {
		t.Fatalf("got (%v, %v), want a refusal wrapping ErrPacerRequired", rt, err)
	}
}

func newTransport(t *testing.T, base http.RoundTripper, opts retry.Options) *retry.Transport {
	t.Helper()
	pacer, err := pacing.New(clock.Now, clock.Sleep)
	if err != nil {
		t.Fatal(err)
	}
	system := retry.SystemOptions()
	if opts.Sleep == nil {
		opts.Sleep = system.Sleep
	}
	if opts.Jitter == nil {
		opts.Jitter = system.Jitter
	}
	if opts.OnRetry == nil {
		opts.OnRetry = system.OnRetry
	}
	rt, err := retry.New(base, pacer, opts)
	if err != nil {
		t.Fatal(err)
	}
	return rt
}

func TestTransport_RefusesEveryMissingOption(t *testing.T) {
	pacer, err := pacing.New(clock.Now, clock.Sleep)
	if err != nil {
		t.Fatal(err)
	}
	full := retry.SystemOptions()
	for name, drop := range map[string]func(*retry.Options){
		"now":     func(o *retry.Options) { o.Now = nil },
		"sleep":   func(o *retry.Options) { o.Sleep = nil },
		"jitter":  func(o *retry.Options) { o.Jitter = nil },
		"onRetry": func(o *retry.Options) { o.OnRetry = nil },
	} {
		opts := full
		drop(&opts)

		rt, err := retry.New(http.DefaultTransport, pacer, opts)

		if rt != nil || !errors.Is(err, retry.ErrOptionsRequired) {
			t.Errorf("without %s: got (%v, %v), want a refusal wrapping ErrOptionsRequired", name, rt, err)
		}
	}
}

func recordingDelays(t *testing.T, base http.RoundTripper, rec *[]time.Duration) *retry.Transport {
	return newTransport(t, base, retry.Options{Now: clock.Now, Sleep: recordingSleep(rec)})
}

func getReq(t *testing.T) *http.Request {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://unlisted.example.com/x", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func statusOf(t *testing.T, rt http.RoundTripper, req *http.Request) int {
	t.Helper()
	resp, err := rt.RoundTrip(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_ = resp.Body.Close()
	return resp.StatusCode
}

func TestTransport_RetriesOn503ThenSucceedsOnTheRealTimer(t *testing.T) {
	f := &fakeRT{steps: []fakeStep{{status: 503}, {status: 200}}}

	status := statusOf(t, newTransport(t, f, retry.Options{Now: clock.Now}), getReq(t))

	if status != 200 || f.calls != 2 {
		t.Errorf("status=%d calls=%d, want 200 after one retry", status, f.calls)
	}
}

func TestTransport_RetriesOn429And500(t *testing.T) {
	for _, first := range []int{429, 500} {
		f := &fakeRT{steps: []fakeStep{{status: first}, {status: 200}}}
		var delays []time.Duration

		status := statusOf(t, recordingDelays(t, f, &delays), getReq(t))

		if status != 200 || f.calls != 2 || len(delays) != 1 {
			t.Errorf("%d: status=%d calls=%d waits=%d, want 200 after one retry", first, status, f.calls, len(delays))
		}
	}
}

func hostReq(t *testing.T, ctx context.Context, host string) *http.Request {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+host+"/album/1", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func errOf(rt http.RoundTripper, req *http.Request) error {
	resp, err := rt.RoundTrip(req)
	if resp != nil {
		_ = resp.Body.Close()
	}
	return err
}

func TestTransport_ABackgroundRequestIsNeverRetriedOnA429(t *testing.T) {
	f := &fakeRT{steps: []fakeStep{{status: 429}, {status: 200}}}
	rt := newTransport(t, f, retry.Options{Now: clock.Now})

	status := statusOf(t, rt, hostReq(t, pacing.Background(t.Context()), "api.deezer.com"))

	if status != 429 || f.calls != 1 {
		t.Fatalf("status=%d calls=%d, want the 429 returned after one call", status, f.calls)
	}
}

func TestTransport_ABackgroundHostStopsAfter403AndOpensAgainOnALiveSuccess(t *testing.T) {
	for _, throttle := range []int{403, 429} {
		f := &fakeRT{steps: []fakeStep{{status: throttle}, {status: 200}}}
		rt := newTransport(t, f, retry.Options{Now: clock.Now})
		background := pacing.Background(t.Context())

		first := statusOf(t, rt, hostReq(t, background, "api.deezer.com"))
		refused := errOf(rt, hostReq(t, background, "api.deezer.com"))
		otherHost := statusOf(t, rt, hostReq(t, background, "api.music.apple.com"))
		callsWhileHalted := f.calls
		live := statusOf(t, rt, hostReq(t, t.Context(), "api.deezer.com"))
		again := errOf(rt, hostReq(t, background, "api.deezer.com"))

		if first != throttle || !errors.Is(refused, pacing.ErrBackgroundHalted) || !errors.Is(refused, pacing.ErrNoSpareCapacity) {
			t.Fatalf("%d: first=%d, second background err=%v, want the host halted for the background lane", throttle, first, refused)
		}
		if callsWhileHalted != 2 || otherHost != 200 {
			t.Fatalf("%d: calls while halted = %d (other host %d), want the halted host not called and another host unaffected", throttle, callsWhileHalted, otherHost)
		}
		if live != 200 || errors.Is(again, pacing.ErrBackgroundHalted) || !errors.Is(again, pacing.ErrNoSpareCapacity) || f.calls != 3 {
			t.Fatalf("%d: live=%d background after=%v calls=%d, want a live success to reopen the lane, which then refuses only for want of a full bucket", throttle, live, again, f.calls)
		}
	}
}

func TestTransport_AMusicBrainz503HaltsTheBackgroundLaneButAnotherHosts503DoesNot(t *testing.T) {
	for host, halted := range map[string]bool{"musicbrainz.org": true, "api.deezer.com": false} {
		f := &fakeRT{steps: []fakeStep{{status: 503}, {status: 200}}}
		rt := newTransport(t, f, retry.Options{Now: clock.Now})
		background := pacing.Background(t.Context())

		first := statusOf(t, rt, hostReq(t, background, host))
		next := errOf(rt, hostReq(t, background, host))

		if first != 503 || errors.Is(next, pacing.ErrBackgroundHalted) != halted {
			t.Fatalf("%s: first=%d next=%v, want the lane halted=%v after a 503", host, first, next, halted)
		}
	}
}

func TestTransport_ARefusalAnAdapterReportsFromAnAnswerBodyHaltsTheBackgroundLane(t *testing.T) {
	f := &fakeRT{steps: []fakeStep{{status: 200}, {status: 200}}}
	rt := newTransport(t, f, retry.Options{Now: clock.Now})
	ctx, refusals := pacing.TrackRefusals(pacing.Background(t.Context()))

	statusOf(t, rt, hostReq(t, ctx, "api.deezer.com"))
	before := errOf(rt, hostReq(t, ctx, "api.deezer.com"))
	refusals.Report()
	after := errOf(rt, hostReq(t, ctx, "api.deezer.com"))

	if errors.Is(before, pacing.ErrBackgroundHalted) || !errors.Is(after, pacing.ErrBackgroundHalted) {
		t.Fatalf("before the report err=%v, after err=%v, want the lane halted only after the report", before, after)
	}
}

func TestTransport_ALiveFailureDoesNotReopenAHaltedBackgroundLane(t *testing.T) {
	f := &fakeRT{steps: []fakeStep{{status: 403}, {status: 500}, {status: 500}, {status: 500}}}
	rt := newTransport(t, f, retry.Options{Now: clock.Now, Sleep: func(context.Context, time.Duration) error { return nil }})
	background := pacing.Background(t.Context())
	statusOf(t, rt, hostReq(t, background, "api.deezer.com"))
	statusOf(t, rt, hostReq(t, t.Context(), "api.deezer.com"))
	calls := f.calls

	err := errOf(rt, hostReq(t, background, "api.deezer.com"))

	if !errors.Is(err, pacing.ErrBackgroundHalted) || f.calls != calls {
		t.Fatalf("err=%v calls %d->%d, want the lane still halted after a live 500", err, calls, f.calls)
	}
}

func TestTransport_AStrictRequestIsNeverRetriedButStillWaitsItsTurn(t *testing.T) {
	f := &fakeRT{steps: []fakeStep{{status: 429}, {status: 200}}}
	rt := newTransport(t, f, retry.Options{Now: clock.Now})

	status := statusOf(t, rt, hostReq(t, pacing.Strict(t.Context()), "api.deezer.com"))

	if status != 429 || f.calls != 1 {
		t.Fatalf("status=%d calls=%d, want the 429 returned after one call", status, f.calls)
	}
}

func TestTransport_NoRetryOnClientErrors(t *testing.T) {
	for _, clientError := range []int{401, 403, 404, 499} {
		f := &fakeRT{steps: []fakeStep{{status: clientError}}}

		status := statusOf(t, recordingDelays(t, f, &[]time.Duration{}), getReq(t))

		if status != clientError || f.calls != 1 {
			t.Errorf("status=%d calls=%d, want %d and 1 (no retry on a client error)", status, f.calls, clientError)
		}
	}
}

func TestTransport_ExhaustsOnPersistent503(t *testing.T) {
	f := &fakeRT{steps: []fakeStep{{status: 503}}}
	var delays []time.Duration

	status := statusOf(t, recordingDelays(t, f, &delays), getReq(t))

	if status != 503 {
		t.Errorf("status = %d, want the final 503 surfaced", status)
	}
	if f.calls != 3 || len(delays) != 2 {
		t.Errorf("calls=%d waits=%d, want 3 attempts with 2 waits", f.calls, len(delays))
	}
}

func TestTransport_GivesUpAfterThreeTransportErrors(t *testing.T) {
	refused := &net.OpError{Op: "dial", Err: errors.New("connection refused")}
	f := &fakeRT{steps: []fakeStep{{err: refused}}}
	var delays []time.Duration

	resp, err := recordingDelays(t, f, &delays).RoundTrip(getReq(t))
	if resp != nil {
		defer func() { _ = resp.Body.Close() }()
	}

	if !errors.Is(err, refused) {
		t.Fatalf("err = %v, want the last transport error", err)
	}
	if f.calls != 3 || len(delays) != 2 {
		t.Errorf("calls=%d waits=%d, want 3 attempts with 2 waits between them", f.calls, len(delays))
	}
}

func TestTransport_RecoversFromATransportError(t *testing.T) {
	f := &fakeRT{steps: []fakeStep{{err: errors.New("reset")}, {status: 200}}}

	status := statusOf(t, recordingDelays(t, f, &[]time.Duration{}), getReq(t))

	if status != 200 || f.calls != 2 {
		t.Errorf("status=%d calls=%d, want 200 after one retry", status, f.calls)
	}
}

func TestTransport_BackoffGrowsWithEachAttemptAndItsJitter(t *testing.T) {
	cases := map[float64][]time.Duration{
		0.25: {225 * time.Millisecond, 450 * time.Millisecond},
		0.5:  {250 * time.Millisecond, 500 * time.Millisecond},
		0.75: {275 * time.Millisecond, 550 * time.Millisecond},
	}
	for draw, want := range cases {
		f := &fakeRT{steps: []fakeStep{{status: 503}, {status: 503}, {status: 200}}}
		var delays []time.Duration
		rt := newTransport(t, f, retry.Options{Now: clock.Now, Sleep: recordingSleep(&delays), Jitter: func() float64 { return draw }})

		statusOf(t, rt, getReq(t))

		if len(delays) != 2 || delays[0] != want[0] || delays[1] != want[1] {
			t.Errorf("draw %v: delays = %v, want %v", draw, delays, want)
		}
	}
}

func TestTransport_AnUpstreamThatNeverRecoversIsTriedThreeTimesWithEveryWaitPinned(t *testing.T) {
	f := &fakeRT{steps: []fakeStep{{status: 503}}}
	var delays []time.Duration
	rt := newTransport(t, f, retry.Options{Now: clock.Now, Sleep: recordingSleep(&delays), Jitter: func() float64 { return 0.5 }})

	statusOf(t, rt, getReq(t))

	want := []time.Duration{250 * time.Millisecond, 500 * time.Millisecond}
	if f.calls != 3 || len(delays) != len(want) || delays[0] != want[0] || delays[1] != want[1] {
		t.Errorf("calls = %d, delays = %v, want 3 calls and exactly the waits %v; a change to the attempt limit must change this test", f.calls, delays, want)
	}
}

func TestTransport_DefaultJitterVariesTheBackoffWithinItsBound(t *testing.T) {
	const base = 250 * time.Millisecond
	spread := base / 5
	seen := map[time.Duration]struct{}{}
	for range 50 {
		var delays []time.Duration
		f := &fakeRT{steps: []fakeStep{{status: 503}, {status: 200}}}

		statusOf(t, recordingDelays(t, f, &delays), getReq(t))

		if delays[0] < base-spread || delays[0] > base+spread {
			t.Fatalf("backoff %v outside bound [%v,%v]", delays[0], base-spread, base+spread)
		}
		seen[delays[0]] = struct{}{}
	}
	if len(seen) < 2 {
		t.Fatalf("backoff never varied across 50 retries (no jitter); saw %v", seen)
	}
}

func TestTransport_SeededJitterStaysWithinItsBound(t *testing.T) {
	const base = 250 * time.Millisecond
	spread := base / 5
	rng := rand.New(rand.NewPCG(1, 2))
	for range 50 {
		var delays []time.Duration
		f := &fakeRT{steps: []fakeStep{{status: 503}, {status: 200}}}
		rt := newTransport(t, f, retry.Options{Now: clock.Now, Sleep: recordingSleep(&delays), Jitter: rng.Float64})

		statusOf(t, rt, getReq(t))

		if delays[0] < base-spread || delays[0] > base+spread {
			t.Fatalf("backoff %v outside bound [%v,%v]", delays[0], base-spread, base+spread)
		}
	}
}

func TestTransport_NoRetryOnContextDeadlineOrCancel(t *testing.T) {
	for _, final := range []error{context.DeadlineExceeded, context.Canceled} {
		f := &fakeRT{steps: []fakeStep{{err: final}}}

		resp, err := recordingDelays(t, f, &[]time.Duration{}).RoundTrip(getReq(t))
		if resp != nil {
			t.Cleanup(func() { _ = resp.Body.Close() })
		}

		if !errors.Is(err, final) {
			t.Fatalf("err = %v, want %v", err, final)
		}
		if f.calls != 1 {
			t.Errorf("%v: calls = %d, want 1 (budget gone, no further attempts)", final, f.calls)
		}
	}
}

func TestTransport_TheRealTimerStopsWaitingWhenTheRequestIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f := &fakeRT{steps: []fakeStep{{status: 503, before: cancel}, {status: 200}}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://unlisted.example.com/x", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := newTransport(t, f, retry.Options{Now: clock.Now}).RoundTrip(req)
	if resp != nil {
		defer func() { _ = resp.Body.Close() }()
	}

	if !errors.Is(err, context.Canceled) || f.calls != 1 {
		t.Fatalf("err=%v calls=%d, want context.Canceled after the first attempt", err, f.calls)
	}
}

func TestTransport_AFailedWaitEndsTheRoundTrip(t *testing.T) {
	waitFailed := errors.New("wait failed")
	f := &fakeRT{steps: []fakeStep{{status: 503}, {status: 200}}}
	rt := newTransport(t, f, retry.Options{Now: clock.Now, Sleep: func(context.Context, time.Duration) error { return waitFailed }})

	resp, err := rt.RoundTrip(getReq(t))
	if resp != nil {
		defer func() { _ = resp.Body.Close() }()
	}

	if !errors.Is(err, waitFailed) || f.calls != 1 {
		t.Fatalf("err=%v calls=%d, want the wait error after one attempt", err, f.calls)
	}
}

func retryAfterDelays(t *testing.T, header http.Header) []time.Duration {
	t.Helper()
	f := &fakeRT{steps: []fakeStep{{status: 429, header: header}, {status: 200}}}
	var delays []time.Duration
	rt := newTransport(t, f, retry.Options{Now: clock.Now, Sleep: recordingSleep(&delays), Jitter: func() float64 { return 0.5 }})
	statusOf(t, rt, getReq(t))
	return delays
}

func TestTransport_HonorsRetryAfterSeconds(t *testing.T) {
	delays := retryAfterDelays(t, http.Header{"Retry-After": []string{" 2 "}})

	if len(delays) != 1 || delays[0] != 2*time.Second {
		t.Errorf("delays = %v, want one 2s wait from Retry-After (not the fixed backoff)", delays)
	}
}

func TestTransport_HonorsRetryAfterHTTPDate(t *testing.T) {
	when := clock.Now().Add(5 * time.Second).UTC().Format(http.TimeFormat)

	delays := retryAfterDelays(t, http.Header{"Retry-After": []string{when}})

	if len(delays) != 1 || delays[0] < 3*time.Second || delays[0] > 6*time.Second {
		t.Errorf("delays = %v, want one wait of roughly 5s from the HTTP-date Retry-After", delays)
	}
}

func TestTransport_CapsRetryAfter(t *testing.T) {
	far := clock.Now().Add(time.Hour).UTC().Format(http.TimeFormat)
	for _, value := range []string{"31", "100000", "10000000000", "18446744074", far} {
		delays := retryAfterDelays(t, http.Header{"Retry-After": []string{value}})

		if len(delays) != 1 || delays[0] != 30*time.Second {
			t.Errorf("Retry-After %q: delays = %v, want a single wait capped at 30s", value, delays)
		}
	}
}

func TestTransport_KeepsARetryAfterAtTheCap(t *testing.T) {
	delays := retryAfterDelays(t, http.Header{"Retry-After": []string{"30"}})

	if len(delays) != 1 || delays[0] != 30*time.Second {
		t.Errorf("delays = %v, want a single 30s wait", delays)
	}
}

func TestTransport_AnyRetryAfterInSecondsWaitsItsValueClampedToZeroAndThirtySeconds(t *testing.T) {
	rapid.Check(t, func(r *rapid.T) {
		secs := rapid.IntRange(-1000, 100000).Draw(r, "seconds")

		delays := retryAfterDelays(t, http.Header{"Retry-After": []string{strconv.Itoa(secs)}})

		want := time.Duration(min(secs, 30)) * time.Second
		if secs <= 0 {
			want = 250 * time.Millisecond
		}
		if len(delays) != 1 || delays[0] != want {
			r.Fatalf("Retry-After %d: delays = %v, want one wait of %v", secs, delays, want)
		}
	})
}

func TestTransport_FallsBackWithoutAUsableRetryAfter(t *testing.T) {
	past := clock.Now().Add(-time.Hour).UTC().Format(http.TimeFormat)
	cases := map[string]http.Header{
		"absent":   nil,
		"blank":    {"Retry-After": []string{"  "}},
		"garbage":  {"Retry-After": []string{"soon"}},
		"negative": {"Retry-After": []string{"-5"}},
		"zero":     {"Retry-After": []string{"0"}},
		"past":     {"Retry-After": []string{past}},
	}
	for name, h := range cases {
		delays := retryAfterDelays(t, h)

		if len(delays) != 1 || delays[0] != 250*time.Millisecond {
			t.Errorf("%s: delays = %v, want the fixed backoff base 250ms", name, delays)
		}
	}
}

func TestTransport_RetriesNoBodyGet(t *testing.T) {
	f := &fakeRT{steps: []fakeStep{{status: 503}, {status: 200}}}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://unlisted.example.com/x", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	statusOf(t, recordingDelays(t, f, &[]time.Duration{}), req)

	if f.calls != 2 {
		t.Errorf("calls = %d, want 2 (one retry)", f.calls)
	}
	if req.Body != http.NoBody {
		t.Errorf("retried body = %v, want http.NoBody", req.Body)
	}
}

func TestTransport_ResendsAReplayableBodyOnRetry(t *testing.T) {
	f := &fakeRT{steps: []fakeStep{{status: 503}, {status: 200}}}
	req, err := http.NewRequestWithContext(resilience.MarkRetrySafe(t.Context()), http.MethodPost, "https://unlisted.example.com/x", bytes.NewReader([]byte("payload")))
	if err != nil {
		t.Fatal(err)
	}

	statusOf(t, recordingDelays(t, f, &[]time.Duration{}), req)

	if len(f.bodies) != 2 || f.bodies[0] != "payload" || f.bodies[1] != "payload" {
		t.Errorf("bodies sent = %q, want the payload on both attempts", f.bodies)
	}
}

func postReq(t *testing.T, ctx context.Context, method string) *http.Request {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, method, "https://unlisted.example.com/x", bytes.NewReader([]byte("payload")))
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func TestTransport_APostUnmarkedIsSentOnceOnA503(t *testing.T) {
	f := &fakeRT{steps: []fakeStep{{status: 503}, {status: 200}}}

	got := statusOf(t, recordingDelays(t, f, &[]time.Duration{}), postReq(t, t.Context(), http.MethodPost))

	if got != 503 || f.calls != 1 {
		t.Errorf("status = %d after %d calls, want the 503 returned after exactly one send", got, f.calls)
	}
}

func TestTransport_APostUnmarkedIsSentOnceAfterATransportError(t *testing.T) {
	f := &fakeRT{steps: []fakeStep{{err: errors.New("connection reset")}, {status: 200}}}

	resp, err := recordingDelays(t, f, &[]time.Duration{}).RoundTrip(postReq(t, t.Context(), http.MethodPost))
	if err == nil {
		_ = resp.Body.Close()
		t.Fatal("expected the transport error to be returned")
	}
	if f.calls != 1 {
		t.Errorf("calls = %d, want 1", f.calls)
	}
}

func TestTransport_APostMarkedIsRetriedOnA503(t *testing.T) {
	f := &fakeRT{steps: []fakeStep{{status: 503}, {status: 200}}}

	got := statusOf(t, recordingDelays(t, f, &[]time.Duration{}), postReq(t, resilience.MarkRetrySafe(t.Context()), http.MethodPost))

	if got != 200 || f.calls != 2 {
		t.Errorf("status = %d after %d calls, want 200 after 2", got, f.calls)
	}
}

func TestTransport_IdempotentMethodsAreRetriedWithoutAMark(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace, http.MethodPut, http.MethodDelete} {
		f := &fakeRT{steps: []fakeStep{{status: 503}, {status: 200}}}

		got := statusOf(t, recordingDelays(t, f, &[]time.Duration{}), postReq(t, t.Context(), method))

		if got != 200 || f.calls != 2 {
			t.Errorf("%s: status = %d after %d calls, want 200 after 2", method, got, f.calls)
		}
	}
}

func TestTransport_APatchUnmarkedIsSentOnce(t *testing.T) {
	f := &fakeRT{steps: []fakeStep{{status: 503}, {status: 200}}}

	statusOf(t, recordingDelays(t, f, &[]time.Duration{}), postReq(t, t.Context(), http.MethodPatch))

	if f.calls != 1 {
		t.Errorf("calls = %d, want 1", f.calls)
	}
}

func TestTransport_RetryRefusesUnreplayableBody(t *testing.T) {
	f := &fakeRT{steps: []fakeStep{{status: 503}, {status: 200}}}
	req, err := http.NewRequestWithContext(resilience.MarkRetrySafe(t.Context()), http.MethodPost, "https://unlisted.example.com/x", io.NopCloser(strings.NewReader("payload")))
	if err != nil {
		t.Fatal(err)
	}

	resp, err := recordingDelays(t, f, &[]time.Duration{}).RoundTrip(req)
	if err == nil {
		_ = resp.Body.Close()
		t.Fatal("expected an error for a body that cannot be replayed")
	}
	if f.calls != 1 {
		t.Errorf("calls = %d, want 1 (no retry)", f.calls)
	}
}

const musicBrainzPacingGap = time.Second

func musicBrainzReq(t *testing.T) *http.Request {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://musicbrainz.org/x", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func TestTransport_PacesAProviderHostBeforeEveryAttempt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeRT{steps: []fakeStep{{status: 503}, {status: 200}}}
		rt := newTransport(t, f, retry.Options{Now: clock.Now, Sleep: recordingSleep(&[]time.Duration{})})
		start := clock.Now()

		status := statusOf(t, rt, musicBrainzReq(t))

		if waited := clock.Now().Sub(start); status != 200 || waited != musicBrainzPacingGap {
			t.Fatalf("status=%d after %v, want 200 with the retry held %v for musicbrainz.org's pace", status, waited, musicBrainzPacingGap)
		}
	})
}

func TestTransport_APacingFailureIsFinal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeRT{steps: []fakeStep{{status: 200}, {status: 200}}}
		retried := 0
		rt := newTransport(t, f, retry.Options{Now: clock.Now, Sleep: recordingSleep(&[]time.Duration{}), OnRetry: func(string) { retried++ }})
		statusOf(t, rt, musicBrainzReq(t))
		ctx, cancel := context.WithTimeout(t.Context(), musicBrainzPacingGap/2)
		defer cancel()

		resp, err := rt.RoundTrip(musicBrainzReq(t).WithContext(ctx))
		if resp != nil {
			defer func() { _ = resp.Body.Close() }()
		}

		if err == nil || f.calls != 1 || retried != 0 {
			t.Fatalf("err=%v calls=%d retries=%d, want the pacing refusal with no second request and no retry", err, f.calls, retried)
		}
	})
}

func TestTransport_RetriesA429OnAPacedProviderHost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeRT{steps: []fakeStep{{status: 429}, {status: 200}}}
		rt := newTransport(t, f, retry.Options{Now: clock.Now, Sleep: recordingSleep(&[]time.Duration{})})

		status := statusOf(t, rt, musicBrainzReq(t))

		if status != 200 || f.calls != 2 {
			t.Fatalf("status=%d calls=%d, want 200 after 2 calls", status, f.calls)
		}
	})
}

type firstCallFailsRT struct{ calls atomic.Int32 }

func (f *firstCallFailsRT) RoundTrip(r *http.Request) (*http.Response, error) {
	status := http.StatusOK
	if f.calls.Add(1) == 1 {
		status = http.StatusServiceUnavailable
	}
	return &http.Response{StatusCode: status, Body: http.NoBody, Request: r}, nil
}

func TestTransport_ARetryOnABoundedQueueHostWaitsInsteadOfBeingShed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const callers = 4
		rt := newTransport(t, &firstCallFailsRT{}, retry.Options{Now: clock.Now})
		statuses := make([]int, callers)
		errs := make([]error, callers)
		wg := timingtest.NewGroup(t)
		for i := range callers {
			wg.Go(t.Context(), func() {
				resp, err := rt.RoundTrip(musicBrainzReq(t))
				if err == nil {
					statuses[i] = resp.StatusCode
					_ = resp.Body.Close()
				}
				errs[i] = err
			})
		}
		wg.Wait()

		for i := range callers {
			if errs[i] != nil || statuses[i] != http.StatusOK {
				t.Errorf("caller %d: status=%d err=%v, want its retry to wait for a slot and succeed", i, statuses[i], errs[i])
			}
		}
	})
}

func TestTransport_LeavesAnUnlistedHostUnpaced(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fakeRT{steps: []fakeStep{{status: 503}, {status: 503}, {status: 200}}}
		rt := newTransport(t, f, retry.Options{Now: clock.Now, Sleep: recordingSleep(&[]time.Duration{})})
		start := clock.Now()

		statusOf(t, rt, getReq(t))

		if waited := clock.Now().Sub(start); waited != 0 {
			t.Fatalf("an unlisted host waited %v across its attempts, want no pacing", waited)
		}
	})
}

type retryLogRecorder struct {
	mu    sync.Mutex
	warns []map[string]string
}

func (h *retryLogRecorder) Enabled(context.Context, slog.Level) bool { return true }

func (h *retryLogRecorder) Handle(_ context.Context, r slog.Record) error {
	if r.Level != slog.LevelWarn {
		return nil
	}
	attrs := map[string]string{"msg": r.Message}
	r.Attrs(func(a slog.Attr) bool {
		attrs[a.Key] = a.Value.String()
		return true
	})
	h.mu.Lock()
	defer h.mu.Unlock()
	h.warns = append(h.warns, attrs)
	return nil
}

func (h *retryLogRecorder) WithAttrs([]slog.Attr) slog.Handler { return h }

func (h *retryLogRecorder) WithGroup(string) slog.Handler { return h }

func captureRetryLogs(t *testing.T) *retryLogRecorder {
	t.Helper()
	rec := &retryLogRecorder{}
	logging.UseHandler(t, rec)
	return rec
}

const retrySecretQuery = "q=private+search+text"

func secretReq(t *testing.T) *http.Request {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.deezer.com/search/private-path?"+retrySecretQuery, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func roundTripRecordingRetries(t *testing.T, steps []fakeStep) []string {
	t.Helper()
	var retried []string
	rt := newTransport(t, &fakeRT{steps: steps}, retry.Options{
		Now:     clock.Now,
		Sleep:   recordingSleep(&[]time.Duration{}),
		OnRetry: func(host string) { retried = append(retried, host) },
	})
	statusOf(t, rt, secretReq(t))
	return retried
}

func TestTransport_LogsAndCountsEachRetriedAttempt(t *testing.T) {
	logs := captureRetryLogs(t)

	retried := roundTripRecordingRetries(t, []fakeStep{{status: 503}, {status: 429}, {status: 200}})

	if len(logs.warns) != 2 {
		t.Fatalf("got %d Warn records, want 2 (one per retried attempt): %v", len(logs.warns), logs.warns)
	}
	for i, want := range []struct{ attempt, status string }{{"2", "503"}, {"3", "429"}} {
		w := logs.warns[i]
		if w["msg"] != "provider.retry" || w["host"] != "api.deezer.com" || w["attempt"] != want.attempt || w["status"] != want.status || w["delay"] == "" {
			t.Errorf("warn %d = %v, want provider.retry host=api.deezer.com attempt=%s status=%s with a delay", i, w, want.attempt, want.status)
		}
	}
	if len(retried) != 2 || retried[0] != "api.deezer.com" || retried[1] != "api.deezer.com" {
		t.Errorf("retry recorder saw %v, want two retries on api.deezer.com", retried)
	}
}

type timeoutError struct{}

func (timeoutError) Error() string   { return "i/o timeout" }
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }

func TestTransport_RetryAfterTransportErrorNamesTheErrorClass(t *testing.T) {
	cases := map[string]error{
		"dial":      &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")},
		"timeout":   &net.OpError{Op: "read", Net: "tcp", Err: timeoutError{}},
		"transport": errors.New("connection reset"),
	}
	for class, transportErr := range cases {
		logs := captureRetryLogs(t)

		roundTripRecordingRetries(t, []fakeStep{{err: transportErr}, {status: 200}})

		if len(logs.warns) != 1 || logs.warns[0]["error_class"] != class {
			t.Errorf("warns = %v, want one with error_class=%s", logs.warns, class)
		}
		if _, ok := logs.warns[0]["status"]; ok {
			t.Errorf("warn %v names a status for a transport error", logs.warns[0])
		}
	}
}

func TestTransport_RetryLogCarriesNoPathOrQuery(t *testing.T) {
	logs := captureRetryLogs(t)

	roundTripRecordingRetries(t, []fakeStep{{status: 503}, {status: 200}})

	if len(logs.warns) == 0 {
		t.Fatal("no retry Warn written")
	}
	for _, w := range logs.warns {
		for k, v := range w {
			if strings.Contains(v, "private") || strings.Contains(v, "/search") {
				t.Errorf("retry log attr %s=%q leaks the URL path or query", k, v)
			}
		}
	}
}

func TestTransport_FirstAttemptSuccessLogsNothing(t *testing.T) {
	logs := captureRetryLogs(t)

	retried := roundTripRecordingRetries(t, []fakeStep{{status: 200}})

	if len(logs.warns) != 0 || len(retried) != 0 {
		t.Fatalf("first-attempt success wrote %d Warn records and %d retries, want none", len(logs.warns), len(retried))
	}
}
