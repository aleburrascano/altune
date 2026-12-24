package shell_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/shell"
	"altune/api/shared/timingtest"
	"maps"
	"strconv"
	"testing"
	"time"
)

var bucketLabels = []string{"1", "5", "10", "25", "50", "100", "250", "500", "1000", "2500", "5000", "+Inf"}

func observedOnce(t *testing.T, d time.Duration, status int) shell.RouteLatency {
	t.Helper()
	reg := shell.New()
	reg.Observe("/r", d, status)
	got, ok := reg.Snapshot().Routes["/r"]
	if !ok {
		t.Fatalf("route /r missing after Observe(%v, %d)", d, status)
	}
	return got
}

func filledBucket(t *testing.T, got shell.RouteLatency) string {
	t.Helper()
	filled := ""
	for _, b := range got.Buckets {
		switch {
		case b.Count == 0:
		case b.Count == 1 && filled == "":
			filled = b.LeMs
		default:
			t.Fatalf("buckets = %+v, want exactly one bucket holding one observation", got.Buckets)
		}
	}
	return filled
}

func TestRegistry_SnapshotListsEveryBucketInOrder(t *testing.T) {
	got := observedOnce(t, time.Millisecond, 200)

	if len(got.Buckets) != len(bucketLabels) {
		t.Fatalf("buckets = %+v, want %d buckets", got.Buckets, len(bucketLabels))
	}
	for i, want := range bucketLabels {
		if got.Buckets[i].LeMs != want {
			t.Errorf("bucket %d le_ms = %q, want %q", i, got.Buckets[i].LeMs, want)
		}
	}
}

func TestRegistry_ObservationLandsInTheFirstBucketItFits(t *testing.T) {
	cases := map[string]struct {
		d    time.Duration
		want string
	}{
		"0 ms lands in le 1":                    {d: 0, want: "1"},
		"1 ms lands in le 1":                    {d: 1 * time.Millisecond, want: "1"},
		"2 ms lands in le 5":                    {d: 2 * time.Millisecond, want: "5"},
		"5 ms lands in le 5":                    {d: 5 * time.Millisecond, want: "5"},
		"6 ms lands in le 10":                   {d: 6 * time.Millisecond, want: "10"},
		"5000 ms lands in le 5000":              {d: 5000 * time.Millisecond, want: "5000"},
		"5001 ms lands in +Inf":                 {d: 5001 * time.Millisecond, want: "+Inf"},
		"far past the last bound lands in +Inf": {d: (1 << 30) * time.Millisecond, want: "+Inf"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := filledBucket(t, observedOnce(t, c.d, 200)); got != c.want {
				t.Errorf("Observe(%v) filled bucket %q, want %q", c.d, got, c.want)
			}
		})
	}
}

func boundOf(t *testing.T, label string) time.Duration {
	t.Helper()
	bound, err := strconv.Atoi(label)
	if err != nil {
		t.Fatal(err)
	}
	return time.Duration(bound) * time.Millisecond
}

func TestRegistry_EveryBoundIsInclusive(t *testing.T) {
	t.Run("a duration on a bound lands in that bound", func(t *testing.T) {
		for _, label := range bucketLabels[:len(bucketLabels)-1] {
			at := boundOf(t, label)
			if got := filledBucket(t, observedOnce(t, at, 200)); got != label {
				t.Errorf("Observe(%v) filled bucket %q, want %q", at, got, label)
			}
		}
	})
	t.Run("1 ms past a bound lands in the next bound", func(t *testing.T) {
		for i, label := range bucketLabels[:len(bucketLabels)-1] {
			past := boundOf(t, label) + time.Millisecond
			if got := filledBucket(t, observedOnce(t, past, 200)); got != bucketLabels[i+1] {
				t.Errorf("Observe(%v) filled bucket %q, want %q", past, got, bucketLabels[i+1])
			}
		}
	})
}

