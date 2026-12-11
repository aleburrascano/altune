package service

import (
	"altune/api/platform/requestmetrics/internal/domain"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	AuthenticatedRoute = "any authenticated"
	overflowOutcome    = "overflow"
	otherReason        = "other"
	maxOutcomeKeys     = 256
	maxStatusReasons   = 16
	maxReasons         = 32
	failureFloor       = 400
)

type Request struct {
	Method        string
	Route         string
	Duration      time.Duration
	Status        int
	RejectReason  string
	Authenticated bool
}

type cellKey struct {
	method string
	route  string
}

func authenticatedKey() cellKey {
	return cellKey{route: AuthenticatedRoute}
}

type reasonKey struct {
	reason string
	status int
}

type cell struct {
	count   [numStatusClasses]uint64
	sumMs   uint64
	buckets []uint64
	reasons map[reasonKey]uint64
}

func newCell() *cell {
	return &cell{buckets: make([]uint64, len(bucketUpperBoundsMs)+1), reasons: map[reasonKey]uint64{}}
}

type ledger struct {
	mu    sync.Mutex
	cells map[cellKey]*cell
	carry map[string]*domain.OutcomeDelta
}

func newLedger() *ledger {
	return &ledger{cells: map[cellKey]*cell{}, carry: map[string]*domain.OutcomeDelta{}}
}

func bucketIndex(ms int64) int {
	return sort.Search(len(bucketUpperBoundsMs), func(i int) bool { return ms <= bucketUpperBoundsMs[i] })
}

func (l *ledger) add(req Request, ms int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.cell(cellKey{method: req.Method, route: req.Route}).record(ms, req)
	if req.Authenticated {
		l.cell(authenticatedKey()).record(ms, req)
	}
}

func (l *ledger) cell(key cellKey) *cell {
	if _, ok := l.cells[key]; !ok && len(l.cells) >= maxOutcomeKeys && key != authenticatedKey() {
		key = cellKey{route: overflowOutcome}
	}
	if c, ok := l.cells[key]; ok {
		return c
	}
	c := newCell()
	l.cells[key] = c
	return c
}

func (c *cell) record(ms int64, req Request) {
	if i := statusClassIndex(req.Status); i >= 0 {
		c.count[i]++
	}
	c.sumMs += uint64(ms)
	c.buckets[bucketIndex(ms)]++
	if req.RejectReason == "" && req.Status < failureFloor {
		return
	}
	key := reasonKey{reason: req.RejectReason}
	if key.reason == "" {
		key.status = req.Status
	}
	limit := maxStatusReasons
	if key.reason != "" {
		limit = maxReasons
	}
	if _, known := c.reasons[key]; !known && len(c.reasons) >= limit {
		key = reasonKey{reason: otherReason}
	}
	c.reasons[key]++
}

func (k cellKey) name() string {
	if k.method == "" {
		return k.route
	}
	return k.method + " " + k.route
}

func (k reasonKey) name() string {
	if k.reason != "" {
		return k.reason
	}
	return domain.StatusReason(k.status)
}

func (c *cell) delta(route string) domain.OutcomeDelta {
	d := domain.OutcomeDelta{
		Route: route, Count2xx: c.count[class2xx], Count4xx: c.count[class4xx], Count5xx: c.count[class5xx],
		SumMs: c.sumMs, Buckets: map[string]uint64{}, Reasons: map[string]uint64{},
	}
	for i, n := range c.buckets {
		if n > 0 {
			d.Buckets[bucketLabel(i)] = n
		}
	}
	for key, n := range c.reasons {
		d.Reasons[key.name()] += n
	}
	return d
}

func mergeInto(c *domain.OutcomeDelta, from domain.OutcomeDelta) {
	c.Count2xx += from.Count2xx
	c.Count4xx += from.Count4xx
	c.Count5xx += from.Count5xx
	c.SumMs += from.SumMs
	for label, n := range from.Buckets {
		c.Buckets[label] += n
	}
	for reason, n := range from.Reasons {
		c.Reasons[reason] += n
	}
}

func (l *ledger) drain() []domain.OutcomeDelta {
	l.mu.Lock()
	cells, carry := l.cells, l.carry
	l.cells, l.carry = map[cellKey]*cell{}, map[string]*domain.OutcomeDelta{}
	l.mu.Unlock()
	merged := carry
	for key, c := range cells {
		d := c.delta(key.name())
		into, ok := merged[d.Route]
		if !ok {
			merged[d.Route] = &d
			continue
		}
		mergeInto(into, d)
	}
	out := make([]domain.OutcomeDelta, 0, len(merged))
	for _, d := range merged {
		out = append(out, *d)
	}
	slices.SortFunc(out, func(a, b domain.OutcomeDelta) int { return strings.Compare(a.Route, b.Route) })
	return out
}

func (l *ledger) restore(deltas []domain.OutcomeDelta) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, d := range deltas {
		into, ok := l.carry[d.Route]
		if !ok {
			into = &domain.OutcomeDelta{Route: d.Route, Buckets: map[string]uint64{}, Reasons: map[string]uint64{}}
			l.carry[d.Route] = into
		}
		mergeInto(into, d)
	}
}
