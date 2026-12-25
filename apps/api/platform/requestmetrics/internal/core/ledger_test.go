package core_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"pgregory.net/rapid"
)

var flushAt = time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)

func fixedNow() time.Time { return flushAt }

type ledgerAt struct {
	ledger *core.Ledger
	now    func() time.Time
}

func newLedger(now func() time.Time) *ledgerAt {
	return &ledgerAt{ledger: core.NewLedger(), now: now}
}

func (l *ledgerAt) drainedDeltas() []core.OutcomeDelta {
	return l.ledger.Drain().Deltas()
}

func (l *ledgerAt) Drain() core.Batch {
	return l.ledger.Drain()
}

func (l *ledgerAt) Restore(failed core.Batch) {
	l.ledger.Restore(failed)
}

func recordSeen(l *ledgerAt, seen core.Seen) {
	l.ledger.Add(core.ParseRequest(seen), core.HourOf(l.now()))
}

func deltaOf(t *testing.T, deltas []core.OutcomeDelta, row core.RowName) core.OutcomeDelta {
	t.Helper()
	for _, d := range deltas {
		if d.Row == row {
			return d
		}
	}
	t.Fatalf("row %q missing from %+v", row, deltas)
	return core.OutcomeDelta{}
}

func TestLedger_DrainHandsOverEachCountOnceAndStartsAgainFromZero(t *testing.T) {
	ledger := newLedger(fixedNow)
	recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Duration: 3 * time.Millisecond, Status: 200})
	recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Duration: 700 * time.Millisecond, Status: 503})

	first := deltaOf(t, ledger.drainedDeltas(), "GET /r")
	second := ledger.drainedDeltas()

	if first.Count2xx != 1 || first.Count5xx != 1 || first.SumMs != 703 || first.Buckets["5"] != 1 || first.Buckets["1000"] != 1 || first.Reasons["status_503"] != 1 {
		t.Errorf("first drain = %+v, want one 2xx, one 5xx as status_503, 703 ms and the 5 and 1000 buckets", first)
	}
	if len(second) != 0 {
		t.Errorf("second drain = %+v, want nothing: a drained count must not be handed over twice", second)
	}
}

func recordedIn(ledger *ledgerAt, milliseconds ...int64) {
	for _, ms := range milliseconds {
		recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Duration: time.Duration(ms) * time.Millisecond, Status: 200})
	}
}

func TestLedger_DrainHandsOverTheLatencySumAndOnlyTheFilledBuckets(t *testing.T) {
	ledger := newLedger(fixedNow)
	recordedIn(ledger, 0, 1, 2, 5, 6, 5000, 5001)

	got := deltaOf(t, ledger.drainedDeltas(), "GET /r")

	if want := map[string]uint64{"1": 2, "5": 2, "10": 1, "5000": 1, "+Inf": 1}; got.SumMs != 10015 || !maps.Equal(got.Buckets, want) {
		t.Errorf("sum_ms and buckets of 0, 1, 2, 5, 6, 5000 and 5001 ms = %d and %v, want 10015 and %v: a request on a bound counts in that bound", got.SumMs, got.Buckets, want)
	}
}

func TestLedger_ANegativeDurationAddsZeroMillisecondsToTheSum(t *testing.T) {
	ledger := newLedger(fixedNow)
	recordedIn(ledger, -5, 3)

	got := deltaOf(t, ledger.drainedDeltas(), "GET /r")

	if want := map[string]uint64{"1": 1, "5": 1}; got.SumMs != 3 || !maps.Equal(got.Buckets, want) {
		t.Errorf("sum_ms and buckets of -5 and 3 ms = %d and %v, want 3 and %v: a negative duration counts as 0 ms", got.SumMs, got.Buckets, want)
	}
}

func TestLedger_RestoreKeepsTheLatencySumAndTheBuckets(t *testing.T) {
	ledger := newLedger(fixedNow)
	recordedIn(ledger, 3, 700)
	failed := ledger.Drain()
	recordedIn(ledger, 4)

	ledger.Restore(failed)

	got := deltaOf(t, ledger.drainedDeltas(), "GET /r")
	if want := map[string]uint64{"5": 2, "1000": 1}; got.SumMs != 707 || !maps.Equal(got.Buckets, want) {
		t.Errorf("sum_ms and buckets after a restore = %d and %v, want 707 and %v: the restored ones and the new one", got.SumMs, got.Buckets, want)
	}
}

func TestLedger_RestoreBringsADrainedCountBackBesideNewOnes(t *testing.T) {
	ledger := newLedger(fixedNow)
	recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 200})
	recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 401, RejectReason: "expired"})
	recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 503})
	failed := ledger.Drain()
	recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 200})
	recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 401, RejectReason: "expired"})

	ledger.Restore(failed)

	got := deltaOf(t, ledger.drainedDeltas(), "GET /r")
	if got.Count2xx != 2 || got.Count4xx != 2 || got.Count5xx != 1 {
		t.Errorf("2xx, 4xx, 5xx after restore = %d, %d, %d, want 2, 2, 1: the restored ones and the new ones", got.Count2xx, got.Count4xx, got.Count5xx)
	}
	if want := map[string]uint64{"expired": 2, "status_503": 1}; !maps.Equal(got.Reasons, want) {
		t.Errorf("reasons after restore = %v, want %v", got.Reasons, want)
	}
}

