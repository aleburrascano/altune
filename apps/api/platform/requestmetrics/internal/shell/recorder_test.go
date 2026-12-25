package shell_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/shell"
	"altune/api/shared/background"
	"altune/api/shared/timingtest"
	"errors"
	"strconv"
	"testing"
	"time"
)

var bucketLabels = []string{"1", "5", "10", "25", "50", "100", "250", "500", "1000", "2500", "5000", "+Inf"}

func recordSeen(reg *shell.Recorder, seen core.Seen) {
	reg.Record(core.ParseRequest(seen))
}

func record(reg *shell.Recorder, route string, d time.Duration, status int) {
	recordSeen(reg, core.Seen{Method: "GET", Route: route, Duration: d, Status: status})
}

func observedOnce(t *testing.T, d time.Duration, status int) shell.RouteRequests {
	t.Helper()
	reg := shell.New(fixedNow)
	record(reg, "/r", d, status)
	got, ok := reg.Snapshot().Routes["/r"]
	if !ok {
		t.Fatalf("route /r missing after Record(%v, %d)", d, status)
	}
	return got
}

func filledBucket(t *testing.T, got shell.RouteRequests) string {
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

func TestRecorder_SnapshotListsEveryBucketInOrder(t *testing.T) {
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
				t.Errorf("Record(%v) filled bucket %q, want %q", c.d, got, c.want)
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
				t.Errorf("Record(%v) filled bucket %q, want %q", at, got, label)
			}
		}
	})
	t.Run("1 ms past a bound lands in the next bound", func(t *testing.T) {
		for i, label := range bucketLabels[:len(bucketLabels)-1] {
			past := boundOf(t, label) + time.Millisecond
			if got := filledBucket(t, observedOnce(t, past, 200)); got != bucketLabels[i+1] {
				t.Errorf("Record(%v) filled bucket %q, want %q", past, got, bucketLabels[i+1])
			}
		}
	})
}

