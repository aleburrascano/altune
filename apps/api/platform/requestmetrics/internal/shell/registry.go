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

type Registry struct {
	routes         sync.Map
	mu             sync.Mutex
	admittedRoutes int
	ledger         *core.Ledger
	now            clock.Func
}

func New(now clock.Func) *Registry {
	if now == nil {
		panic("requestmetrics: a registry needs a clock")
	}
	reg := &Registry{ledger: core.NewLedger(), now: now}
	reg.routes.Store(core.UnmatchedRoute, newRouteHist())
	reg.routes.Store(core.OverflowRoute, newRouteHist())
	return reg
}

func (reg *Registry) Record(req core.Request) {
	reg.hist(req.Route()).observe(req)
	hour := core.HourOf(reg.now())
	reg.mu.Lock()
	defer reg.mu.Unlock()
	reg.ledger.Add(req, hour)
}

func (reg *Registry) Drain() []core.OutcomeDelta {
	reg.mu.Lock()
	batch := reg.ledger.Take()
	reg.mu.Unlock()
	return batch.Deltas()
}

func (reg *Registry) Restore(deltas []core.OutcomeDelta) {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	reg.ledger.Restore(deltas)
}

func (reg *Registry) hist(route core.Route) *routeHist {
	if v, ok := reg.routes.Load(route); ok {
		return v.(*routeHist)
	}
	reg.mu.Lock()
	defer reg.mu.Unlock()
	return reg.admit(route)
}

func (reg *Registry) admit(route core.Route) *routeHist {
	if v, ok := reg.routes.Load(route); ok {
		return v.(*routeHist)
	}
	if reg.admittedRoutes >= core.MaxRoutes {
		return reg.mustLoad(core.OverflowRoute)
	}
	h := newRouteHist()
	reg.routes.Store(route, h)
	reg.admittedRoutes++
	return h
}

func (reg *Registry) mustLoad(route core.Route) *routeHist {
	v, _ := reg.routes.Load(route)
	return v.(*routeHist)
}

func (reg *Registry) Snapshot() Snapshot {
	routes := map[string]RouteRequests{}
	reg.routes.Range(func(key, value any) bool {
		routes[string(key.(core.Route))] = readRoute(value.(*routeHist))
		return true
	})
	return Snapshot{Routes: routes}
}