func TestLedger_ARestoredAuthenticatedRowKeepsItsOwnRowWhenEveryRouteRowIsTaken(t *testing.T) {
	ledger := newLedger(fixedNow)
	recordSeen(ledger, core.Seen{Method: "GET", Route: "/me", Status: 401, RejectReason: "expired", SignedIn: true})
	failed := ledger.Drain()
	const routeRows = 256
	for i := range routeRows {
		recordSeen(ledger, core.Seen{Method: "GET", Route: "/r/" + strconv.Itoa(i), Status: 200})
	}

	ledger.Restore(failed)

	got := deltaOf(t, ledger.drainedDeltas(), "any authenticated")
	if got.Count4xx != 1 || got.Reasons["expired"] != 1 {
		t.Errorf("the restored any authenticated row = %+v, want its one expired 401 in its own row, not in overflow", got)
	}
}

func totalOf(deltas []core.OutcomeDelta) uint64 {
	var total uint64
	for _, d := range deltas {
		total += d.Count2xx + d.Count4xx + d.Count5xx
	}
	return total
}

func TestLedger_ARestoredCountFoldsThroughTheRowCap(t *testing.T) {
	ledger := newLedger(fixedNow)
	for i := range 256 {
		recordSeen(ledger, core.Seen{Method: "GET", Route: "/r" + strconv.Itoa(i), Status: 200})
	}
	failed := ledger.Drain()
	recordSeen(ledger, core.Seen{Method: "GET", Route: "/new", Status: 200})

	ledger.Restore(failed)

	got := ledger.drainedDeltas()
	overflow := uint64(0)
	for _, d := range got {
		if d.Row == "overflow" {
			overflow = d.Count2xx
		}
	}
	if len(got) != 257 || overflow != 1 || totalOf(got) != 257 {
		t.Errorf("after a restore beside a new route: %d rows, %d in overflow, %d requests, want 257 rows: 256 own and overflow holding 1, with all 257 requests kept", len(got), overflow, totalOf(got))
	}
}

func TestLedger_ARestoreAtTheRowCapFoldsItsLastRowsInRowNameOrderIntoOverflow(t *testing.T) {
	const restored, recorded, keptNamed = 250, 10, 256 - 10
	ledger := newLedger(fixedNow)
	for i := range restored {
		recordSeen(ledger, core.Seen{Method: "GET", Route: fmt.Sprintf("/r%03d", i), Status: 200})
	}
	failed := ledger.Drain()
	for i := range recorded {
		recordSeen(ledger, core.Seen{Method: "GET", Route: "/new" + strconv.Itoa(i), Status: 200})
	}

	ledger.Restore(failed)

	named := map[core.RowName]bool{}
	var overflow uint64
	for _, d := range ledger.drainedDeltas() {
		if d.Row == "overflow" {
			overflow = d.Count2xx
			continue
		}
		named[d.Row] = true
	}
	var folded, stayed []core.RowName
	for i := range restored {
		row := core.RowName(fmt.Sprintf("GET /r%03d", i))
		if i < keptNamed && !named[row] {
			folded = append(folded, row)
		}
		if i >= keptNamed && named[row] {
			stayed = append(stayed, row)
		}
	}
	if len(folded) > 0 || len(stayed) > 0 || overflow != restored-keptNamed || len(named) != 256 {
		t.Errorf("a restore of GET /r000 to GET /r249 beside %d recorded rows folded %q, which must stay named, and kept %q named, which must fold; overflow holds %d and %d rows are named; want GET /r000 to GET /r%03d named, GET /r%03d to GET /r249 in overflow with %d, and 256 named rows",
			recorded, folded, stayed, overflow, len(named), keptNamed-1, keptNamed, restored-keptNamed)
	}
}

func TestLedger_ARestoredCountFoldsThroughTheReasonCaps(t *testing.T) {
	ledger := newLedger(fixedNow)
	for i := range 20 {
		recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 401, RejectReason: "old" + strconv.Itoa(i)})
	}
	failed := ledger.Drain()
	for i := range 20 {
		recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 401, RejectReason: "new" + strconv.Itoa(i)})
	}

	ledger.Restore(failed)

	got := deltaOf(t, ledger.drainedDeltas(), "GET /r").Reasons
	var all uint64
	for _, n := range got {
		all += n
	}
	if len(got) != 33 || got["other"] != 8 || all != 40 {
		t.Errorf("after a restore beside new reasons: %d reasons, %d under other, %d in all, want 32 named and 8 under other, all 40 kept", len(got), got["other"], all)
	}
}

