package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"sync"
	"sync/atomic"
	"time"
)

var bucketUpperBoundsMs = []int64{1, 5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000}

const (
	unmatchedRoute = "unmatched"
	overflowRoute  = "overflow"
	maxRoutes      = 256
)

const (
	class2xx = iota
	class4xx
	class5xx
	numStatusClasses
)

type routeHist struct {
	latency     *telemetry.Histogram
	statusClass [numStatusClasses]uint64
}

func newRouteHist() *routeHist {
	return &routeHist{latency: telemetry.NewHistogram(bucketUpperBoundsMs)}
}

func (h *routeHist) observe(ms int64, status int) {
	h.latency.Observe(ms)
	if i := statusClassIndex(status); i >= 0 {
		atomic.AddUint64(&h.statusClass[i], 1)
	}
}

const (
	statusClassDivisor = 100
	statusClassOK      = 2
	statusClassClient  = 4
	statusClassServer  = 5
)

func statusClassIndex(status int) int {
	switch status / statusClassDivisor {
	case statusClassOK:
		return class2xx
	case statusClassClient:
		return class4xx
	case statusClassServer:
		return class5xx
	default:
		return -1
	}
}

type Registry struct {
	routes sync.Map
	n      atomic.Int32
	ledger *ledger
	now    clock.Func
}

func New(now clock.Func) *Registry {
	if now == nil {
		panic("requestmetrics: a registry needs a clock")
	}
	reg := &Registry{ledger: newLedger(), now: now}
	reg.routes.Store(unmatchedRoute, newRouteHist())
	reg.routes.Store(overflowRoute, newRouteHist())
	return reg
}

func (reg *Registry) Observe(route string, d time.Duration, status int) {
	reg.Record(core.Request{Route: route, Duration: d, Status: status})
}

func (reg *Registry) Record(req core.Request) {
	if req.Route == "" {
		req.Route = unmatchedRoute
	}
	ms := req.Duration.Milliseconds()
	if ms < 0 {
		ms = 0
	}
	reg.hist(req.Route).observe(ms, req.Status)
	reg.ledger.add(req, core.HourOf(reg.now()), ms)
}

func (reg *Registry) Drain() []core.OutcomeDelta {
	return reg.ledger.drain()
}

func (reg *Registry) Restore(deltas []core.OutcomeDelta) {
	reg.ledger.restore(deltas)
}

func (reg *Registry) hist(route string) *routeHist {
	if v, ok := reg.routes.Load(route); ok {
		return v.(*routeHist)
	}
	if reg.n.Load() >= maxRoutes {
		return reg.mustLoad(overflowRoute)
	}
	h, loaded := reg.routes.LoadOrStore(route, newRouteHist())
	if !loaded {
		reg.n.Add(1)
	}
	return h.(*routeHist)
}

func (reg *Registry) mustLoad(route string) *routeHist {
	v, _ := reg.routes.Load(route)
	return v.(*routeHist)
}

func (reg *Registry) Snapshot() Snapshot {
	routes := map[string]RouteLatency{}
	reg.routes.Range(func(key, value any) bool {
		routes[key.(string)] = readRoute(value.(*routeHist))
		return true
	})
	return Snapshot{Routes: routes}
}