func TestRegistry_TalliesStatusClasses(t *testing.T) {
	cases := map[string]struct {
		status int
		want   shell.StatusClasses
	}{
		"200 is the first 2xx":                {status: 200, want: shell.StatusClasses{Count2xx: 1}},
		"204 is a 2xx":                        {status: 204, want: shell.StatusClasses{Count2xx: 1}},
		"299 is the last 2xx":                 {status: 299, want: shell.StatusClasses{Count2xx: 1}},
		"400 is the first 4xx":                {status: 400, want: shell.StatusClasses{Count4xx: 1}},
		"404 is a 4xx":                        {status: 404, want: shell.StatusClasses{Count4xx: 1}},
		"429 is a 4xx":                        {status: 429, want: shell.StatusClasses{Count4xx: 1}},
		"499 is the last 4xx":                 {status: 499, want: shell.StatusClasses{Count4xx: 1}},
		"500 is the first 5xx":                {status: 500, want: shell.StatusClasses{Count5xx: 1}},
		"503 is a 5xx":                        {status: 503, want: shell.StatusClasses{Count5xx: 1}},
		"599 is the last 5xx":                 {status: 599, want: shell.StatusClasses{Count5xx: 1}},
		"100 is in no class":                  {status: 100},
		"199, just below 2xx, is in no class": {status: 199},
		"300, just above 2xx, is in no class": {status: 300},
		"301 is in no class":                  {status: 301},
		"399, just below 4xx, is in no class": {status: 399},
		"0, no status, is in no class":        {status: 0},
		"-5 is in no class":                   {status: -5},
		"600, just above 5xx, is in no class": {status: 600},
		"999 is in no class":                  {status: 999},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := observedOnce(t, time.Millisecond, c.status)
			if got.Status != c.want {
				t.Errorf("status %d tallied %+v, want %+v", c.status, got.Status, c.want)
			}
			if got.Count != 1 {
				t.Errorf("status %d: count = %d, want 1, every request counts toward latency", c.status, got.Count)
			}
		})
	}
}

func TestRegistry_CountsSumAndBuckets(t *testing.T) {
	reg := shell.New()
	reg.Observe("/r", 3*time.Millisecond, 200)
	reg.Observe("/r", 7*time.Millisecond, 200)

	got := reg.Snapshot().Routes["/r"]
	if got.Count != 2 || got.SumMs != 10 {
		t.Fatalf("count, sum_ms = %d, %d, want 2, 10", got.Count, got.SumMs)
	}
	if got.Buckets[1].Count != 1 || got.Buckets[2].Count != 1 {
		t.Errorf("buckets = %+v, want one in le 5 and one in le 10", got.Buckets)
	}
}

func TestRegistry_NegativeDurationCountsAsZero(t *testing.T) {
	got := observedOnce(t, -5*time.Millisecond, 200)

	if got.SumMs != 0 || got.Buckets[0].Count != 1 {
		t.Fatalf("sum_ms = %d, buckets = %+v, want 0 and the first bucket", got.SumMs, got.Buckets)
	}
}

func TestRegistry_EmptyRouteFoldsToUnmatched(t *testing.T) {
	reg := shell.New()
	reg.Observe("", time.Millisecond, 404)

	snap := reg.Snapshot()
	if snap.Routes["unmatched"].Count != 1 {
		t.Fatalf("unmatched count = %d, want 1", snap.Routes["unmatched"].Count)
	}
	if _, ok := snap.Routes[""]; ok {
		t.Fatal("an empty route got its own key")
	}
}

func TestRegistry_FreshSnapshotHoldsOnlyTheEmptyReservedRoutes(t *testing.T) {
	snap := shell.New().Snapshot()

	if len(snap.Routes) != 2 || snap.Routes["unmatched"].Count != 0 || snap.Routes["overflow"].Count != 0 {
		t.Fatalf("fresh snapshot = %+v, want only empty unmatched and overflow", snap.Routes)
	}
	if _, ok := snap.Routes["overflow"]; !ok {
		t.Fatal("fresh snapshot lacks the overflow route")
	}
}