func TestLedger_ARestoreAtAReasonCapFoldsItsLastReasonsInReasonNameOrderIntoOther(t *testing.T) {
	rejected := func(name string) core.Seen {
		return core.Seen{Method: "GET", Route: "/r", Status: 401, RejectReason: name}
	}
	byStatus := func(status int) core.Seen {
		return core.Seen{Method: "GET", Route: "/r", Status: status}
	}
	cases := map[string]struct {
		restored, recorded []core.Seen
		named, folded      []string
	}{
		"the 32 reasons cap": {
			restored: seenEach(20, func(i int) core.Seen { return rejected(fmt.Sprintf("old%02d", i)) }),
			recorded: seenEach(20, func(i int) core.Seen { return rejected(fmt.Sprintf("new%02d", i)) }),
			named:    namesEach(12, func(i int) string { return fmt.Sprintf("old%02d", i) }),
			folded:   namesEach(8, func(i int) string { return fmt.Sprintf("old%02d", 12+i) }),
		},
		"the 16 status reasons cap": {
			restored: seenEach(16, func(i int) core.Seen { return byStatus(400 + i) }),
			recorded: seenEach(10, func(i int) core.Seen { return byStatus(500 + i) }),
			named:    namesEach(6, func(i int) string { return fmt.Sprintf("status_%d", 400+i) }),
			folded:   namesEach(10, func(i int) string { return fmt.Sprintf("status_%d", 406+i) }),
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			ledger := newLedger(fixedNow)
			for _, seen := range c.restored {
				recordSeen(ledger, seen)
			}
			failed := ledger.Drain()
			for _, seen := range c.recorded {
				recordSeen(ledger, seen)
			}

			ledger.Restore(failed)

			got := deltaOf(t, ledger.drainedDeltas(), "GET /r").Reasons
			lost, kept := missedFold(got, c.named, c.folded)
			if len(lost) > 0 || len(kept) > 0 || got["other"] != uint64(len(c.folded)) {
				t.Errorf("the restore folded %q, which must stay named, and kept %q named, which must fold; other holds %d; want %s to %s named and %s to %s under other with %d",
					lost, kept, got["other"], c.named[0], c.named[len(c.named)-1], c.folded[0], c.folded[len(c.folded)-1], len(c.folded))
			}
		})
	}
}

func missedFold(reasons map[string]uint64, named, folded []string) (lost, kept []string) {
	for _, reason := range named {
		if reasons[reason] != 1 {
			lost = append(lost, reason)
		}
	}
	for _, reason := range folded {
		if _, ok := reasons[reason]; ok {
			kept = append(kept, reason)
		}
	}
	return lost, kept
}

func seenEach(n int, seen func(int) core.Seen) []core.Seen {
	out := make([]core.Seen, 0, n)
	for i := range n {
		out = append(out, seen(i))
	}
	return out
}

func namesEach(n int, name func(int) string) []string {
	out := make([]string, 0, n)
	for i := range n {
		out = append(out, name(i))
	}
	return out
}

func hourAfter(hours int) time.Time {
	return flushAt.Truncate(time.Hour).Add(time.Duration(hours) * time.Hour)
}

func heldHour(hours int) core.Hour {
	return core.HourOf(hourAfter(hours))
}

func hoursIn(deltas []core.OutcomeDelta) (int, core.Hour, core.Hour) {
	seen := map[core.Hour]bool{}
	for _, d := range deltas {
		seen[d.Hour] = true
	}
	if len(deltas) == 0 {
		return 0, core.Hour{}, core.Hour{}
	}
	hours := slices.SortedFunc(maps.Keys(seen), core.Hour.Compare)
	return len(seen), hours[0], hours[len(hours)-1]
}

func TestLedger_KeepsTheNewest38HoursAndOneDrainHandsOverAllItHolds(t *testing.T) {
	var now time.Time
	ledger := newLedger(func() time.Time { return now })
	for h := range 50 {
		now = hourAfter(h)
		for i := range 257 {
			recordSeen(ledger, core.Seen{Method: "GET", Route: "/r" + strconv.Itoa(i), Status: 200, SignedIn: i == 0})
		}
	}

	batch := ledger.Drain()
	rest := ledger.drainedDeltas()

	first := batch.Deltas()
	hours, oldest, newest := hoursIn(first)
	if len(first) != 9804 || hours != 38 || oldest != heldHour(12) || newest != heldHour(49) || len(rest) != 0 {
		t.Errorf("a drain after 50 full hours = %d rows of %d hours, %s to %s, and %d rows left; want 9804 rows (38 hours of 258) from %s to %s, and none left",
			len(first), hours, oldest, newest, len(rest), heldHour(12), heldHour(49))
	}
	want := core.Dropped{Rows: 12 * 258, First: heldHour(0), Last: heldHour(11)}
	if got := batch.Dropped(); got != want {
		t.Errorf("dropped = %d rows of %s to %s, want %d rows of %s to %s: the 12 oldest hours", got.Rows, got.First, got.Last, want.Rows, want.First, want.Last)
	}
}

