package shell_test

import (
	"altune/api/platform/requestmetrics"
	"altune/api/platform/requestmetrics/requestmetricstest"
	"altune/api/shared/background"
	"altune/api/shared/httpserver"
	"altune/api/shared/timingtest"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

var (
	leBoundsMs   = []int64{1, 5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000}
	bucketLabels = labelsOf(leBoundsMs)
)

func labelsOf(bounds []int64) []string {
	labels := make([]string, 0, len(bounds)+1)
	for _, bound := range bounds {
		labels = append(labels, strconv.FormatInt(bound, 10))
	}
	return append(labels, "+Inf")
}

func newModule(now func() time.Time) *requestmetrics.Module {
	return requestmetricstest.New(requestmetricstest.Deps{Now: now})
}

func recordOutcome(t testing.TB, m *requestmetrics.Module, o httpserver.Outcome) {
	t.Helper()
	_, done := m.Observe(httptest.NewRequestWithContext(t.Context(), o.Method, "/", http.NoBody))
	done(o)
}

type hit struct {
	route  string
	took   time.Duration
	status int
}

func record(t testing.TB, m *requestmetrics.Module, h hit) {
	t.Helper()
	recordOutcome(t, m, httpserver.Outcome{Method: http.MethodGet, Route: h.route, Duration: h.took, Status: h.status})
}

func observedOnce(t *testing.T, d time.Duration, status int) requestmetrics.RouteRequests {
	t.Helper()
	m := newModule(fixedNow)
	record(t, m, hit{"/r", d, status})
	got, ok := m.Snapshot().Routes["/r"]
	if !ok {
		t.Fatalf("route /r missing after a request of %v answered %d", d, status)
	}
	return got
}

func filledBucket(t *testing.T, got requestmetrics.RouteRequests) string {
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

func TestRecorder_ObservationLandsInTheFirstBucketItFits(t *testing.T) {
	cases := map[string]struct {
		d    time.Duration
		want string
	}{
		"0 ms lands in le 1":                    {d: 0, want: "1"},
		"far past the last bound lands in +Inf": {d: (1 << 30) * time.Millisecond, want: "+Inf"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if got := filledBucket(t, observedOnce(t, c.d, 200)); got != c.want {
				t.Errorf("a request of %v filled bucket %q, want %q", c.d, got, c.want)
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

func TestRecorder_EveryBoundIsInclusive(t *testing.T) {
	t.Run("a duration on a bound lands in that bound", func(t *testing.T) {
		for _, label := range bucketLabels[:len(bucketLabels)-1] {
			at := boundOf(t, label)
			if got := filledBucket(t, observedOnce(t, at, 200)); got != label {
				t.Errorf("a request of %v filled bucket %q, want %q", at, got, label)
			}
		}
	})
	t.Run("1 ms past a bound lands in the next bound", func(t *testing.T) {
		for i, label := range bucketLabels[:len(bucketLabels)-1] {
			past := boundOf(t, label) + time.Millisecond
			if got := filledBucket(t, observedOnce(t, past, 200)); got != bucketLabels[i+1] {
				t.Errorf("a request of %v filled bucket %q, want %q", past, got, bucketLabels[i+1])
			}
		}
	})
}

func TestRecorder_TalliesStatusClasses(t *testing.T) {
	cases := map[string]struct {
		status int
		want   requestmetrics.StatusClasses
	}{
		"200 is the first 2xx":                {status: 200, want: requestmetrics.StatusClasses{Count2xx: 1}},
		"299 is the last 2xx":                 {status: 299, want: requestmetrics.StatusClasses{Count2xx: 1}},
		"400 is the first 4xx":                {status: 400, want: requestmetrics.StatusClasses{Count4xx: 1}},
		"499 is the last 4xx":                 {status: 499, want: requestmetrics.StatusClasses{Count4xx: 1}},
		"500 is the first 5xx":                {status: 500, want: requestmetrics.StatusClasses{Count5xx: 1}},
		"599 is the last 5xx":                 {status: 599, want: requestmetrics.StatusClasses{Count5xx: 1}},
		"199, just below 2xx, is in no class": {status: 199},
		"300, just above 2xx, is in no class": {status: 300},
		"399, just below 4xx, is in no class": {status: 399},
		"0, no status, is in no class":        {status: 0},
		"600, just above 5xx, is in no class": {status: 600},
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

func TestRecorder_NegativeDurationCountsAsZero(t *testing.T) {
	got := observedOnce(t, -5*time.Millisecond, 200)

	if got.SumMs != 0 || got.Buckets[0].Count != 1 {
		t.Fatalf("sum_ms = %d, buckets = %+v, want 0 and the first bucket", got.SumMs, got.Buckets)
	}
}

func TestNewRecorder_RefusesARecorderWithNoClock(t *testing.T) {
	err := background.Try("new recorder", func() { newModule(nil) })

	var panicked *background.PanicError
	if !errors.As(err, &panicked) || panicked.Value != "requestmetrics: a recorder needs a clock" {
		t.Errorf("a module with no clock gave %v, want a panic that names the missing clock", err)
	}
}

func TestRecorder_FoldsRoutesPastTheCapIntoOverflow(t *testing.T) {
	const maxRoutes, observed = 256, 1024
	m := newModule(fixedNow)
	for i := range observed {
		record(t, m, hit{"/r/" + strconv.Itoa(i), time.Millisecond, 200})
	}

	snap := m.Snapshot()
	if got, want := len(snap.Routes), maxRoutes+2; got != want {
		t.Fatalf("distinct route keys = %d, want %d (the cap plus unmatched and overflow)", got, want)
	}
	if got := snap.Routes["overflow"].Count; got != observed-maxRoutes {
		t.Fatalf("overflow count = %d, want %d", got, observed-maxRoutes)
	}
}

func TestRecorder_TheSnapshotNames256RoutesAndCountsThe257thUnderOverflow(t *testing.T) {
	m := newModule(fixedNow)
	for i := range 257 {
		record(t, m, hit{"/r/" + strconv.Itoa(i), time.Millisecond, 200})
	}

	snap := m.Snapshot()
	last, named := snap.Routes["/r/255"]
	_, past := snap.Routes["/r/256"]
	if !named || last.Count != 1 || past || snap.Routes["overflow"].Count != 1 {
		t.Errorf("after 257 routes the 256th is named %t with %d, the 257th named %t, overflow holds %d; want the 256th named with 1, the 257th not named, and overflow 1",
			named, last.Count, past, snap.Routes["overflow"].Count)
	}
}

func TestRecorder_RoutesSeenAtOnceDoNotPassTheCap(t *testing.T) {
	const rounds, goroutines = 50, 64
	most := 0
	for round := range rounds {
		m := newModule(fixedNow)
		for i := range 250 {
			record(t, m, hit{"/r/" + strconv.Itoa(i), time.Millisecond, 200})
		}
		start := make(chan struct{})
		wg := timingtest.NewGroup(t)
		for g := range goroutines {
			wg.Go(t.Context(), func() {
				<-start
				record(t, m, hit{"/new/" + strconv.Itoa(round) + "/" + strconv.Itoa(g), time.Millisecond, 200})
			})
		}
		close(start)
		wg.Wait()
		most = max(most, len(m.Snapshot().Routes))
	}

	if most > 258 {
		t.Errorf("most route keys after %d routes arrived at once = %d, want at most 258: the 256 cap plus unmatched and overflow", goroutines, most)
	}
}

func TestRecorder_ANewRouteSeenAtOnceKeepsEveryCountInOneSlot(t *testing.T) {
	const rounds, goroutines = 500, 64
	for round := range rounds {
		m := newModule(fixedNow)
		for i := range 254 {
			record(t, m, hit{"/r/" + strconv.Itoa(i), time.Millisecond, 200})
		}
		start := make(chan struct{})
		wg := timingtest.NewGroup(t)
		for range goroutines {
			wg.Go(t.Context(), func() {
				<-start
				record(t, m, hit{"/new", time.Millisecond, 200})
			})
		}
		close(start)
		wg.Wait()
		record(t, m, hit{"/last", time.Millisecond, 200})

		snap := m.Snapshot()
		got, last := snap.Routes["/new"].Count, snap.Routes["/last"].Count
		if got != goroutines || last != 1 {
			t.Fatalf("round %d: a new route seen by %d requests at once counted %d, and the 256th route after it %d; want %d and 1: the new route takes one slot and keeps every count",
				round, goroutines, got, last, goroutines)
		}
	}
}

func TestRecorder_ARouteAdmittedBeforeTheCapKeepsItsKeyAfterIt(t *testing.T) {
	m := newModule(fixedNow)
	for i := range 300 {
		record(t, m, hit{"/r/" + strconv.Itoa(i), time.Millisecond, 200})
	}

	record(t, m, hit{"/r/0", time.Millisecond, 200})

	if got := m.Snapshot().Routes["/r/0"].Count; got != 2 {
		t.Fatalf("a route admitted before the cap counted %d, want 2: it keeps its own key", got)
	}
}

func TestRecorder_ConcurrentObservationsLoseNoUpdate(t *testing.T) {
	m := newModule(fixedNow)
	const goroutines, perG = 32, 500
	statuses := [...]int{200, 404, 500}
	wg := timingtest.NewGroup(t)
	for g := range goroutines {
		wg.Go(t.Context(), func() {
			for i := range perG {
				record(t, m, hit{"/shared", time.Millisecond, statuses[i%len(statuses)]})
				record(t, m, hit{"/g/" + strconv.Itoa(g), 2 * time.Millisecond, 200})
			}
		})
	}
	wg.Wait()

	shared := m.Snapshot().Routes["/shared"]
	if shared.Count != goroutines*perG {
		t.Fatalf("shared route count = %d, want %d", shared.Count, goroutines*perG)
	}
	if total := shared.Status.Count2xx + shared.Status.Count4xx + shared.Status.Count5xx; total != goroutines*perG {
		t.Fatalf("shared status tally = %d, want %d, no update was lost to a race", total, goroutines*perG)
	}
}

func TestRecorder_ConcurrentRecordsLoseNoOutcomeCount(t *testing.T) {
	m := newModule(fixedNow)
	const goroutines, perG = 32, 200
	wg := timingtest.NewGroup(t)
	for range goroutines {
		wg.Go(t.Context(), func() {
			for range perG {
				recordOutcome(t, m, httpserver.Outcome{Method: http.MethodGet, Route: "/shared", Status: 500, UserID: "user-1"})
			}
		})
	}
	wg.Wait()

	if err := m.Flush(t.Context()); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	for _, row := range []requestmetrics.RowName{"GET /shared", "any authenticated"} {
		got, err := m.Counts(t.Context(), requestmetrics.OutcomeFilter{Row: row, Bad: requestmetrics.BadStatus(500), Since: flushAt.Truncate(time.Hour), Until: flushAt.Truncate(time.Hour).Add(time.Hour)})
		if err != nil || got.Total() != goroutines*perG || got.Good() != 0 {
			t.Errorf("%s = %d in all and %d good, %v; want %d in all, every one a status_500", row, got.Total(), got.Good(), err, goroutines*perG)
		}
	}
}

func BenchmarkRecorderRecordInParallel(b *testing.B) {
	m := newModule(fixedNow)
	routes := make([]string, 64)
	for i := range routes {
		routes[i] = "/v1/r/" + strconv.Itoa(i)
		record(b, m, hit{routes[i], time.Millisecond, 200})
	}
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		req := httptest.NewRequestWithContext(b.Context(), http.MethodGet, "/", http.NoBody)
		for i := 0; pb.Next(); i++ {
			_, done := m.Observe(req)
			done(httpserver.Outcome{Method: http.MethodGet, Route: routes[i%len(routes)], Duration: 3 * time.Millisecond, Status: 200})
		}
	})
}

func BenchmarkRecorderRecord(b *testing.B) {
	m := newModule(fixedNow)
	record(b, m, hit{"/v1/tracks/{trackId}", time.Millisecond, 200})
	b.ReportAllocs()
	for b.Loop() {
		record(b, m, hit{"/v1/tracks/{trackId}", 3 * time.Millisecond, 200})
	}
}
