package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"sync"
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

type Recorder struct {
	routes         sync.Map
	mu             sync.Mutex
	admittedRoutes int
	ledger         *core.Ledger
	now            clock.Func
}

func New(now clock.Func, alwaysShown ...core.Route) *Recorder {
	if now == nil {
		panic("requestmetrics: a recorder needs a clock")
	}
	rec := &Recorder{ledger: core.NewLedger(), now: now}
	rec.routes.Store(core.OverflowRoute, newRouteHist())
	for _, route := range alwaysShown {
		rec.routes.Store(route, newRouteHist())
	}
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
	if v, ok := rec.routes.Load(route); ok {
		return v.(*routeHist)
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	return rec.admit(route)
}

func (rec *Recorder) admit(route core.Route) *routeHist {
	if v, ok := rec.routes.Load(route); ok {
		return v.(*routeHist)
	}
	if rec.admittedRoutes >= core.MaxRoutes {
		return rec.mustLoad(core.OverflowRoute)
	}
	h := newRouteHist()
	rec.routes.Store(route, h)
	rec.admittedRoutes++
	return h
}

func (rec *Recorder) mustLoad(route core.Route) *routeHist {
	v, _ := rec.routes.Load(route)
	return v.(*routeHist)
}

func (rec *Recorder) Snapshot() Snapshot {
	routes := map[string]RouteRequests{}
	rec.routes.Range(func(key, value any) bool {
		routes[string(key.(core.Route))] = readRoute(value.(*routeHist))
		return true
	})
	return Snapshot{Routes: routes}
}