func TestLedger_ARestoredHourOlderThanAll38HeldIsDroppedAndTheDropSpansEveryHourItLost(t *testing.T) {
	var now time.Time
	ledger := newLedger(func() time.Time { return now })
	now = hourAfter(2)
	recordSeen(ledger, core.Seen{Method: "GET", Route: "/old", Status: 200})
	old := ledger.Drain()
	for h := 10; h <= 48; h++ {
		now = hourAfter(h)
		recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 200})
	}

	ledger.Restore(old)
	batch := ledger.Drain()

	hours, oldest, newest := hoursIn(batch.Deltas())
	if hours != 38 || oldest != heldHour(11) || newest != heldHour(48) {
		t.Errorf("the ledger holds %d hours, %s to %s, want 38: %s to %s, the restored older hour not among them", hours, oldest, newest, heldHour(11), heldHour(48))
	}
	want := core.Dropped{Rows: 2, First: heldHour(2), Last: heldHour(10)}
	if got := batch.Dropped(); got != want {
		t.Errorf("dropped = %d rows of %s to %s, want %d rows of %s to %s: hour 10 pushed out, then the restored hour 2", got.Rows, got.First, got.Last, want.Rows, want.First, want.Last)
	}
}

func TestLedger_ARequestInAnHourOlderThanAll38HeldIsDroppedWithEveryRowItWouldFill(t *testing.T) {
	var now time.Time
	ledger := newLedger(func() time.Time { return now })
	for h := 10; h < 48; h++ {
		now = hourAfter(h)
		recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 200})
	}

	now = hourAfter(2)
	recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 200, SignedIn: true})
	batch := ledger.Drain()

	hours, oldest, _ := hoursIn(batch.Deltas())
	want := core.Dropped{Rows: 2, First: heldHour(2), Last: heldHour(2)}
	if got := batch.Dropped(); got != want || hours != 38 || oldest != heldHour(10) {
		t.Errorf("a signed-in request at an hour before all 38 held left %d hours from %s and dropped %d rows of %s to %s; want 38 from %s, and %d rows of %s: its route row and the authenticated row",
			hours, oldest, got.Rows, got.First, got.Last, heldHour(10), want.Rows, want.First)
	}
}

func TestLedger_ADroppedRowIsCountedOnceHoweverManyRequestsItLost(t *testing.T) {
	cases := map[string]struct {
		firstHeld int
		late      []string
		want      int
	}{
		"three requests to one row of an hour older than all held drop one row": {firstHeld: 3, late: []string{"/r", "/r", "/r"}, want: 1},
		"requests to two rows of an hour older than all held drop two rows":     {firstHeld: 3, late: []string{"/a", "/b", "/a"}, want: 2},
		"a request to a row of an hour the ledger already let go drops no new row": {
			firstHeld: 2, late: []string{"/r"}, want: 1,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var now time.Time
			ledger := newLedger(func() time.Time { return now })
			for h := c.firstHeld; h < 41; h++ {
				now = hourAfter(h)
				recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 200})
			}

			now = hourAfter(2)
			for _, route := range c.late {
				recordSeen(ledger, core.Seen{Method: "GET", Route: route, Status: 200})
			}

			if got := ledger.Drain().Dropped().Rows; got != c.want {
				t.Errorf("late requests to %q at an hour before all held dropped %d rows, want %d: a row is dropped once, whatever number of its requests came late", c.late, got, c.want)
			}
		})
	}
}

func TestLedger_ARowDroppedBeforeADrainIsToldAgainWhenALateRequestLosesItAfter(t *testing.T) {
	var now time.Time
	ledger := newLedger(func() time.Time { return now })
	for h := 3; h < 41; h++ {
		now = hourAfter(h)
		recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 200})
	}
	var dropped []int
	for range 2 {
		now = hourAfter(2)
		recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 200})
		batch := ledger.Drain()
		dropped = append(dropped, batch.Dropped().Rows)
		ledger.Restore(batch)
	}

	if !slices.Equal(dropped, []int{1, 1}) {
		t.Errorf("rows dropped by a late request before and after a drain = %v, want [1 1]: each drain tells what was lost since the one before", dropped)
	}
}

func TestLedger_ARouteThatHasItsRowKeepsItOnceAll256RouteRowsAreTaken(t *testing.T) {
	ledger := newLedger(fixedNow)
	for i := range 256 {
		recordSeen(ledger, core.Seen{Method: "GET", Route: fmt.Sprintf("/r%d", i), Status: 200})
	}

	recordSeen(ledger, core.Seen{Method: "GET", Route: "/r0", Status: 200})
	deltas := ledger.drainedDeltas()

	if got := deltaOf(t, deltas, "GET /r0").Count2xx; got != 2 || len(deltas) != 256 {
		t.Errorf("a second request to a route holding a row of the 256 counted %d on it in %d rows; want 2 in 256, no overflow row", got, len(deltas))
	}
}

