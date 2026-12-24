package shell_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/shell"
	"altune/api/shared/timingtest"
	"maps"
	"strconv"
	"testing"

	"pgregory.net/rapid"
)

func TestLedger_TheReasonAFailureIsCountedUnder(t *testing.T) {
	cases := map[string]struct {
		status int
		reason string
		want   map[string]uint64
	}{
		"a reject reason names the failure":       {status: 401, reason: "expired", want: map[string]uint64{"expired": 1}},
		"a success has no reason":                 {status: 200, want: map[string]uint64{}},
		"399 with no reject reason has no reason": {status: 399, want: map[string]uint64{}},
		"400 with no reject reason is status_400": {status: 400, want: map[string]uint64{"status_400": 1}},
		"a 5xx with no reject reason is its code": {status: 503, want: map[string]uint64{"status_503": 1}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			reg := shell.New()
			reg.Record(shell.Request{Method: "GET", Route: "/r", Status: c.status, RejectReason: c.reason})

			got := deltaOf(t, reg.Drain(), "GET /r").Reasons

			if !maps.Equal(got, c.want) {
				t.Errorf("reasons of status %d with reason %q = %v, want %v", c.status, c.reason, got, c.want)
			}
		})
	}
}

func routeRowsAndOverflow(t *testing.T, deltas []core.OutcomeDelta) (int, uint64) {
	t.Helper()
	names := map[string]bool{}
	for _, d := range deltas {
		names[d.Route] = true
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
			reg := shell.New()
			for i := range c.routes {
				reg.Record(shell.Request{Method: "GET", Route: "/r" + strconv.Itoa(i), Status: 200})
			}

			deltas := reg.Drain()

			ownRows, overflow := routeRowsAndOverflow(t, deltas)
			if ownRows != 256 || len(deltas) != c.wantRows || overflow != c.wantOverflow {
				t.Errorf("%d routes gave %d rows, %d of them the first 256 routes, with %d in overflow, want %d rows: 256 own and %d in overflow", c.routes, len(deltas), ownRows, overflow, c.wantRows, c.wantOverflow)
			}
		})
	}
}

func reasonsAfter(t *testing.T, requests []shell.Request) map[string]uint64 {
	t.Helper()
	reg := shell.New()
	for _, req := range requests {
		reg.Record(req)
	}
	return deltaOf(t, reg.Drain(), "GET /one").Reasons
}

func distinctStatuses(n int) []shell.Request {
	requests := make([]shell.Request, n)
	for i := range n {
		requests[i] = shell.Request{Method: "GET", Route: "/one", Status: 400 + i}
	}
	return requests
}

func distinctReasons(n int) []shell.Request {
	requests := make([]shell.Request, n)
	for i := range n {
		requests[i] = shell.Request{Method: "GET", Route: "/one", Status: 401, RejectReason: "reason" + strconv.Itoa(i)}
	}
	return requests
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

func (s *tally) add(req shell.Request) {
	switch req.Status / 100 {
	case 2:
		s.classes[0]++
	case 4:
		s.classes[1]++
	case 5:
		s.classes[2]++
	}
	if req.RejectReason != "" || req.Status >= 400 {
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

var drawnStatuses = []int{0, 200, 204, 301, 399, 400, 401, 404, 429, 499, 500, 503, 599, 600}

func drawRequest(r *rapid.T) shell.Request {
	req := shell.Request{
		Method:        rapid.SampledFrom([]string{"GET", "POST"}).Draw(r, "method"),
		Route:         "/r" + strconv.Itoa(rapid.IntRange(0, 300).Draw(r, "route")),
		Status:        rapid.SampledFrom(drawnStatuses).Draw(r, "status"),
		Authenticated: rapid.Bool().Draw(r, "authenticated"),
	}
	if reason := rapid.IntRange(-20, 50).Draw(r, "reason"); reason >= 0 {
		req.RejectReason = "reason" + strconv.Itoa(reason)
	}
	return req
}

func tallyRows(r *rapid.T, deltas []core.OutcomeDelta) (routes, authenticated tally) {
	if len(deltas) > 256+2 {
		r.Fatalf("%d rows, want at most 256 routes, overflow and the authenticated row", len(deltas))
	}
	for _, d := range deltas {
		if len(d.Reasons) > 33 {
			r.Fatalf("row %s holds %d reasons, want at most 32 named and other", d.Route, len(d.Reasons))
		}
		if d.Route == shell.AuthenticatedRoute {
			authenticated.addRow(d)
			continue
		}
		routes.addRow(d)
	}
	return routes, authenticated
}

func TestLedger_FoldingIntoOverflowAndOtherLosesNoCount(t *testing.T) {
	rapid.Check(t, func(r *rapid.T) {
		reg := shell.New()
		var wantRoutes, wantAuthenticated tally
		for range rapid.IntRange(0, 700).Draw(r, "requests") {
			req := drawRequest(r)
			reg.Record(req)
			wantRoutes.add(req)
			if req.Authenticated {
				wantAuthenticated.add(req)
			}
		}

		gotRoutes, gotAuthenticated := tallyRows(r, reg.Drain())

		if gotRoutes != wantRoutes || gotAuthenticated != wantAuthenticated {
			r.Fatalf("rows hold %+v and the authenticated row %+v, want every recorded count: %+v and %+v", gotRoutes, gotAuthenticated, wantRoutes, wantAuthenticated)
		}
	})
}

func TestLedger_ConcurrentRecordsLoseNoCount(t *testing.T) {
	reg := shell.New()
	const goroutines, perG = 32, 200
	wg := timingtest.NewGroup(t)
	for range goroutines {
		wg.Go(t.Context(), func() {
			for range perG {
				reg.Record(shell.Request{Method: "GET", Route: "/shared", Status: 500, Authenticated: true})
			}
		})
	}
	wg.Wait()

	deltas := reg.Drain()

	for _, route := range []string{"GET /shared", shell.AuthenticatedRoute} {
		if got := deltaOf(t, deltas, route); got.Count5xx != goroutines*perG || got.Reasons["status_500"] != goroutines*perG {
			t.Errorf("%s = %d 5xx and %d status_500, want %d of each", route, got.Count5xx, got.Reasons["status_500"], goroutines*perG)
		}
	}
}