func TestRecorder_TalliesStatusClasses(t *testing.T) {
	cases := map[string]struct {
		status int
		want   shell.StatusClasses
	}{
		"200 is the first 2xx":                {status: 200, want: shell.StatusClasses{Count2xx: 1}},
		"299 is the last 2xx":                 {status: 299, want: shell.StatusClasses{Count2xx: 1}},
		"400 is the first 4xx":                {status: 400, want: shell.StatusClasses{Count4xx: 1}},
		"499 is the last 4xx":                 {status: 499, want: shell.StatusClasses{Count4xx: 1}},
		"500 is the first 5xx":                {status: 500, want: shell.StatusClasses{Count5xx: 1}},
		"599 is the last 5xx":                 {status: 599, want: shell.StatusClasses{Count5xx: 1}},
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

func TestRecorder_EmptyRouteFoldsToUnmatched(t *testing.T) {
	reg := shell.New(fixedNow)
	record(reg, "", time.Millisecond, 404)

	snap := reg.Snapshot()
	if snap.Routes["unmatched"].Count != 1 {
		t.Fatalf("unmatched count = %d, want 1", snap.Routes["unmatched"].Count)
	}
	if _, ok := snap.Routes[""]; ok {
		t.Fatal("an empty route got its own key")
	}
}

func TestNew_RefusesARecorderWithNoClock(t *testing.T) {
	err := background.Try("new recorder", func() { shell.New(nil) })

	var panicked *background.PanicError
	if !errors.As(err, &panicked) || panicked.Value != "requestmetrics: a recorder needs a clock" {
		t.Errorf("New(nil) gave %v, want a panic that names the missing clock", err)
	}
}

func TestRecorder_FoldsRoutesPastTheCapIntoOverflow(t *testing.T) {
	const maxRoutes, observed = 256, 1024
	reg := shell.New(fixedNow)
	for i := range observed {
		record(reg, "/r/"+strconv.Itoa(i), time.Millisecond, 200)
	}

	snap := reg.Snapshot()
	if got, want := len(snap.Routes), maxRoutes+2; got != want {
		t.Fatalf("distinct route keys = %d, want %d (the cap plus unmatched and overflow)", got, want)
	}
	if got := snap.Routes["overflow"].Count; got != observed-maxRoutes {
		t.Fatalf("overflow count = %d, want %d", got, observed-maxRoutes)
	}
}

func TestRecorder_RoutesSeenAtOnceDoNotPassTheCap(t *testing.T) {
	const rounds, goroutines = 50, 64
	most := 0
	for round := range rounds {
		reg := shell.New(fixedNow)
		for i := range 250 {
			record(reg, "/r/"+strconv.Itoa(i), time.Millisecond, 200)
		}
		start := make(chan struct{})
		wg := timingtest.NewGroup(t)
		for g := range goroutines {
			wg.Go(t.Context(), func() {
				<-start
				record(reg, "/new/"+strconv.Itoa(round)+"/"+strconv.Itoa(g), time.Millisecond, 200)
			})
		}
		close(start)
		wg.Wait()
		most = max(most, len(reg.Snapshot().Routes))
	}

	if most > 258 {
		t.Errorf("most route keys after %d routes arrived at once = %d, want at most 258: the 256 cap plus unmatched and overflow", goroutines, most)
	}
}

func TestRecorder_ARouteAdmittedBeforeTheCapKeepsItsKeyAfterIt(t *testing.T) {
	reg := shell.New(fixedNow)
	for i := range 300 {
		record(reg, "/r/"+strconv.Itoa(i), time.Millisecond, 200)
	}

	record(reg, "/r/0", time.Millisecond, 200)

	if got := reg.Snapshot().Routes["/r/0"].Count; got != 2 {
		t.Fatalf("a route admitted before the cap counted %d, want 2: it keeps its own key", got)
	}
}

func TestRecorder_ConcurrentObservationsLoseNoUpdate(t *testing.T) {
	reg := shell.New(fixedNow)
	const goroutines, perG = 32, 500
	statuses := [...]int{200, 404, 500}
	wg := timingtest.NewGroup(t)
	for g := range goroutines {
		wg.Go(t.Context(), func() {
			for i := range perG {
				record(reg, "/shared", time.Millisecond, statuses[i%len(statuses)])
				record(reg, "/g/"+strconv.Itoa(g), 2*time.Millisecond, 200)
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

func TestRecorder_RecordOnAKnownRouteAllocatesNothing(t *testing.T) {
	reg := shell.New(fixedNow)
	record(reg, "/v1/tracks/{trackId}", time.Millisecond, 200)

	allocs := testing.AllocsPerRun(1000, func() {
		record(reg, "/v1/tracks/{trackId}", 3*time.Millisecond, 200)
	})

	if allocs != 0 {
		t.Fatalf("Record hot path = %v allocs/op, want 0", allocs)
	}
}

func TestLedger_ConcurrentRecordsLoseNoCount(t *testing.T) {
	reg := shell.New(fixedNow)
	const goroutines, perG = 32, 200
	wg := timingtest.NewGroup(t)
	for range goroutines {
		wg.Go(t.Context(), func() {
			for range perG {
				recordSeen(reg, core.Seen{Method: "GET", Route: "/shared", Status: 500, CarriedToken: true})
			}
		})
	}
	wg.Wait()

	deltas := reg.Drain()

	for _, route := range []core.RowName{"GET /shared", "any authenticated"} {
		got := rowOf(deltas, route)
		if got.Count5xx != goroutines*perG || got.Reasons["status_500"] != goroutines*perG {
			t.Errorf("%s = %d 5xx and %d status_500, want %d of each", route, got.Count5xx, got.Reasons["status_500"], goroutines*perG)
		}
	}
}

func rowOf(deltas []core.OutcomeDelta, row core.RowName) core.OutcomeDelta {
	for _, d := range deltas {
		if d.Row == row {
			return d
		}
	}
	return core.OutcomeDelta{Row: row}
}

func BenchmarkRecorderRecord(b *testing.B) {
	reg := shell.New(fixedNow)
	record(reg, "/v1/tracks/{trackId}", time.Millisecond, 200)
	b.ReportAllocs()
	for b.Loop() {
		record(reg, "/v1/tracks/{trackId}", 3*time.Millisecond, 200)
	}
}