func signedInTo(i int) core.Seen {
	return core.Seen{Method: "GET", Route: fmt.Sprintf("/late%d", i), Status: 200, SignedIn: true}
}

func TestLedger_ALateRequestFoldsIntoTheRowsItsDroppedHourHeld(t *testing.T) {
	longRoute := func(i int) string { return "/" + strings.Repeat("a", core.MaxRowNameChars) + strconv.Itoa(i) }
	cases := map[string]struct {
		heldRoutes int
		late       []core.Seen
		want       int
	}{
		"a late request to a route the hour had folded into overflow drops no new row": {
			heldRoutes: 257,
			late:       []core.Seen{{Method: "GET", Route: "/r256", Status: 200}},
			want:       257,
		},
		"late names past the row name's characters drop one overflow row": {
			heldRoutes: 1,
			late:       []core.Seen{{Method: "GET", Route: longRoute(1), Status: 200}, {Method: "GET", Route: longRoute(2), Status: 200}},
			want:       2,
		},
		"late requests to more routes than an hour holds drop at most the 258 rows it could hold": {
			heldRoutes: 0,
			late:       seenEach(300, signedInTo),
			want:       258,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var now time.Time
			ledger := newLedger(func() time.Time { return now })
			now = hourAfter(2)
			for i := range c.heldRoutes {
				recordSeen(ledger, core.Seen{Method: "GET", Route: fmt.Sprintf("/r%d", i), Status: 200})
			}
			for h := 3; h < 41; h++ {
				now = hourAfter(h)
				recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 200})
			}

			now = hourAfter(2)
			for _, seen := range c.late {
				recordSeen(ledger, seen)
			}

			if got := ledger.Drain().Dropped(); got.Rows != c.want || got.First != heldHour(2) || got.Last != heldHour(2) {
				t.Errorf("an hour dropped holding %d routes, then %d late requests to it, dropped %d rows of %s to %s; want %d rows of %s: a late row folds as the hour would have folded it",
					c.heldRoutes, len(c.late), got.Rows, got.First, got.Last, c.want, heldHour(2))
			}
		})
	}
}

func TestLedger_ARequestWithNoTokenInAnHourOlderThanAll38HeldIsDroppedAsItsOneRow(t *testing.T) {
	var now time.Time
	ledger := newLedger(func() time.Time { return now })
	for h := 10; h < 48; h++ {
		now = hourAfter(h)
		recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 200})
	}

	now = hourAfter(2)
	recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 200})
	batch := ledger.Drain()

	want := core.Dropped{Rows: 1, First: heldHour(2), Last: heldHour(2)}
	if got := batch.Dropped(); got != want {
		t.Errorf("a request with no token at an hour before all 38 held dropped %d rows of %s to %s; want %d row of %s: its route row only, no authenticated row",
			got.Rows, got.First, got.Last, want.Rows, want.First)
	}
}

func TestLedger_ARestoreThroughALongOutageKeepsTheNewest38HoursAndSaysWhatItDropped(t *testing.T) {
	var now time.Time
	ledger := newLedger(func() time.Time { return now })
	var dropped []core.Dropped
	for h := range 40 {
		now = hourAfter(h)
		recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: 200})
		failed := ledger.Drain()
		if d := failed.Dropped(); d.Rows > 0 {
			dropped = append(dropped, d)
		}
		ledger.Restore(failed)
	}

	hours, oldest, newest := hoursIn(ledger.drainedDeltas())

	if hours != 38 || oldest != heldHour(2) || newest != heldHour(39) {
		t.Errorf("after 40 failed flushes the ledger holds %d hours, %s to %s, want 38: %s to %s", hours, oldest, newest, heldHour(2), heldHour(39))
	}
	want := []core.Dropped{{Rows: 1, First: heldHour(0), Last: heldHour(0)}, {Rows: 1, First: heldHour(1), Last: heldHour(1)}}
	if !slices.Equal(dropped, want) {
		t.Errorf("drops told by the flushes = %+v, want %+v: each oldest hour once, at the flush after it went", dropped, want)
	}
}

func TestLedger_TheAuthenticatedRowTakesNoneOfThe256RouteRows(t *testing.T) {
	cases := map[string]struct {
		authenticatedFrom int
	}{
		"every request carries a token":           {authenticatedFrom: 0},
		"the first token comes after 256 routes":  {authenticatedFrom: 256},
		"the first token comes on the last route": {authenticatedFrom: 299},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			ledger := newLedger(fixedNow)
			for i := range 300 {
				recordSeen(ledger, core.Seen{Method: "GET", Route: "/r" + strconv.Itoa(i), Status: 200, SignedIn: i >= c.authenticatedFrom})
			}

			deltas := ledger.drainedDeltas()

			own, overflow := routeRowsAndOverflow(t, deltas)
			authenticated := deltaOf(t, deltas, "any authenticated").Count2xx
			if own != 256 || overflow != 44 || authenticated != uint64(300-c.authenticatedFrom) {
				t.Errorf("300 routes, tokens from route %d = %d own rows, %d in overflow, %d in any authenticated, want 256, 44 and %d",
					c.authenticatedFrom, own, overflow, authenticated, 300-c.authenticatedFrom)
			}
		})
	}
}

