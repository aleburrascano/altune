package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"maps"
	"sync"
	"sync/atomic"
)

type routeHist struct {
	latency     *telemetry.Histogram
	statusClass [core.NumStatusClasses]telemetry.Counter
}

func newRouteHist() *routeHist {
	bounds := core.BucketBoundsMs()
	return &routeHist{latency: telemetry.NewHistogram(bounds[:])}
}

func (h *routeHist) observe(req core.Request) {
	h.latency.Observe(req.LatencyMs())
	if class := req.Class(); class != core.NoClass {
		h.statusClass[class].Add(1)
	}
}

func classCount(c *telemetry.Counter) uint64 {
	return uint64(max(c.Value(), 0))
}

func readRoute(h *routeHist) RouteRequests {
	latency := h.latency.Snapshot()
	buckets := make([]BucketCount, len(latency.Buckets))
	for i, count := range latency.Buckets {
		buckets[i] = BucketCount{LeMs: core.BucketLabel(i), Count: count}
	}
	return RouteRequests{
		Count:   latency.Count,
		SumMs:   latency.Sum,
		Buckets: buckets,
		Status: StatusClasses{
			Count2xx: classCount(&h.statusClass[core.Class2xx]),
			Count4xx: classCount(&h.statusClass[core.Class4xx]),
			Count5xx: classCount(&h.statusClass[core.Class5xx]),
		},
	}
}

type liveRoutes map[core.Route]*routeHist

type Recorder struct {
	routes      atomic.Pointer[liveRoutes]
	fixedRoutes int
	mu          sync.Mutex
	ledger      *core.Ledger
	now         clock.Func
}

func New(now clock.Func, alwaysShown ...core.Route) *Recorder {
	if now == nil {
		panic("requestmetrics: a recorder needs a clock")
	}
	routes := liveRoutes{core.OverflowRoute: newRouteHist()}
	for _, route := range alwaysShown {
		routes[route] = newRouteHist()
	}
	rec := &Recorder{fixedRoutes: len(routes), ledger: core.NewLedger(), now: now}
	rec.routes.Store(&routes)
	return rec
}

func (rec *Recorder) Record(req core.Request) {
	rec.hist(req.Route()).observe(req)
	hour := core.HourOf(rec.now())
	rec.mu.Lock()
	defer rec.mu.Unlock()
	rec.ledger.Add(req, hour)
}

func (rec *Recorder) Drain() []core.OutcomeDelta {
	rec.mu.Lock()
	batch := rec.ledger.Take()
	rec.mu.Unlock()
	return batch.Deltas()
}

func (rec *Recorder) Restore(deltas []core.OutcomeDelta) {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	rec.ledger.Restore(deltas)
}

func (rec *Recorder) hist(route core.Route) *routeHist {
	if h, ok := (*rec.routes.Load())[route]; ok {
		return h
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	return rec.admit(route)
}

func (rec *Recorder) admit(route core.Route) *routeHist {
	routes := *rec.routes.Load()
	if h, ok := routes[route]; ok {
		return h
	}
	if !core.AdmitsAnotherRoute(len(routes) - rec.fixedRoutes) {
		return routes[core.OverflowRoute]
	}
	next := make(liveRoutes, len(routes)+1)
	maps.Copy(next, routes)
	h := newRouteHist()
	next[route] = h
	rec.routes.Store(&next)
	return h
}

func (rec *Recorder) Snapshot() Snapshot {
	live := *rec.routes.Load()
	routes := make(map[string]RouteRequests, len(live))
	for route, h := range live {
		routes[string(route)] = readRoute(h)
	}
	return Snapshot{Routes: routes}
}
