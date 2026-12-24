package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"sync"
	"sync/atomic"
)

const maxRoutes = 256

type routeHist struct {
	latency     *telemetry.Histogram
	statusClass [numStatusClasses]uint64
}

func newRouteHist() *routeHist {
	return &routeHist{latency: telemetry.NewHistogram(bucketUpperBoundsMs)}
}

func (h *routeHist) observe(ms int64, class int) {
	h.latency.Observe(ms)
	if class >= 0 {
		atomic.AddUint64(&h.statusClass[class], 1)
	}
}

func readRoute(h *routeHist) RouteLatency {
	latency := h.latency.Snapshot()
	buckets := make([]BucketCount, len(latency.Buckets))
	for i, count := range latency.Buckets {
		buckets[i] = BucketCount{LeMs: bucketLabel(i), Count: count}
	}
	return RouteLatency{
		Count:   latency.Count,
		SumMs:   latency.Sum,
		Buckets: buckets,
		Status: StatusClasses{
			Count2xx: atomic.LoadUint64(&h.statusClass[class2xx]),
			Count4xx: atomic.LoadUint64(&h.statusClass[class4xx]),
			Count5xx: atomic.LoadUint64(&h.statusClass[class5xx]),
		},
	}
}

type Registry struct {
	routes         sync.Map
	admittedRoutes atomic.Int32
	ledger         *ledger
	now            clock.Func
}

func New(now clock.Func) *Registry {
	if now == nil {
		panic("requestmetrics: a registry needs a clock")
	}
	reg := &Registry{ledger: newLedger(), now: now}
	reg.routes.Store(core.UnmatchedRoute, newRouteHist())
	reg.routes.Store(core.OverflowRoute, newRouteHist())
	return reg
}

func (reg *Registry) Record(req core.Request) {
	class := statusClassIndex(req.Status())
	reg.hist(req.Route()).observe(req.LatencyMs(), class)
	reg.ledger.add(req, core.HourOf(reg.now()), class)
}

func (reg *Registry) Drain() []core.OutcomeDelta {
	return reg.ledger.drain()
}

func (reg *Registry) Restore(deltas []core.OutcomeDelta) {
	reg.ledger.restore(deltas)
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
		if admitted >= maxRoutes {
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