func TestLedger_TheAuthenticatedRowAndAnExpiredReasonSurviveABusyMinute(t *testing.T) {
	ledger := newLedger(fixedNow)
	for i := range 300 {
		recordSeen(ledger, core.Seen{Method: "GET", Route: "/r" + strconv.Itoa(i), Status: 404 + i%90, SignedIn: true})
	}
	recordSeen(ledger, core.Seen{Method: "GET", Route: "/me", Status: 401, RejectReason: "expired", SignedIn: true})

	got := deltaOf(t, ledger.drainedDeltas(), "any authenticated")

	if got.Reasons["expired"] != 1 {
		t.Errorf("authenticated reasons = %v, want expired counted once, never folded into other", got.Reasons)
	}
	if got.Count4xx != 301 {
		t.Errorf("authenticated 4xx = %d, want all 301", got.Count4xx)
	}
}

func rowNames(deltas []core.OutcomeDelta) []string {
	names := make([]string, 0, len(deltas))
	for _, d := range deltas {
		names = append(names, string(d.Row))
	}
	slices.Sort(names)
	return names
}

func TestLedger_MadeUpMethodsDoNotPushARealRouteIntoOverflow(t *testing.T) {
	ledger := newLedger(fixedNow)
	for i := range 300 {
		recordSeen(ledger, core.Seen{Method: "M" + strconv.Itoa(i), Route: "/r", Status: 200})
	}
	recordSeen(ledger, core.Seen{Method: "POST", Route: "/auth/v1/token", Status: 200})

	got := rowNames(ledger.drainedDeltas())

	if want := []string{"POST /auth/v1/token", "_OTHER /r"}; !slices.Equal(got, want) {
		t.Errorf("rows after 300 made-up methods = %d rows, first %q, want %q", len(got), got[:min(len(got), 2)], want)
	}
}

func TestLedger_ARowNameTooLongForTheRouteColumnFoldsIntoOverflow(t *testing.T) {
	cases := map[string]struct {
		letter      string
		routeLength int
		want        string
	}{
		"a name of 200 characters keeps its row":                  {letter: "a", routeLength: 196, want: "GET /" + strings.Repeat("a", 195)},
		"a name of 201 characters is overflow":                    {letter: "a", routeLength: 197, want: "overflow"},
		"a name of 200 two-byte characters keeps its row":         {letter: "é", routeLength: 196, want: "GET /" + strings.Repeat("é", 195)},
		"a name of 201 two-byte characters is overflow":           {letter: "é", routeLength: 197, want: "overflow"},
		"a name of 200 characters in four bytes each keeps a row": {letter: "𝄞", routeLength: 196, want: "GET /" + strings.Repeat("𝄞", 195)},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			ledger := newLedger(fixedNow)
			recordSeen(ledger, core.Seen{Method: "GET", Route: "/" + strings.Repeat(c.letter, c.routeLength-1), Status: 200})

			got := rowNames(ledger.drainedDeltas())

			if !slices.Equal(got, []string{c.want}) || utf8.RuneCountInString(got[0]) > 200 {
				t.Errorf("rows of a %d-character route = %d rows, the first %d characters long, want only %.30q", c.routeLength, len(got), utf8.RuneCountInString(got[0]), c.want)
			}
		})
	}
}

func routeRowsAndOverflow(t *testing.T, deltas []core.OutcomeDelta) (int, uint64) {
	t.Helper()
	names := map[string]bool{}
	for _, d := range deltas {
		names[string(d.Row)] = true
	}
	own := 0
	for i := range 256 {
		if names["GET /r"+strconv.Itoa(i)] {
			own++
		}
	}
	if !names["overflow"] {
		return own, 0
	}
	return own, deltaOf(t, deltas, "overflow").Count2xx
}

func TestLedger_TheRouteCapKeeps256RowsAndFoldsTheRestIntoOverflow(t *testing.T) {
	cases := map[string]struct {
		routes       int
		wantRows     int
		wantOverflow uint64
	}{
		"route 256 keeps its own row": {routes: 256, wantRows: 256, wantOverflow: 0},
		"route 257 goes to overflow":  {routes: 257, wantRows: 257, wantOverflow: 1},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			ledger := newLedger(fixedNow)
			for i := range c.routes {
				recordSeen(ledger, core.Seen{Method: "GET", Route: "/r" + strconv.Itoa(i), Status: 200})
			}

			deltas := ledger.drainedDeltas()

			ownRows, overflow := routeRowsAndOverflow(t, deltas)
			if ownRows != 256 || len(deltas) != c.wantRows || overflow != c.wantOverflow {
				t.Errorf("%d routes gave %d rows, %d of them the first 256 routes, with %d in overflow, want %d rows: 256 own and %d in overflow", c.routes, len(deltas), ownRows, overflow, c.wantRows, c.wantOverflow)
			}
		})
	}
}