func TestRegistry_FoldsRoutesPastTheCapIntoOverflow(t *testing.T) {
	const maxRoutes, observed = 256, 1024
	reg := shell.New()
	for i := range observed {
		reg.Observe("/r/"+strconv.Itoa(i), time.Millisecond, 200)
	}

	snap := reg.Snapshot()
	if got, want := len(snap.Routes), maxRoutes+2; got != want {
		t.Fatalf("distinct route keys = %d, want %d (the cap plus unmatched and overflow)", got, want)
	}
	if got := snap.Routes["overflow"].Count; got != observed-maxRoutes {
		t.Fatalf("overflow count = %d, want %d", got, observed-maxRoutes)
	}
	reg.Observe("/r/0", time.Millisecond, 200)
	if got := reg.Snapshot().Routes["/r/0"].Count; got != 2 {
		t.Fatalf("a route admitted before the cap counted %d, want 2: it keeps its own key", got)
	}
}

func TestRegistry_ConcurrentObservationsLoseNoUpdate(t *testing.T) {
	reg := shell.New()
	const goroutines, perG = 32, 500
	statuses := [...]int{200, 404, 500}
	wg := timingtest.NewGroup(t)
	for g := range goroutines {
		wg.Go(t.Context(), func() {
			for i := range perG {
				reg.Observe("/shared", time.Millisecond, statuses[i%len(statuses)])
				reg.Observe("/g/"+strconv.Itoa(g), 2*time.Millisecond, 200)
			}
		})
	}
	wg.Wait()

	shared := reg.Snapshot().Routes["/shared"]
	if shared.Count != goroutines*perG {
		t.Fatalf("shared route count = %d, want %d", shared.Count, goroutines*perG)
	}
	if total := shared.Status.Count2xx + shared.Status.Count4xx + shared.Status.Count5xx; total != goroutines*perG {
		t.Fatalf("shared status tally = %d, want %d, no update was lost to a race", total, goroutines*perG)
	}
}

func TestRegistry_ObserveOnAKnownRouteAllocatesNothing(t *testing.T) {
	reg := shell.New()
	reg.Observe("/v1/tracks/{trackId}", time.Millisecond, 200)

	allocs := testing.AllocsPerRun(1000, func() {
		reg.Observe("/v1/tracks/{trackId}", 3*time.Millisecond, 200)
	})

	if allocs != 0 {
		t.Fatalf("Observe hot path = %v allocs/op, want 0", allocs)
	}
}

func deltaOf(t *testing.T, deltas []core.OutcomeDelta, route string) core.OutcomeDelta {
	t.Helper()
	for _, d := range deltas {
		if d.Route == route {
			return d
		}
	}
	t.Fatalf("route %q missing from %+v", route, deltas)
	return core.OutcomeDelta{}
}

func TestRegistry_DrainHandsOverEachCountOnceAndStartsAgainFromZero(t *testing.T) {
	reg := shell.New()
	reg.Record(shell.Request{Method: "GET", Route: "/r", Duration: 3 * time.Millisecond, Status: 200})
	reg.Record(shell.Request{Method: "GET", Route: "/r", Duration: 700 * time.Millisecond, Status: 503})

	first := deltaOf(t, reg.Drain(), "GET /r")
	second := reg.Drain()

	if first.Count2xx != 1 || first.Count5xx != 1 || first.SumMs != 703 || first.Buckets["5"] != 1 || first.Buckets["1000"] != 1 || first.Reasons["status_503"] != 1 {
		t.Errorf("first drain = %+v, want one 2xx, one 5xx as status_503, 703 ms and the 5 and 1000 buckets", first)
	}
	if len(second) != 0 {
		t.Errorf("second drain = %+v, want nothing: a drained count must not be handed over twice", second)
	}
}

