package retry_test

import (
	"altune/api/platform/outbound/internal/adapters/retry"
	"altune/api/shared/clock"
	"net/http"
	"strconv"
	"testing"
	"time"

	"pgregory.net/rapid"
)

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