func reasonsAfter(t *testing.T, requests []core.Seen) map[string]uint64 {
	t.Helper()
	ledger := newLedger(fixedNow)
	for _, req := range requests {
		recordSeen(ledger, req)
	}
	return deltaOf(t, ledger.drainedDeltas(), "GET /one").Reasons
}

func distinctStatuses(n int) []core.Seen {
	requests := make([]core.Seen, n)
	for i := range n {
		requests[i] = core.Seen{Method: "GET", Route: "/one", Status: 400 + i}
	}
	return requests
}

func distinctReasons(n int) []core.Seen {
	requests := make([]core.Seen, n)
	for i := range n {
		requests[i] = core.Seen{Method: "GET", Route: "/one", Status: 401, RejectReason: "reason" + strconv.Itoa(i)}
	}
	return requests
}

func TestLedger_The16CapCountsStatusReasonsOnlyAndThe32CapCountsEveryReason(t *testing.T) {
	cases := map[string]struct {
		requests  []core.Seen
		wantNamed int
		wantOther uint64
	}{
		"16 named reasons then a status keep all 17 named": {
			requests: slices.Concat(distinctReasons(16), distinctStatuses(1)), wantNamed: 17, wantOther: 0,
		},
		"16 statuses and 16 named reasons keep all 32 named": {
			requests: slices.Concat(distinctStatuses(16), distinctReasons(16)), wantNamed: 32, wantOther: 0,
		},
		"17 statuses then 16 named reasons keep 32 named and fold one status": {
			requests: slices.Concat(distinctStatuses(17), distinctReasons(16)), wantNamed: 32, wantOther: 1,
		},
		"the 33rd reason of any kind goes to other": {
			requests: slices.Concat(distinctStatuses(16), distinctReasons(17)), wantNamed: 32, wantOther: 1,
		},
		"a status past 32 reasons in all goes to other": {
			requests: slices.Concat(distinctReasons(20), distinctStatuses(13)), wantNamed: 32, wantOther: 1,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := reasonsAfter(t, c.requests)

			named := len(got)
			if _, ok := got["other"]; ok {
				named--
			}
			if named != c.wantNamed || got["other"] != c.wantOther {
				t.Errorf("reasons hold %d named and %d under other, want %d named and %d under other: %v", named, got["other"], c.wantNamed, c.wantOther, got)
			}
		})
	}
}

func TestLedger_ARouteNamesAt16StatusReasonsAndFoldsTheRestIntoOther(t *testing.T) {
	cases := map[string]struct {
		statuses  int
		wantOther uint64
	}{
		"the 16th status reason keeps its name": {statuses: 16, wantOther: 0},
		"the 17th status reason goes to other":  {statuses: 17, wantOther: 1},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := reasonsAfter(t, distinctStatuses(c.statuses))

			for i := range 16 {
				if got["status_"+strconv.Itoa(400+i)] != 1 {
					t.Fatalf("reasons = %v, want status_%d named once", got, 400+i)
				}
			}
			if got["other"] != c.wantOther || len(got) != 16+int(c.wantOther) {
				t.Errorf("%d statuses gave reasons %v, want 16 named and %d under other", c.statuses, got, c.wantOther)
			}
		})
	}
}

func TestLedger_ARouteNamesAt32ReasonsInAllAndFoldsTheRestIntoOther(t *testing.T) {
	cases := map[string]struct {
		reasons   int
		wantOther uint64
	}{
		"the 32nd reason keeps its name": {reasons: 32, wantOther: 0},
		"the 33rd reason goes to other":  {reasons: 33, wantOther: 1},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := reasonsAfter(t, distinctReasons(c.reasons))

			for i := range 32 {
				if got["reason"+strconv.Itoa(i)] != 1 {
					t.Fatalf("reasons = %v, want reason%d named once", got, i)
				}
			}
			if got["other"] != c.wantOther || len(got) != 32+int(c.wantOther) {
				t.Errorf("%d reasons gave %v, want 32 named and %d under other", c.reasons, got, c.wantOther)
			}
		})
	}
}

type tally struct {
	classes [3]uint64
	failed  uint64
}

const (
	in2xx = iota
	in4xx
	in5xx
	inNoClass
)

type drawnStatus struct {
	status int
	class  int
	failed bool
}

func (s *tally) add(st drawnStatus) {
	if st.class != inNoClass {
		s.classes[st.class]++
	}
	if st.failed {
		s.failed++
	}
}

func (s *tally) addRow(d core.OutcomeDelta) {
	s.classes[0] += d.Count2xx
	s.classes[1] += d.Count4xx
	s.classes[2] += d.Count5xx
	for _, n := range d.Reasons {
		s.failed += n
	}
}