func TestRegistry_ARejectReasonWinsOverTheStatusAndASuccessHasNone(t *testing.T) {
	reg := shell.New()
	reg.Record(shell.Request{Method: "GET", Route: "/r", Status: 401, RejectReason: "expired"})
	reg.Record(shell.Request{Method: "GET", Route: "/r", Status: 200})

	got := deltaOf(t, reg.Drain(), "GET /r")

	if len(got.Reasons) != 1 || got.Reasons["expired"] != 1 {
		t.Errorf("reasons = %v, want only expired once", got.Reasons)
	}
}

func TestRegistry_RestoreBringsADrainedCountBackBesideNewOnes(t *testing.T) {
	reg := shell.New()
	reg.Record(shell.Request{Method: "GET", Route: "/r", Status: 200})
	reg.Record(shell.Request{Method: "GET", Route: "/r", Status: 401, RejectReason: "expired"})
	reg.Record(shell.Request{Method: "GET", Route: "/r", Status: 503})
	failed := reg.Drain()
	reg.Record(shell.Request{Method: "GET", Route: "/r", Status: 200})
	reg.Record(shell.Request{Method: "GET", Route: "/r", Status: 401, RejectReason: "expired"})

	reg.Restore(failed)

	got := deltaOf(t, reg.Drain(), "GET /r")
	if got.Count2xx != 2 || got.Count4xx != 2 || got.Count5xx != 1 {
		t.Errorf("2xx, 4xx, 5xx after restore = %d, %d, %d, want 2, 2, 1: the restored ones and the new ones", got.Count2xx, got.Count4xx, got.Count5xx)
	}
	if want := map[string]uint64{"expired": 2, "status_503": 1}; !maps.Equal(got.Reasons, want) {
		t.Errorf("reasons after restore = %v, want %v", got.Reasons, want)
	}
}

func TestRegistry_OutcomesStayBoundedWhateverTheRoutesAndReasons(t *testing.T) {
	reg := shell.New()
	for i := range 40 {
		reg.Record(shell.Request{Method: "GET", Route: "/one", Status: 401, RejectReason: "reason" + strconv.Itoa(i)})
	}
	for i := range 400 {
		reg.Record(shell.Request{Method: "GET", Route: "/r" + strconv.Itoa(i), Status: 200})
	}

	deltas := reg.Drain()

	if len(deltas) > 257 {
		t.Errorf("%d outcome rows, want at most 256 routes and the overflow row", len(deltas))
	}
	if got := deltaOf(t, deltas, "GET /one"); len(got.Reasons) > 33 || got.Reasons["other"] == 0 {
		t.Errorf("reasons = %v, want at most 32 named and the rest under other", got.Reasons)
	}
}

func TestRegistry_TheAuthenticatedRowAndAnExpiredReasonSurviveABusyMinute(t *testing.T) {
	reg := shell.New()
	for i := range 300 {
		reg.Record(shell.Request{Method: "GET", Route: "/r" + strconv.Itoa(i), Status: 404 + i%90, Authenticated: true})
	}
	reg.Record(shell.Request{Method: "GET", Route: "/me", Status: 401, RejectReason: "expired", Authenticated: true})

	got := deltaOf(t, reg.Drain(), shell.AuthenticatedRoute)

	if got.Reasons["expired"] != 1 {
		t.Errorf("authenticated reasons = %v, want expired counted once, never folded into other", got.Reasons)
	}
	if got.Count4xx != 301 {
		t.Errorf("authenticated 4xx = %d, want all 301", got.Count4xx)
	}
}

func BenchmarkRegistryObserve(b *testing.B) {
	reg := shell.New()
	reg.Observe("/v1/tracks/{trackId}", time.Millisecond, 200)
	b.ReportAllocs()
	for b.Loop() {
		reg.Observe("/v1/tracks/{trackId}", 3*time.Millisecond, 200)
	}
}
