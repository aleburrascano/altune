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
	latency *telemetry.Histogram
	classes *telemetry.Histogram
}

func newRouteHist() *routeHist {
	bounds := core.BucketBoundsMs()
	return &routeHist{latency: telemetry.NewHistogram(bounds[:]), classes: telemetry.NewHistogram(aBucketPerClass())}
}

func aBucketPerClass() []int64 {
	bounds := make([]int64, core.NumStatusClasses-1)
	for class := range bounds {
		bounds[class] = int64(class)
	}
	return bounds
}

func (h *routeHist) observe(req core.Request) {
	h.latency.Observe(req.LatencyMs())
	if class := req.Class(); class != core.NoClass {
		h.classes.Observe(int64(class))
	}
}

func readRoute(h *routeHist) RouteRequests {
	latency, classes := h.latency.Snapshot(), h.classes.Snapshot().Buckets
	return RouteRequests{
		Count:   latency.Count,
		SumMs:   latency.Sum,
		Buckets: bucketCounts(latency.Buckets),
		Status: StatusClasses{
			Count2xx: classes[core.Class2xx],
			Count4xx: classes[core.Class4xx],
			Count5xx: classes[core.Class5xx],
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

func NewRecorder(now clock.Func, alwaysShown ...core.Route) *Recorder {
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

func (rec *Recorder) Drain() core.Batch {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	return rec.ledger.Drain()
}

func (rec *Recorder) Restore(batch core.Batch) {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	rec.ledger.Restore(batch)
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