var drawnStatuses = []drawnStatus{
	{status: 0, class: inNoClass},
	{status: 200, class: in2xx},
	{status: 204, class: in2xx},
	{status: 301, class: inNoClass},
	{status: 399, class: inNoClass},
	{status: 400, class: in4xx, failed: true},
	{status: 401, class: in4xx, failed: true},
	{status: 404, class: in4xx, failed: true},
	{status: 429, class: in4xx, failed: true},
	{status: 499, class: in4xx, failed: true},
	{status: 500, class: in5xx, failed: true},
	{status: 503, class: in5xx, failed: true},
	{status: 599, class: in5xx, failed: true},
	{status: 600, class: inNoClass},
}

func drawRequest(r *rapid.T) (core.Seen, drawnStatus) {
	st := rapid.SampledFrom(drawnStatuses).Draw(r, "status")
	req := core.Seen{
		Method:   rapid.SampledFrom([]string{"GET", "POST"}).Draw(r, "method"),
		Route:    "/r" + strconv.Itoa(rapid.IntRange(0, 300).Draw(r, "route")),
		Status:   st.status,
		SignedIn: rapid.Bool().Draw(r, "authenticated"),
	}
	if reason := rapid.IntRange(-20, 50).Draw(r, "reason"); reason >= 0 {
		req.RejectReason = "reason" + strconv.Itoa(reason)
	}
	return req, st
}

func tallyRows(r *rapid.T, deltas []core.OutcomeDelta) (routes, authenticated tally) {
	if len(deltas) > 256+2 {
		r.Fatalf("%d rows, want at most 256 routes, overflow and the authenticated row", len(deltas))
	}
	for _, d := range deltas {
		if len(d.Reasons) > 33 {
			r.Fatalf("row %s holds %d reasons, want at most 32 named and other", d.Row, len(d.Reasons))
		}
		if d.Row == "any authenticated" {
			authenticated.addRow(d)
			continue
		}
		routes.addRow(d)
	}
	return routes, authenticated
}

func TestLedger_FoldingIntoOverflowAndOtherLosesNoCount(t *testing.T) {
	rapid.Check(t, func(r *rapid.T) {
		ledger := newLedger(fixedNow)
		var wantRoutes, wantAuthenticated tally
		for range rapid.IntRange(0, 700).Draw(r, "requests") {
			req, st := drawRequest(r)
			recordSeen(ledger, req)
			wantRoutes.add(st)
			if req.SignedIn {
				wantAuthenticated.add(st)
			}
		}

		gotRoutes, gotAuthenticated := tallyRows(r, ledger.drainedDeltas())

		if gotRoutes != wantRoutes || gotAuthenticated != wantAuthenticated {
			r.Fatalf("rows hold %+v and the authenticated row %+v, want every recorded count: %+v and %+v", gotRoutes, gotAuthenticated, wantRoutes, wantAuthenticated)
		}
	})
}

type hourTallies struct {
	routes, authenticated map[time.Time]tally
}

func recordThroughFailedFlushes(r *rapid.T) (*ledgerAt, hourTallies) {
	var now time.Time
	ledger := newLedger(func() time.Time { return now })
	want := hourTallies{routes: map[time.Time]tally{}, authenticated: map[time.Time]tally{}}
	for range rapid.IntRange(0, 400).Draw(r, "requests") {
		now = hourAfter(rapid.IntRange(0, 2).Draw(r, "hour"))
		req, st := drawRequest(r)
		recordSeen(ledger, req)
		routes, authenticated := want.routes[now], want.authenticated[now]
		routes.add(st)
		if req.SignedIn {
			authenticated.add(st)
		}
		want.routes[now], want.authenticated[now] = routes, authenticated
		if rapid.IntRange(0, 50).Draw(r, "flush fails") == 0 {
			ledger.Restore(ledger.Drain())
		}
	}
	return ledger, want
}

func TestLedger_FailedFlushesGiveBackEveryCountInTheHourItWasRecordedIn(t *testing.T) {
	rapid.Check(t, func(r *rapid.T) {
		ledger, wants := recordThroughFailedFlushes(r)
		wantRoutes, wantAuthenticated := wants.routes, wants.authenticated

		byHour := map[time.Time][]core.OutcomeDelta{}
		for _, d := range ledger.drainedDeltas() {
			byHour[d.Hour.Start()] = append(byHour[d.Hour.Start()], d)
		}

		for hour, want := range wantRoutes {
			gotRoutes, gotAuthenticated := tallyRows(r, byHour[hour])
			if gotRoutes != want || gotAuthenticated != wantAuthenticated[hour] {
				r.Fatalf("hour %s holds %+v and the authenticated row %+v after failed flushes, want what was recorded in it: %+v and %+v",
					hour, gotRoutes, gotAuthenticated, want, wantAuthenticated[hour])
			}
		}
		if len(byHour) > len(wantRoutes) {
			r.Fatalf("a drain holds %d hours, want only the %d recorded in", len(byHour), len(wantRoutes))
		}
	})
}
