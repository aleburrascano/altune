package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"sync"
	"sync/atomic"
)

type routeHist struct {
	latency     *telemetry.Histogram
	statusClass [core.NumStatusClasses]uint64
}

func newRouteHist() *routeHist {
	bounds := core.BucketBoundsMs()
	return &routeHist{latency: telemetry.NewHistogram(bounds[:])}
}

func (h *routeHist) observe(ms int64, class core.StatusClass) {
	h.latency.Observe(ms)
	if class != core.NoClass {
		atomic.AddUint64(&h.statusClass[class], 1)
	}
}

func readRoute(h *routeHist) RouteLatency {
	latency := h.latency.Snapshot()
	buckets := make([]BucketCount, len(latency.Buckets))
	for i, count := range latency.Buckets {
		buckets[i] = BucketCount{LeMs: core.BucketLabel(i), Count: count}
	}
	return RouteLatency{
		Count:   latency.Count,
		SumMs:   latency.Sum,
		Buckets: buckets,
		Status: StatusClasses{
			Count2xx: atomic.LoadUint64(&h.statusClass[core.Class2xx]),
			Count4xx: atomic.LoadUint64(&h.statusClass[core.Class4xx]),
			Count5xx: atomic.LoadUint64(&h.statusClass[core.Class5xx]),
		},
	}
}

type Registry struct {
	routes         sync.Map
	admittedRoutes atomic.Int32
	mu             sync.Mutex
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
	reg.hist(req.Route()).observe(req.LatencyMs(), core.ClassOf(req.Status()))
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
	if !reg.reserveRoute() {
		return reg.mustLoad(core.OverflowRoute)
	}
	h, loaded := reg.routes.LoadOrStore(route, newRouteHist())
	if loaded {
		reg.admittedRoutes.Add(-1)
	}
	return h.(*routeHist)
}

func (reg *Registry) reserveRoute() bool {
	for {
		admitted := reg.admittedRoutes.Load()
		if admitted >= core.MaxRoutes {
			return false
		}
		if reg.admittedRoutes.CompareAndSwap(admitted, admitted+1) {
			return true
		}
	}
}

func (reg *Registry) mustLoad(route core.Route) *routeHist {
	v, _ := reg.routes.Load(route)
	return v.(*routeHist)
}

func (reg *Registry) Snapshot() Snapshot {
	routes := map[string]RouteLatency{}
	reg.routes.Range(func(key, value any) bool {
		routes[string(key.(core.Route))] = readRoute(value.(*routeHist))
		return true
	})
	return Snapshot{Routes: routes}
}
